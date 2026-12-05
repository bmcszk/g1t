---
# g1t-iwgd
title: Reproducible screenshot set for the owner review
status: todo
type: task
priority: normal
created_at: 2026-12-05T14:15:27Z
updated_at: 2026-12-05T14:15:27Z
parent: g1t-c0ke
---

The f5 polish feature's own deliverable: ONE reproducible screenshot set consumed by both the owner review (f5 AC 2) and the README placeholder (t5_5's named anchor).

## Scope
- `hack/shots` (a Go program or a script) that boots the real g1t on a fixture repo under a tcell SimulationScreen (or the desktop per the visual-oracle pattern — record which worked) and captures: the 5 g1t skins × {commits, status, diff} views, icons on/off pair, graph lanes, pulse, xray
- output to testdata/screenshots/ (committed, small PNGs)
- ONE iteration round on skins/icons after the owner reviews (time-boxed per the f5 ruling)

## Acceptance criteria
- [ ] `go run ./hack/shots` produces the full set reproducibly (×2 identical runs)
- [ ] the set committed under testdata/screenshots/
- [ ] README placeholder section references the real files

## Skills for coder
- `~/.agents/skills/go-dev/SKILL.md` - Go rules
- `~/.agents/skills/go-tests/SKILL.md` - test law
- `~/.agents/skills/coding-rules/SKILL.md` - style caps

## Libraries
- tcell simulation screen, internal/view, tview

## Triage
brainer pass owed — inherited from the Polish and beauty feature triage (batches 07-08 verdicts + write-back rulings; this task IS the declared screenshot-set artefact).

Estimate: 4h human dev
Measurement: two identical reproducible runs; the set renders in the README
Do not touch: production behavior — the shots tool + at most a tiny capture hook (recorded)
