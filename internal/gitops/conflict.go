// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	oursMarker   = "<<<<<<<"
	baseMarker   = "|||||||"
	sepMarker    = "======="
	theirsMarker = ">>>>>>>"
)

// ConflictSide names the content one conflicted block resolves to.
type ConflictSide string

const (
	SideOurs   ConflictSide = "ours"
	SideTheirs ConflictSide = "theirs"
	SideBoth   ConflictSide = "both"
)

// ConflictBlock is one <<<<<<< .. >>>>>>> region. A diff3 base section is parsed and dropped: a resolution picks a
// side, never the ancestor.
type ConflictBlock struct {
	Ours   []string
	Theirs []string
}

// ConflictPart is one piece of a conflicted file: literal lines, or one marker block.
type ConflictPart struct {
	Lines []string
	Block *ConflictBlock
}

// markerState is where the parser stands inside git's marker grammar.
type markerState int

const (
	stateText markerState = iota
	stateOurs
	stateBase
	stateTheirs
)

var (
	ErrNoConflicts         = errors.New("no conflict markers in the file")
	ErrMalformedConflict   = errors.New("unterminated conflict block")
	ErrConflictChoiceCount = errors.New("one resolution is needed per conflicted block")
	ErrUnknownSide         = errors.New("unknown conflict side")
	ErrConflictedPath      = errors.New("the path is outside the worktree")
)

// ParseConflicts splits a conflicted file into literal text and marker blocks, in file order.
func ParseConflicts(content string) ([]ConflictPart, error) {
	s := conflictScanner{state: stateText}
	for _, line := range splitLines(content) {
		s.scan(line)
	}
	if s.state != stateText {
		return nil, ErrMalformedConflict
	}
	parts := s.finish()
	if blocksOf(parts) == 0 {
		return nil, ErrNoConflicts
	}

	return parts, nil
}

// conflictScanner accumulates the parts of one conflicted file as the marker grammar walks its lines.
type conflictScanner struct {
	parts []ConflictPart
	text  []string
	block *ConflictBlock
	state markerState
}

func (s *conflictScanner) scan(line string) {
	switch s.state {
	case stateText:
		s.accumulateText(line)
	case stateOurs:
		s.accumulateOurs(line)
	case stateBase:
		s.accumulateBase(line)
	case stateTheirs:
		s.accumulateTheirs(line)
	}
}

// accumulateText opens a block on the ours marker and keeps every other line as literal text.
func (s *conflictScanner) accumulateText(line string) {
	if hasMarker(line, oursMarker) {
		s.startBlock()

		return
	}
	s.text = append(s.text, line)
}

// accumulateOurs moves to the ancestor section on the base marker, to ours on the separator, and records ours' lines.
func (s *conflictScanner) accumulateOurs(line string) {
	switch {
	case hasMarker(line, baseMarker):
		s.state = stateBase
	case hasMarker(line, sepMarker):
		s.state = stateTheirs
	default:
		s.block.Ours = append(s.block.Ours, line)
	}
}

// accumulateBase drops the ancestor's lines, moving to ours on the separator.
func (s *conflictScanner) accumulateBase(line string) {
	if hasMarker(line, sepMarker) {
		s.state = stateTheirs
	}
}

// accumulateTheirs closes the block on its end marker and records theirs' lines.
func (s *conflictScanner) accumulateTheirs(line string) {
	if hasMarker(line, theirsMarker) {
		s.closeBlock()

		return
	}
	s.block.Theirs = append(s.block.Theirs, line)
}

func (s *conflictScanner) startBlock() {
	s.flushText()
	s.block, s.state = &ConflictBlock{}, stateOurs
}

func (s *conflictScanner) closeBlock() {
	s.parts = append(s.parts, ConflictPart{Block: s.block})
	s.block, s.state = nil, stateText
}

// flushText closes the literal run in front of a block.
func (s *conflictScanner) flushText() {
	if len(s.text) > 0 {
		s.parts = append(s.parts, ConflictPart{Lines: s.text})
		s.text = nil
	}
}

// finish closes the trailing literal run.
func (s *conflictScanner) finish() []ConflictPart {
	s.flushText()

	return s.parts
}

// ResolveConflicts emits the file with every block replaced by the side chosen for it.
func ResolveConflicts(parts []ConflictPart, sides []ConflictSide) (string, error) {
	if err := requireOneSidePerBlock(parts, sides); err != nil {
		return "", err
	}
	var out strings.Builder
	chosen := 0
	for i := range parts {
		if parts[i].Block == nil {
			out.WriteString(strings.Join(parts[i].Lines, ""))
			continue
		}
		if err := writeSide(&out, parts[i].Block, sides[chosen]); err != nil {
			return "", err
		}
		chosen++
	}

	return out.String(), nil
}

func blocksOf(parts []ConflictPart) int {
	blocks := 0
	for i := range parts {
		if parts[i].Block != nil {
			blocks++
		}
	}

	return blocks
}

func requireOneSidePerBlock(parts []ConflictPart, sides []ConflictSide) error {
	blocks := blocksOf(parts)
	if len(sides) != blocks {
		return fmt.Errorf("%w: %d blocks, %d choices", ErrConflictChoiceCount, blocks, len(sides))
	}

	return nil
}

func writeSide(out *strings.Builder, block *ConflictBlock, side ConflictSide) error {
	switch side {
	case SideOurs:
		out.WriteString(strings.Join(block.Ours, ""))
	case SideTheirs:
		out.WriteString(strings.Join(block.Theirs, ""))
	case SideBoth:
		out.WriteString(strings.Join(block.Ours, ""))
		out.WriteString(strings.Join(block.Theirs, ""))
	default:
		return fmt.Errorf("%w: %q", ErrUnknownSide, side)
	}

	return nil
}

// hasMarker reports whether line opens a conflict marker. git writes seven characters at the start of the line.
func hasMarker(line, marker string) bool {
	return strings.HasPrefix(line, marker)
}

// splitLines keeps each line's newline, which is what lets the resolver reproduce the file byte for byte.
func splitLines(content string) []string {
	lines := strings.SplitAfter(content, "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}

	return lines
}

// ConflictBlocks lists the marker blocks of one conflicted path, which is what the picker offers.
func (o *Ops) ConflictBlocks(_ context.Context, path string) ([]ConflictBlock, error) {
	parts, err := o.readConflictParts(path)
	if err != nil {
		return nil, err
	}
	blocks := make([]ConflictBlock, 0, blocksOf(parts))
	for i := range parts {
		if parts[i].Block != nil {
			blocks = append(blocks, *parts[i].Block)
		}
	}

	return blocks, nil
}

// ResolveConflict writes the chosen sides into the path and stages it.
func (o *Ops) ResolveConflict(ctx context.Context, path string, sides []ConflictSide) error {
	if err := o.writable(OpStage); err != nil {
		return err
	}
	file, err := o.conflictFile(path)
	if err != nil {
		return err
	}
	parts, err := o.readConflictParts(path)
	if err != nil {
		return err
	}
	resolved, err := ResolveConflicts(parts, sides)
	if err != nil {
		return err
	}
	if err := writeWorktreeFile(file, resolved); err != nil {
		return err
	}

	return o.repo.Command(addCommand, endOfOptions, path).Run(ctx)
}

// UndoResolveConflict puts git's marker blocks back for the path, which is how a wrong pick is taken back.
func (o *Ops) UndoResolveConflict(ctx context.Context, path string) error {
	if err := o.writable(OpUnstage); err != nil {
		return err
	}
	if _, err := o.conflictFile(path); err != nil {
		return err
	}

	return o.repo.Command("checkout", "-m", endOfOptions, path).Run(ctx)
}

// readConflictParts parses the path's markers; a path that is not conflicted reports ErrNoConflicts.
func (o *Ops) readConflictParts(path string) ([]ConflictPart, error) {
	file, err := o.conflictFile(path)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("conflict: %w", err)
	}

	return ParseConflicts(string(raw))
}

// conflictFile resolves a repo-relative path and refuses one that would land outside the worktree.
func (o *Ops) conflictFile(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("conflict: %w", ErrNoPaths)
	}
	if filepath.IsAbs(path) {
		return "", fmt.Errorf("conflict: %w: %s", ErrConflictedPath, path)
	}
	file := filepath.Join(o.repo.Path, path)
	rel, err := filepath.Rel(o.repo.Path, file)
	if err != nil {
		return "", fmt.Errorf("conflict: %w: %s", ErrConflictedPath, path)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("conflict: %w: %s", ErrConflictedPath, path)
	}

	return file, nil
}

// writeWorktreeFile keeps the file's permissions: a resolved script stays executable.
func writeWorktreeFile(file, content string) error {
	info, err := os.Stat(file)
	if err != nil {
		return fmt.Errorf("conflict: %w", err)
	}
	if err := os.WriteFile(file, []byte(content), info.Mode().Perm()); err != nil {
		return fmt.Errorf("conflict: %w", err)
	}

	return nil
}
