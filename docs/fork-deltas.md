# TUI fork deltas: derailed forks → upstream rivo/tview + gdamore/tcell

g1t used to depend on `github.com/derailed/tview v0.8.5` and
`github.com/derailed/tcell/v2 v2.3.1-rc.4` — the forks k9s carries. Both forks have
drifted from upstream (last pushes 2024-08 and 2025-03). This tree now depends on
`github.com/rivo/tview v0.42.0` and `github.com/gdamore/tcell/v2 v2.13.10` only, with the
handful of fork behaviours the app really uses re-landed as small in-tree helpers.

## Audit method

- Recounted the importers on the post-strip tree: 51 files imported
  `derailed/tview`, 50 imported `derailed/tcell/v2` (251 `.go` files in the repo).
- Extracted every `tview.<Symbol>` / `tcell.<Symbol>` reference and compared the exported
  API of each fork against the pinned upstream version with `go doc -all` on both module
  copies.
- Result: `derailed/tview v0.8.5` exports 27 symbols upstream v0.42.0 does not.
  `derailed/tcell/v2 v2.3.1-rc.4` exports **zero** symbols upstream v2.13.10 lacks — it is
  gdamore v2.3.1 with the import path rewritten plus three patches (see below).

## tview: fork-only symbols this tree used

| fork symbol | upstream v0.42.0 status | action taken |
|---|---|---|
| `NewModalForm`, `ModalForm` (8 call sites in `internal/ui/dialog`) | missing — upstream `Modal` cannot host a caller-supplied `*Form` | re-landed as `internal/ui/modal_form.go` (`ui.ModalForm`), 108 LOC: centers a frame over the caller's form, draws title/message/buttons, routes keys and mouse to the form, maps the form's cancel to `done(-1, "")` |
| `Flex.ItemAt` (7), `Flex.AddItemAtIndex` (4), `Flex.RemoveItemAtIndex` (4) | missing — upstream `Flex` only appends and exposes `GetItem` | re-landed as `internal/ui/flex.go` (`ui.Flex`), 66 LOC: tracks the item list in order and replays it onto the embedded `*tview.Flex` |
| `Box.SetBorderFocusColor` (9 call sites) | missing — upstream recolors the *border runes* (double lines) on focus and has no per-widget focus color | re-landed as `internal/ui/focus_border.go` (`ui.FocusBorder`), 26 LOC. Callers now also reset `tview.Borders.*Focus` to the base glyphs inside `config.Styles.Update`, so focus shows as a color change, not a glyph change — same as before |
| `Pages.GetPrimitive(name)` (6) | renamed `Pages.GetPage(name)` | call sites renamed |
| `Pages.CurrentPage()` (1) | upstream exposes `GetFrontPage() (name, item)`; the fork's returned `*page` type was unexported anyway | call sites use `GetFrontPage()` |
| `Theme.FocusColor` (1, `config/styles.go`) | removed from `tview.Theme` | assignment dropped; the value now reaches widgets through `ui.FocusBorder` |
| `TextView.SetCursorIndex`, `TextView.ShowCursor` (4) | missing | **dropped**: the fork stored both fields and never read them — no draw path, no behaviour. Removing them removes two dead fields from `ui.Prompt` |
| `TextView.SetHighlightColor` (3) | missing | **dropped**: same story — stored, never read |
| `tview.Focusable` (interface), `Box.GetFocusable` | removed; `Primitive` gained `PasteHandler()` | test stubs updated: drop `GetFocusable`, add `PasteHandler` |

Unused fork-only exports, dropped without replacement: `EscapeBytes`, `ShowBg`, `ToRGB`,
`FocusColor` (const), `Button.SetBlurFunc`, `Grid.Blur`, `Grid.GetItem`, `ModalForm.Draw`
(absorbed by the new type), and six typo'd `BoxDrawings*` runes
(`BoxDrawingsDownHeacyAndRightUpLight` and friends) that only existed as fork typos of
upstream constants.

## tview: signature drift upstream caught

| fork signature | upstream signature | action |
|---|---|---|
| `Form.AddCheckbox(label, checked, func(label string, checked bool))` | `func(checked bool)` | 3 call sites lost the unused label parameter |
| `DropDown.SetListStyles(fg, bg, selFg, selBg tcell.Color)` | `(unselected, selected tcell.Style)` | `internal/ui/dialog/drop_down_style.go` (8 LOC) rebuilds a `tcell.Style` from the two colors, preserving the skin values |

## tcell: no API drift, but a key-numbering change

`derailed/tcell/v2 v2.3.1-rc.4` differs from `gdamore/tcell/v2 v2.3.1` only in the import
path, a stale-screen clear on `Screen.Init`, an `AutoMargin` bottom-right-cell workaround,
one build-tag stub file, Windows console tweaks, and regenerated terminfo. All exported
symbols this tree uses exist unchanged upstream.

The one real break is a *value* change, not a symbol change: the fork kept
`KeyCtrlSpace … KeyCtrlZ` at their ASCII control codes (0…31); upstream numbers them
`64…95` and reports them with `ModCtrl`. Because `ui.AsKey` maps a rune key to its rune
value, `tcell.KeyCtrlS` (83) then collides with `ui.KeyShiftS` (83) — the compiler flagged
it as `duplicate key 83 in map literal`.

Fix, in `internal/ui/key.go` + `internal/ui/app.go`:

- `ui` now declares its own `KeyCtrl*` constants at the ASCII control codes and registers
  them in `tcell.KeyNames`.
- `ui.AsKey` folds upstream's `KeyCtrlSpace…KeyCtrlUnderscore` range back onto those codes
  via `controlKey`, so every keymap keeps one entry per physical key and Ctrl-S can never
  alias Shift-S.

Fork patches intentionally **not** re-landed: the `Screen.Init` clear hack (upstream fixed
the stale-screen path), the `AutoMargin` workaround (superseded by upstream's cell diffing),
`nonblock_stub.go` (build tags are upstream's now), and the Windows console edits.

## Behaviour deltas the tests pinned

1. **`TextView` no longer appends a phantom newline.** The fork kept text as a slice of
   lines and rejoined with `'\n'`, so `GetText` always ended with a newline that was never
   written. Upstream keeps one string. Expectations in `crumbs`, `indicator`, `flash`,
   `prompt` and `logo` tests were updated to the text actually stored — no assertion was
   deleted or widened.
2. **`Flex.Focus` reaches `Box.Focus` when no child wants focus.** Upstream calls
   `f.Box.Focus(delegate)`; the fork returned silently. Upstream is the correct behaviour.
3. **Wide-rune clipping stays inside the logo footprint.** Upstream paints a wide rune's
   trailing cell with a space, so a 2-column rune at the right edge spilled one column past
   `LogoWidth` into the menu. `internal/ui/logo.go` now clips art to `LogoWidth` in
   `clipToWidth`, keeping the pre-existing test (which asserts the boundary) green.

## What was dropped intentionally

- The dead `TextView` cursor/highlight setters (never read by the fork's own draw path).
- The `Pages.CurrentPage()` accessor and its unexported page struct — `GetFrontPage()`
  covers the one caller.
- The six typo'd border runes.
- The tcell terminal-behaviour patches listed above.

## Render evidence

Two captures at the same terminal size (120x30, `TERM=screen-256color`, tmux) against the
same command, one per binary: **BEFORE** built from the pre-swap commit in a throwaway
worktree, **AFTER** built from this branch.

- Boot screen (splashless): **byte-identical** text.
- Chrome after the menu hydrates (`Ctrl-A`, aliases view): **byte-identical** text —
  menu rows, logo block, prompt box, crumbs row.
- Colour/palette set: identical RGB values (`#5f9ea0`, `#1e90ff`, `#ffffff`, `#ffa500`,
  `#87cefa`, `0;0;0` background). The only ANSI difference is that upstream emits `ESC[2m`
  where the fork emitted `ESC[0;2m` for the dim attribute — same visual result.

Why not a screenshot: the X displays (`:0`, `:1`) are Xwayland inside gamescope with no
window manager and no client list, so `import`/`ffmpeg` grab an empty root. The terminal
captures above are the visual oracle for this change; structural assertions live in
`internal/view/chrome_render_test.go` (menu/logo/crumbs wiring, prompt insertion on buffer
activation, prompt text painted on screen).
