package dao

import (
	"log/slog"

	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/slogs"
)

// accessors maps a resource id to its accessor; git resources carry bespoke loaders, everything else falls back to
// the generic reader.
var accessors = Accessors{
	gitBranchesGVR:  new(GitBranches),
	gitRemotesGVR:   new(GitRemotes),
	gitTagsGVR:      new(GitTags),
	gitCommitsGVR:   NewGitCommits(nil, defaultCommitLimit),
	gitStatusGVR:    new(GitStatus),
	gitStashesGVR:   new(GitStashes),
	gitReflogGVR:    new(GitReflog),
	gitTreeGVR:      new(GitTree),
	gitBlobGVR:      new(GitBlob),
	gitWorktreesGVR: new(GitWorktrees),
	gitSummaryGVR:   NewGitSummary(nil, DefaultSummarySince),
}

// Accessors represents a collection of dao accessors.
type Accessors map[resource.GVR]Accessor

// AccessorFor returns a client accessor for a resource if registered.
// Otherwise it returns a generic accessor.
// Customize here for non resource types or types with metrics or logs.
func AccessorFor(f Factory, gvr resource.GVR) (Accessor, error) {
	r, ok := accessors[gvr]
	if !ok {
		r = new(Resource)
		slog.Debug("No DAO registry entry. Using generics!", slogs.GVR, gvr)
	}
	r.Init(f, gvr)

	return r, nil
}
