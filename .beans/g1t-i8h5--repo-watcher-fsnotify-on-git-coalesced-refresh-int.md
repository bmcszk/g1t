---
# g1t-i8h5
title: 'Repo watcher: fsnotify on .git + coalesced refresh into the Factory shape'
status: completed
type: task
priority: normal
created_at: 2026-12-04T12:06:26Z
updated_at: 2026-12-04T18:57:49Z
parent: g1t-jqse
blocked_by:
    - g1t-z7jn
---

Part of the **g1t rewrite** program (Repo watcher: fsnotify on .git + coalesced refresh into the Factory shape).

Deep-research base (2026-12-04, four research reports): `.hermes/lane/g1t-plan/research/` — `k9s-architecture.md` (file:line map of this drop), `stack-git-tui.md` (git + TUI stack decision), `parity-full-report.txt` + `parity.json` (tig/grv/lazygit matrix and parity set), `d4s-evaluation.md` (fork-base ruling).

## Research
Local: k9s realtime = informer cache deltas (watch/factory.go:31, model/table.go updater at :203, ui/deltas.go) — naive full-refresh ports flicker and break delta coloring/sort stability (k9s-architecture.md risk 2). Online: grv monitors the filesystem for auto-refresh (parity-full-report.txt §1.2); tig refresh-mode file-watching (tigrc). fsnotify already a k9s dep for config hot-reload (ui/config.go:63,109,155,191).

## Scope
- watch .git/HEAD, .git/refs/**, .git/index, worktree changes; debounce + coalesce bursts into one refresh tick
- implement the dao.Factory watch/listen shape the model.Table updater already consumes
- change classification (ref move vs index write vs worktree) to allow targeted reloads later

## Acceptance criteria
- [ ] simulated .git mutation triggers exactly one model refresh within one refresh cycle (test)
- [ ] 100-event burst coalesces to ≤1 update (test)
- [ ] build + vet + tests green

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go implementation rules; read fully before editing
- `~/.agents/skills/go-tests/SKILL.md` - Go test law; tests ship with the deliverable
- `~/.agents/skills/coding-rules/SKILL.md` - project-agnostic coding style caps; comments 1-2 lines what/why
- `~/.agents/skills/tdd/SKILL.md` - TDD law: observed RED before the fix/port goes green

## Libraries
- fsnotify

## Triage
brainer pass owed (plan-level deep research done 2026-12-04; brainer verifies load-bearing claims against the live tree before promotion).

Estimate: 10h human dev
Measurement: coalescing tests + green gates
Do not touch: model.Table updater contract (consumers depend on it)


## Triage (brainer wave write-back, 2026-12-05)
brainer pass via pi_launch RPC, model _brainer — 9 batches over the full ledger; verdict reports: `.hermes/lane/g1t-plan/triage/batch-01..09.md`.
## Write-back rulings (brainer batch-03, 2026-12-05) — operative overrides
- Premise corrected: the k9s updater is a POLLING loop with a CAS drop guard (model/table.go:203-227), not an event consumer; k9s already does full re-render + per-row delta diff every tick. The risk is row-ID stability and sort/selection under churn, not missing informer deltas.
- Integration model DECIDED: option (b) — keep the polling loop; the coalescer calls the public model.Table.Refresh(ctx) on a debounce edge, with a re-arm after the in-flight refresh (a drop is harmless if the debounce window ≥ the 2s refresh rate). Do-not-touch stays valid.
- Scope rewritten: watch DIRECTORIES (.git/, .git/refs/heads, refs/tags, refs/remotes; re-add on Create events — fsnotify is non-recursive and file watches die on git's rename); filter evt.Name ∈ {HEAD, index, packed-refs, ORIG_HEAD, refs/**}.
- Worktree watching DROPPED from v1 (inotify limits; the existing 2s poll covers worktree edits — parity ruled fs-watch for .git only in grv/tig).
- Lifecycle hooks named: factory Start/Terminate (watch/factory.go:48/60); the git Factory must expose HasSynced (browser.go:319 calls the concrete type's method).
- AC 1 split: (i) unit — 100 Notify calls in-window → exactly one tick; (ii) integration — a real ref write in a temp repo → one tick.

## Summary of Changes
Three commits on feat/git-watch (stacked on the pipelines tip; +526/-0, all internal/dao): (1) Coalescer — pure core (ChangeKind refs|index|packed-refs, arm/fire with one buffered tick + pending re-arm for the CAS-drop window, default window = 2s = one model refresh cycle); (2) Watcher over .git/ + refs/heads|tags|remotes directories (re-ADD on Create; filter HEAD/ORIG_HEAD/refs/** + index + packed-refs; worktree watch deliberately out of v1; Start/Terminate idempotent, WaitGroup shutdown); (3) slash-normalized ref path compare. Ticks fan out to a consumer-side Refresher interface *model.Table satisfies — the polling updater loop is untouched (option (b) as ruled).

## Proof of Work
- Parent-side gate re-runs (this pass): go build/vet green; dao suite 38 tests pass; repo-wide 18 ok lines.
- TDD: coalescer RED dated; unit (100-in-window → 1 tick) + real-fsnotify integration (ref write → 1 tick); goroutine-leak cycle test.
- Push verified: git ls-remote origin feat/git-watch == local HEAD (24f953b); pre-push hook ran the full suite (parent dirt stash-parked, restored).
- Honest scope note: the strip left dao.Factory an interface with zero implementers, so the ruled "Watcher type the factory owns" branch was taken; docs/seam.md stays accurate.
Residual: none for this bean.
