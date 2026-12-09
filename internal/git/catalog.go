// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git

import (
	"context"
	"fmt"
	"strings"
)

// Catalog is one snapshot of the names a repository can be addressed by: the revisions and the paths the instance
// slot accepts. It is built once per repo and reused, so a suggestion never shells out per keystroke.
type Catalog struct {
	Commits  []string
	Branches []string
	Tags     []string
	Paths    []string
}

// LoadCatalog reads the refs, the recent SHAs and the tracked paths of the repository.
func LoadCatalog(ctx context.Context, repo Repo) (Catalog, error) {
	c := Catalog{}
	refs, err := repo.Command("for-each-ref", "--format=%(refname)").Output(ctx)
	if err != nil {
		return Catalog{}, fmt.Errorf("catalog refs: %w", err)
	}
	branches, tags := classifyRefs(string(refs))
	c.Branches, c.Tags = branches, tags

	shas, err := repo.Command("log", "--format=%h", "-n", "50").Output(ctx)
	if err != nil {
		return Catalog{}, fmt.Errorf("catalog commits: %w", err)
	}
	c.Commits = strings.Fields(string(shas))

	paths, err := repo.Command("ls-files").Output(ctx)
	if err != nil {
		return Catalog{}, fmt.Errorf("catalog paths: %w", err)
	}
	c.Paths = strings.Fields(string(paths))

	return c, nil
}

// classifyRefs splits the full ref names into the local and remote branches and the tags, each under the short name a
// user would type.
func classifyRefs(refs string) (branches, tags []string) {
	for ref := range strings.SplitSeq(refs, "\n") {
		ref = strings.TrimSpace(ref)
		switch {
		case ref == "":
			continue
		case strings.HasPrefix(ref, "refs/heads/"):
			branches = append(branches, strings.TrimPrefix(ref, "refs/heads/"))
		case strings.HasPrefix(ref, "refs/remotes/"):
			branches = append(branches, strings.TrimPrefix(ref, "refs/remotes/"))
		case strings.HasPrefix(ref, "refs/tags/"):
			tags = append(tags, strings.TrimPrefix(ref, "refs/tags/"))
		}
	}

	return branches, tags
}

// Instances answers every name the address can be opened at: a revision, or `<rev>:<path>`.
func (c *Catalog) Instances(gvr string) []string {
	instances := make([]string, 0, len(c.Commits)+len(c.Branches)+len(c.Tags))
	for _, group := range [][]string{c.Commits, c.Branches, c.Tags} {
		instances = append(instances, group...)
	}
	if strings.HasSuffix(gvr, "/tree") || strings.HasSuffix(gvr, "/blob") || strings.HasSuffix(gvr, "/blame") {
		instances = append(instances, c.pathInstances()...)
	}

	return instances
}

// pathInstances pairs every revision with every path, which is what the tree, blob, and blame views take.
func (c *Catalog) pathInstances() []string {
	instances := make([]string, 0, len(c.Paths))
	for _, path := range c.Paths {
		instances = append(instances, "HEAD:"+path)
	}

	return instances
}
