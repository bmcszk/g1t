// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitpipe

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
)

const (
	showCommand = "show"
	diffCommand = "diff"
	noColorFlag = "--no-color"
	emptyFormat = "--format="
	noNewline   = `\ No newline at end of file`
	fileHdrText = "diff --git "
	hunkHdrText = "@@"
)

// DiffKind is the role one emitted diff line plays in the patch.
type DiffKind int

const (
	DiffContext DiffKind = iota
	DiffAdd
	DiffDel
	DiffHunkHdr
	DiffFileHdr
	DiffChange
)

// WordToken is one segment of a plain --word-diff line.
type WordToken struct {
	Kind DiffKind
	Text string
}

// DiffLine is one emitted line of a unified diff.
type DiffLine struct {
	Kind      DiffKind
	OldNo     int
	NewNo     int
	Text      string
	NoNewline bool
	CRLF      bool
	Tokens    []WordToken
}

// DiffOpts are the per-call diff knobs.
type DiffOpts struct {
	Context  int
	WordDiff bool
	IgnoreWS bool
}

func (k DiffKind) String() string {
	switch k {
	case DiffContext:
		return "context"
	case DiffAdd:
		return "add"
	case DiffDel:
		return "del"
	case DiffHunkHdr:
		return "hunkhdr"
	case DiffFileHdr:
		return "filehdr"
	case DiffChange:
		return "change"
	default:
		return "unknown"
	}
}

// Raw returns the line as git prints it, without the trailing newline.
func (l DiffLine) Raw() string {
	if l.Tokens != nil {
		return rawWordLine(l.Tokens)
	}

	switch l.Kind {
	case DiffAdd:
		return "+" + l.Text
	case DiffDel:
		return "-" + l.Text
	case DiffContext:
		return " " + l.Text
	default:
		return l.Text
	}
}

// Emit returns the exact bytes this line contributed to git's output.
func (l DiffLine) Emit() string {
	emitted := l.Raw() + "\n"
	if l.CRLF {
		emitted = l.Raw() + "\r\n"
	}
	if l.NoNewline {
		emitted += noNewline + "\n"
	}

	return emitted
}

// DiffCommit returns the patch a commit introduces against its first parent.
func DiffCommit(ctx context.Context, repo git.Repo, rev string, opts DiffOpts) ([]DiffLine, error) {
	return parseDiff(ctx, repo.Command(commitPatchArgs(rev, opts, "")...), opts)
}

// DiffFile returns the patch a commit introduces for one path.
func DiffFile(ctx context.Context, repo git.Repo, rev, path string, opts DiffOpts) ([]DiffLine, error) {
	return parseDiff(ctx, repo.Command(commitPatchArgs(rev, opts, path)...), opts)
}

// DiffStaged returns the patch between the index and the commit it was built on.
func DiffStaged(ctx context.Context, repo git.Repo, opts DiffOpts) ([]DiffLine, error) {
	args := slices.Concat([]string{diffCommand, noColorFlag, "--cached"}, opts.args())

	return parseDiff(ctx, repo.Command(args...), opts)
}

// DiffWorktree returns the patch between the worktree and the index.
func DiffWorktree(ctx context.Context, repo git.Repo, opts DiffOpts) ([]DiffLine, error) {
	args := slices.Concat([]string{diffCommand, noColorFlag}, opts.args())

	return parseDiff(ctx, repo.Command(args...), opts)
}

// commitPatchArgs assembles the patch request for one commit; an empty path keeps the whole commit.
func commitPatchArgs(rev string, opts DiffOpts, path string) []string {
	args := slices.Concat([]string{showCommand, noColorFlag, emptyFormat}, opts.args())

	args = append(args, rev)
	if path != "" {
		args = append(args, "--", path)
	}

	return args
}

// args translates the knobs into git flags; a zero Context leaves git's own context default in place.
func (o DiffOpts) args() []string {
	var args []string
	switch {
	case o.Context > 0:
		args = append(args, "--unified="+strconv.Itoa(o.Context))
	case o.Context < 0:
		args = append(args, "--unified=0")
	}
	if o.WordDiff {
		args = append(args, "--word-diff=plain")
	}
	if o.IgnoreWS {
		args = append(args, "--ignore-all-space")
	}

	return args
}

func parseDiff(ctx context.Context, cmd *git.Command, opts DiffOpts) ([]DiffLine, error) {
	parser := diffParser{wordDiff: opts.WordDiff}
	if err := streamRawLines(ctx, cmd, parser.parse); err != nil {
		return nil, fmt.Errorf("gitpipe: diff: %w", err)
	}

	return parser.lines, nil
}

// diffParser turns one git patch stream into typed lines; it carries the hunk cursor so boundaries keep their numbers.
type diffParser struct {
	lines    []DiffLine
	oldNo    int
	newNo    int
	wordDiff bool
	inHunk   bool
}

// parse takes one patch line as git wrote it: a trailing carriage return is the line terminator of a CRLF patch, so it
// is recorded on the line rather than shown, and Emit puts it back.
func (p *diffParser) parse(raw string) error {
	line, crlf := strings.CutSuffix(raw, "\r")
	before := len(p.lines)
	if err := p.parseLine(line); err != nil {
		return err
	}
	if crlf && len(p.lines) > before {
		last := &p.lines[len(p.lines)-1]
		if last.Kind != DiffFileHdr && last.Kind != DiffHunkHdr {
			last.CRLF = true
		}
	}

	return nil
}

func (p *diffParser) parseLine(line string) error {
	switch {
	case line == noNewline:
		return p.markNoNewline()
	case strings.HasPrefix(line, fileHdrText):
		p.startFile(line)
	case strings.HasPrefix(line, hunkHdrText):
		return p.startHunk(line)
	case !p.inHunk:
		p.lines = append(p.lines, DiffLine{Kind: DiffFileHdr, Text: line})
	case p.wordDiff:
		p.wordLine(line)
	default:
		return p.unifiedLine(line)
	}

	return nil
}

func (p *diffParser) startFile(text string) {
	p.inHunk = false
	p.lines = append(p.lines, DiffLine{Kind: DiffFileHdr, Text: text})
}

func (p *diffParser) startHunk(text string) error {
	oldNo, newNo, err := parseHunkHeader(text)
	if err != nil {
		if p.wordDiff {
			p.wordLine(text)

			return nil
		}

		return err
	}

	p.oldNo, p.newNo = oldNo, newNo
	p.inHunk = true
	p.lines = append(p.lines, DiffLine{Kind: DiffHunkHdr, OldNo: oldNo, NewNo: newNo, Text: text})

	return nil
}

func (p *diffParser) unifiedLine(line string) error {
	if line == "" {
		return fmt.Errorf("diff line %q: empty line inside a hunk", line)
	}

	switch line[0] {
	case ' ':
		p.contextLine(line[1:])
	case '+':
		p.addLine(line[1:])
	case '-':
		p.delLine(line[1:])
	default:
		return fmt.Errorf("diff line %q: unknown prefix", line)
	}

	return nil
}

// wordLine parses an unprefixed --word-diff line and derives its kind from the token mix.
func (p *diffParser) wordLine(line string) {
	tokens := parseWordTokens(line)
	text, added, removed := "", false, false
	for _, token := range tokens {
		text += token.Text
		switch token.Kind {
		case DiffAdd:
			added = true
		case DiffDel:
			removed = true
		}
	}

	kind := DiffContext
	switch {
	case added && !removed:
		kind = DiffAdd
	case removed && !added:
		kind = DiffDel
	}

	p.lines = append(p.lines, DiffLine{Kind: kind, OldNo: p.oldNo, NewNo: p.newNo, Text: text, Tokens: tokens})
	p.advance(kind)
}

func (p *diffParser) contextLine(text string) {
	p.lines = append(p.lines, DiffLine{Kind: DiffContext, OldNo: p.oldNo, NewNo: p.newNo, Text: text})
	p.advance(DiffContext)
}

func (p *diffParser) addLine(text string) {
	p.lines = append(p.lines, DiffLine{Kind: DiffAdd, NewNo: p.newNo, Text: text})
	p.advance(DiffAdd)
}

func (p *diffParser) delLine(text string) {
	p.lines = append(p.lines, DiffLine{Kind: DiffDel, OldNo: p.oldNo, Text: text})
	p.advance(DiffDel)
}

func (p *diffParser) advance(kind DiffKind) {
	if kind != DiffAdd {
		p.oldNo++
	}
	if kind != DiffDel {
		p.newNo++
	}
}

func (p *diffParser) markNoNewline() error {
	if len(p.lines) == 0 {
		return fmt.Errorf("diff line %q: no line to mark", noNewline)
	}
	last := &p.lines[len(p.lines)-1]
	if last.Kind == DiffFileHdr || last.Kind == DiffHunkHdr {
		return fmt.Errorf("diff line %q: follows a %s row", noNewline, last.Kind)
	}
	last.NoNewline = true

	return nil
}

// parseHunkHeader reads the start line numbers out of `@@ -old[,n] +new[,n] @@[ heading]`.
func parseHunkHeader(text string) (oldNo, newNo int, err error) {
	rest, ok := strings.CutPrefix(text, "@@ -")
	if !ok {
		return 0, 0, fmt.Errorf("hunk header %q: no old range", text)
	}
	oldRange, rest, ok := strings.Cut(rest, " +")
	if !ok {
		return 0, 0, fmt.Errorf("hunk header %q: no new range", text)
	}
	newRange, _, ok := strings.Cut(rest, " @@")
	if !ok {
		return 0, 0, fmt.Errorf("hunk header %q: no closing marker", text)
	}

	oldNo, err = parseHunkStart(oldRange)
	if err != nil {
		return 0, 0, fmt.Errorf("hunk header %q: %w", text, err)
	}
	newNo, err = parseHunkStart(newRange)
	if err != nil {
		return 0, 0, fmt.Errorf("hunk header %q: %w", text, err)
	}

	return oldNo, newNo, nil
}

func parseHunkStart(ranged string) (int, error) {
	start, _, _ := strings.Cut(ranged, ",")

	return strconv.Atoi(start)
}

// parseWordTokens splits one plain --word-diff line into context, removed, and added segments.
func parseWordTokens(line string) []WordToken {
	var tokens []WordToken
	for line != "" {
		switch {
		case strings.HasPrefix(line, "[-"):
			text, rest, ok := strings.Cut(line[2:], "-]")
			tokens = append(tokens, WordToken{Kind: DiffDel, Text: text})
			if !ok {
				return tokens
			}
			line = rest
		case strings.HasPrefix(line, "{+"):
			text, rest, ok := strings.Cut(line[2:], "+}")
			tokens = append(tokens, WordToken{Kind: DiffAdd, Text: text})
			if !ok {
				return tokens
			}
			line = rest
		default:
			text := line
			if next := nextWordMarker(line); next >= 0 {
				text = line[:next]
			}
			tokens = append(tokens, WordToken{Kind: DiffContext, Text: text})
			line = line[len(text):]
		}
	}
	if tokens == nil {
		return []WordToken{{Kind: DiffContext}}
	}

	return tokens
}

func nextWordMarker(line string) int {
	removed := strings.Index(line, "[-")
	added := strings.Index(line, "{+")
	if removed < 0 {
		return added
	}
	if added < 0 || removed < added {
		return removed
	}

	return added
}

func rawWordLine(tokens []WordToken) string {
	var raw strings.Builder
	for _, token := range tokens {
		switch token.Kind {
		case DiffDel:
			raw.WriteString("[-" + token.Text + "-]")
		case DiffAdd:
			raw.WriteString("{+" + token.Text + "+}")
		default:
			raw.WriteString(token.Text)
		}
	}

	return raw.String()
}
