// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git

import (
	"fmt"
	"strconv"
	"strings"
)

// ChangeKind is the porcelain v2 record type of one tracked change.
type ChangeKind string

const (
	ChangeOrdinary ChangeKind = "1"
	ChangeRenamed  ChangeKind = "2"
	ChangeUnmerged ChangeKind = "u"
)

// Status is one parsed status porcelain v2 result.
type Status struct {
	Branch    Branch
	Changes   []Change
	Untracked []string
	Ignored   []string
}

// Branch holds the branch headers of porcelain v2 output.
type Branch struct {
	OID      string
	Head     string
	Upstream string
	Ahead    int
	Behind   int
	Detached bool
	Initial  bool
	Stash    int
}

// Change is one tracked change of porcelain v2 output.
type Change struct {
	Kind         ChangeKind
	XY           string
	Sub          string
	ModeHead     string
	ModeIndex    string
	ModeWorktree string
	OIDHead      string
	OIDIndex     string
	Score        string
	Path         string
	OrigPath     string
	Stages       [3]Stage
}

// Stage is one merge stage of an unmerged change.
type Stage struct {
	Mode string
	OID  string
}

// SplitRecords splits the NUL-terminated records of `-z` output.
func SplitRecords(out string) []string {
	if out == "" {
		return nil
	}

	records := strings.Split(out, "\x00")
	if records[len(records)-1] == "" {
		records = records[:len(records)-1]
	}

	return records
}

// SplitFields splits the NUL-separated fields of one record.
func SplitFields(record string) []string {
	return strings.Split(record, "\x00")
}

// SplitFieldRecords splits newline-terminated `for-each-ref` records whose fields are NUL-separated.
func SplitFieldRecords(out string) [][]string {
	var records [][]string
	for line := range strings.SplitSeq(out, "\n") {
		if line == "" {
			continue
		}
		records = append(records, SplitFields(line))
	}

	return records
}

// ParseStatus maps `status --porcelain=v2 --branch -z` output onto typed records.
func ParseStatus(out string) (Status, error) {
	var status Status
	for records := SplitRecords(out); len(records) > 0; {
		if records[0] == "" {
			records = records[1:]

			continue
		}

		change, consumed, err := status.applyRecord(records)
		if err != nil {
			return Status{}, err
		}
		if change != nil {
			status.Changes = append(status.Changes, *change)
		}
		records = records[consumed:]
	}

	return status, nil
}

// applyRecord reads records[0] and reports whether it was a change and how many records it consumed.
func (s *Status) applyRecord(records []string) (*Change, int, error) {
	record := records[0]

	switch {
	case strings.HasPrefix(record, "# "):
		return nil, 1, s.Branch.applyHeader(record)
	case strings.HasPrefix(record, "1 "):
		change, err := parseOrdinary(record)

		return &change, 1, err
	case strings.HasPrefix(record, "2 "):
		if len(records) < 2 {
			return nil, 1, fmt.Errorf("parse status rename %q: missing orig path", record)
		}
		change, err := parseRenamed(record, records[1])

		return &change, 2, err
	case strings.HasPrefix(record, "u "):
		change, err := parseUnmerged(record)

		return &change, 1, err
	case strings.HasPrefix(record, "? "):
		s.Untracked = append(s.Untracked, strings.TrimPrefix(record, "? "))
	case strings.HasPrefix(record, "! "):
		s.Ignored = append(s.Ignored, strings.TrimPrefix(record, "! "))
	default:
		return nil, 1, fmt.Errorf("parse status: unknown record %q", record)
	}

	return nil, 1, nil
}

func parseOrdinary(record string) (Change, error) {
	fields := strings.SplitN(record, " ", 9)
	if len(fields) != 9 {
		return Change{}, fmt.Errorf("parse status ordinary record %q: want 9 fields", record)
	}

	return Change{
		Kind:         ChangeOrdinary,
		XY:           fields[1],
		Sub:          fields[2],
		ModeHead:     fields[3],
		ModeIndex:    fields[4],
		ModeWorktree: fields[5],
		OIDHead:      fields[6],
		OIDIndex:     fields[7],
		Path:         fields[8],
	}, nil
}

func parseRenamed(record, origPath string) (Change, error) {
	fields := strings.SplitN(record, " ", 10)
	if len(fields) != 10 {
		return Change{}, fmt.Errorf("parse status rename record %q: want 10 fields", record)
	}

	return Change{
		Kind:         ChangeRenamed,
		XY:           fields[1],
		Sub:          fields[2],
		ModeHead:     fields[3],
		ModeIndex:    fields[4],
		ModeWorktree: fields[5],
		OIDHead:      fields[6],
		OIDIndex:     fields[7],
		Score:        fields[8],
		Path:         fields[9],
		OrigPath:     origPath,
	}, nil
}

func parseUnmerged(record string) (Change, error) {
	fields := strings.SplitN(record, " ", 11)
	if len(fields) != 11 {
		return Change{}, fmt.Errorf("parse status unmerged record %q: want 11 fields", record)
	}

	return Change{
		Kind:         ChangeUnmerged,
		XY:           fields[1],
		Sub:          fields[2],
		ModeWorktree: fields[6],
		Path:         fields[10],
		Stages: [3]Stage{
			{Mode: fields[3], OID: fields[7]},
			{Mode: fields[4], OID: fields[8]},
			{Mode: fields[5], OID: fields[9]},
		},
	}, nil
}

// parseAheadBehind reads branch.ab, which prints the sign as a marker: +ahead -behind.
func parseAheadBehind(value string) (ahead, behind int, err error) {
	fields := strings.Fields(value)
	if len(fields) != 2 {
		return 0, 0, fmt.Errorf("parse status branch.ab %q: want ahead and behind", value)
	}

	ahead, err = strconv.Atoi(strings.TrimPrefix(fields[0], "+"))
	if err != nil {
		return 0, 0, fmt.Errorf("parse status branch.ab %q: %w", value, err)
	}
	behind, err = strconv.Atoi(strings.TrimPrefix(fields[1], "-"))
	if err != nil {
		return 0, 0, fmt.Errorf("parse status branch.ab %q: %w", value, err)
	}

	return ahead, behind, nil
}

// applyHeader reads one `# <key> <value>` line; unknown keys are ignored so newer git releases cannot break parsing.
func (b *Branch) applyHeader(record string) error {
	key, value, _ := strings.Cut(strings.TrimPrefix(record, "# "), " ")

	switch key {
	case "branch.oid":
		b.OID = value
		b.Initial = value == "(initial)"
		if b.Initial {
			b.OID = ""
		}
	case "branch.head":
		b.Detached = value == "(detached)"
		b.Head = value
		if b.Detached {
			b.Head = ""
		}
	case "branch.upstream":
		b.Upstream = value
	case "branch.ab":
		ahead, behind, err := parseAheadBehind(value)
		if err != nil {
			return err
		}
		b.Ahead = ahead
		b.Behind = behind
	case "stash":
		count, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("parse status stash %q: %w", value, err)
		}
		b.Stash = count
	}

	return nil
}
