# cterm User Manual

cterm is a terminal emulator with classic tabs and tiled panes
in one window, a built-in on-screen keyboard and a mobile ("tablet")
presentation. This manual covers everyday use: starting, tabs and panes,
keyboard (including the on-screen one), appearance, configuration,
transparency, mobile mode and state files.

## 1. Starting

    cterm                    # a shell in one window
    cterm -e vim file.txt    # run a command instead of the shell
    cterm --working-directory ~/work
    cterm --theme gost --font-size 16 --opacity 0.9
    cterm --mobile           # mobile presentation (windowed)
    cterm --mobile-fullscreen  # + full screen (tablet/kiosk)
    cterm --osk              # on-screen keyboard in a normal window

The first window opens in **tabs** mode with a single session. The layout mode
(`tabs` or `tiles`), the preset and the favourite layouts are remembered in the
window state; the **set of tabs/panes and sessions is not restored** - every
start begins with one session.

**Working directory.** The first sheet starts where `cterm` was launched (or in
the `--working-directory` path), and a new tab or pane opens in the logical
working directory of the active sheet (symlinks and `~/...` are preserved):
after `cd ~/work/projA` and `Ctrl+Shift+T` the new tab starts there as well,
just like in xfce4-terminal. `terminal.workdir` (`--workdir`) sets the
directory for all sheets at once.

## 2. Tabs and tiled panes

`Ctrl+Shift+\` switches between classic tabs and tiled panes at runtime without
restarting sessions. Both modes share the same keyboard:

| Action                          | Keys                                |
|---------------------------------|-------------------------------------|
| new tab / new pane (at the end) | `Ctrl+Shift+T`                      |
| close tab / pane                | `Ctrl+Shift+W`                      |
| select tab / pane N             | `Super+1`..`Super+9`, `Super+0` - last    |
| switch focus                    | `Ctrl+PageDown` / `Ctrl+PageUp` (tabs — no wrap, tiles — cyclic) |
| previous/next tab               | `Super+Left` / `Super+Right` (no wrap) |
| first/last tab                  | `Super+Up` / `Super+Down`              |
| move by one position            | `Ctrl+Shift+PgDown` / `PgUp`        |
| move to first / last            | `Ctrl+Shift+Home` / `Ctrl+Shift+End`|
| move to position N              | `Ctrl+Shift+1`..`9`, `Ctrl+Alt+Shift+0` |
| split right / down              | `Ctrl+Shift+E` / `Ctrl+Shift+O`     |
| zoom pane on/off                | `Ctrl+Shift+Z`                      |
| next layout                     | `Ctrl+Shift+L`                      |

While a pane is zoomed (`Ctrl+Shift+Z`) the layout is hidden, so
`Super+Left`/`Super+Right` walk the panes **by order** (number, like tabs)
and `Super+Up`/`Super+Down` jump to the first/last one; in the normal view
the panes are visible and the Super+arrows stay a geometric pane focus.

`Super` is the Win key on PC keyboards (Command on macOS). Some window
managers and desktop environments reserve `Super+arrows` (window tiling or
maximizing) or `Super+digits` (workspaces/apps); if a shortcut does not work,
assign another one (`keybindings.layout-focus-*`, `tab-select`, `tab-last`).
`Alt+arrows` and `Alt+digits` are free by default and go to the program
(pi, vim, readline).

A new pane is **added at the end**, existing panes stay in place; the last pane
is split so that cells stay wider than tall. Layouts from the catalog (main
pane plus a grid) are switched by `Ctrl+Shift+L`.

**Tab title.** What is written on a tab (and pane) button is set by
`tabs.title-mode` (Settings → "Tabs" → "Tab title"):

| Mode      | Shown                                                                   |
|-----------|-------------------------------------------------------------------------|
| `auto`    | program title (OSC 0/2) → process name (`htop`, `mc`, `bash`) → directory name (`legacy-project`, `~`) → number (`Tab 2`) |
| `osc`     | only the program title (OSC 0/2)                                        |
| `program` | only the name of the currently running program                          |
| `cwd`     | only the working directory name                                         |
| `number`  | only the number (`Tab 2`; no second number is added)                    |

The title is polled once a second: `cd` and starting/exiting a program are
visible without a restart (this works in `--mobile`, in tiles and on Wayland).
**The tab number is shown in the title by default**, counting from 1:
`1 · bash`, `2 · htop` - a hint for `Super+1..9`. The number comes first and
survives any title change; a title set manually (tab context menu) wins over
any mode, but the number stays in front of it - `3 · build`. Hide the number
with `tabs.title-number: false` (Settings → "Tabs" → "Tab number in the
title") when labels are tight on a narrow bar.

**One menu per mode, with a different look:**

- **tabs** mode: a "⋯" button on the right side of the tab bar (when there are
  enough tabs for the bar), or a small floating "⋯" in the top-right corner of
  the terminal (single tab - bar hidden). Menu: "New Tab", "Close Tab",
  "On-Screen Keyboard" with their shortcut hints;

- **tiles** mode: the active pane grip with a **grid icon (2x2)** in its
  top-right corner. Menu: "Close Pane", "Increase/Decrease Pane" (zoom),
  "Split Right", "Split Down", "On-Screen Keyboard". Dragging the grip moves
  the pane.

With a single pane or while zoomed the frame is not drawn. Pane numbers in the
bottom-right corner match the navigation order and can be switched off
(`layout.pane-numbers: false`).

The window size **does not change** when switching modes, when toggling the
on-screen keyboard or when returning from fullscreen: only the terminal area
(number of rows) changes.

## 3. Keyboard and mouse

- `Ctrl+Shift+C` / `Ctrl+Shift+V` - copy / paste, `Ctrl+Shift+A` - select all.
- `Shift+PageUp` / `Shift+PageDown` - scroll the history; the scrollbar is
  `auto` by default and appears on the right edge.

- double click selects a word, drag selects text; copy-on-select is available
  (`--copy-on-select on`).

- context menu: `Shift+right click` (always) or `Shift+F10`; when the program
  does not capture the mouse, plain right click works too.

- `F11` - fullscreen (ignored in mobile mode: the window is already full);
  `Ctrl+,` - Preferences; `F1` - this manual.

- **Ctrl+Alt+K** - toggle the on-screen keyboard (works with any focus,
  including when the keyboard itself is focused; the same item is in the "⋯"
  menu). The keyboard cannot lock itself away: this shortcut or the menu always
  brings it back.

- **Ctrl+Alt+= / Ctrl+Alt+-** - key height (only while the keyboard is shown), **Ctrl+Alt+0** - reset; same group as Ctrl+Alt+K.
- `Alt+Backspace` - delete a word (readline `backward-kill-word`, as in xterm/vte).
- **Safe paste.** Text that looks like commands (multiple lines, control
  characters, `sudo`/`su`) is not pasted silently: `terminal.unsafe-paste` =
  `warn` (default: a dialog listing the reasons), `allow` or `block`. The
  dialog can permit pasting for 5/15 minutes or until restart. Dialogs use
  the keyboard: `Esc` cancels, `Enter` is OK (the paste dialog inserts).

- **Clipboard requests (OSC 52).** Policy `terminal.osc52`: `deny` (default:
  ignore), `ask` (show the text the program wants to copy; the application
  copies on confirmation) or `allow`. The legacy `allow-osc52` key means
  `allow`. Available in Preferences -> Compatibility.

- **Terminal images (sixel, kitty graphics, iTerm2).** Programs (`chafa`,
  `timg`, `img2sixel`, `kitty icat`, `yazi`, `image.nvim`, `imgcat`) can
  display pictures. Policy `terminal.graphics`: `all` (default: all three
  protocols), `off` or a comma list of `sixel`, `iterm2`, `kitty`. Changed
  live in Preferences -> Compatibility. Images are anchored to screen cells,
  scale with the font and are not kept in scrollback; kitty file/shared
  memory transfer, animation and Unicode placeholders are not supported.
  Data is bounded (8 MiB per image, 4096 px per side, 64 MiB cache), so an
  untrusted stream cannot exhaust memory.

- **Hyperlinks (OSC 8).** `Ctrl+click` shows the URL and opens it after
  confirmation. Only `http`, `https` and `file` schemes are allowed;
  `mailto:`, `data:`, `javascript:` and others are rejected and logged.

- **Scrolling and history.** `terminal.scrollback` - history depth in lines
  (`0` - no history, `-1` - unlimited, grows until memory runs out; default
  100 000). `terminal.scroll-on-output` (default `false`) jumps to the bottom
  on program output, `terminal.scroll-on-keystroke` (default `true`) on
  keyboard input. `--scrollback` sets the depth at startup.

- font size `Ctrl+plus` / `Ctrl+minus` / `Ctrl+0` is **common to all tabs and
  panes** and is remembered in the window state.

- opacity `Ctrl+Shift+.` / `Ctrl+Shift+,` / `Ctrl+Shift+;` (also common).

**Termination by signal.** `SIGTERM`, `SIGINT`, `SIGHUP` and `SIGQUIT`
(e.g. `kill -QUIT <pid>`, or Ctrl+\ in the terminal cterm was started
from) close the application **gracefully**: the window state (size,
position, UI scale, font) is saved. Pressing **Ctrl+\ inside the cterm
window** sends `0x1c` to the program (its process group gets SIGQUIT) and
cterm keeps running. Previously SIGQUIT was not handled and produced a Go
goroutine dump (bug 0209).

**`Ctrl+C` always interrupts the program** (SIGINT), even when text is
selected: copying is `Ctrl+Shift+C` (or the "Copy" menu item). So a
selection left by a tablet touch does not block stopping `find /` and other
commands. If you explicitly bind the `copy` action to `Ctrl+C` in
`keybindings`, that binding takes priority.

### Text selection

Selection works on the normal screen and in the scrollback; scrolling with
the wheel or the scrollbar does not clear it.

| Method               | What it selects / does                                                                                                     |
|----------------------|----------------------------------------------------------------------------------------------------------------------------|
| left-button drag     | arbitrary text by characters; at the top/bottom edge — scrollback auto-scroll                                              |
| double click         | the word under the pointer (a non-empty run within one screen row)                                                         |
| double click + drag  | extends the selection by whole words                                                                                       |
| triple click         | one screen row (a visible line; wrapped lines are not joined)                                                              |
| triple click + drag  | extends the selection by whole lines                                                                                       |
| `Ctrl`/`Alt` + drag  | rectangular/block selection by columns (Ctrl — VTE/GNOME, Alt — Windows Terminal); trailing spaces per line are trimmed   |
| `Ctrl+Shift+A`       | the whole screen and scrollback                                                                                            |
| `Ctrl+Shift+C`       | copy the selection to CLIPBOARD and PRIMARY                                                                                |
| `Ctrl+Shift+V`       | paste from CLIPBOARD (bracketed paste when the program enabled it)                                                         |
| middle mouse button  | paste from PRIMARY (X11; on Wayland with `wl-copy`/`xclip`/`xsel`); with a program capturing the mouse — hold `Shift`      |
| `Shift` + click/drag | extends an existing selection to the click (as in xterm/VTE); when a program captures the mouse (`mc`, `vim`, `htop`), Shift overrides mouse reporting: the terminal keeps the selection |
| any key              | clears the selection (as in GNOME Terminal/VTE); the key itself still reaches the program, nothing is swallowed                                                              |
| right click          | context menu (does NOT clear the selection — the same in xterm/VTE/xfce4-terminal; "copy and clear" exists only in Konsole/Windows Terminal)                            |
| context menu         | `Shift+right click` or `Shift+F10` → "Copy" / "Paste" / "Select All"                                                       |

**Clearing the selection**: a plain left click without a drag (when the
mouse belongs to the terminal) or **any key** — Esc included; the key still
reaches the program, as in VTE. The right button does NOT clear it: it
opens the context menu — exactly like xterm, VTE/GNOME Terminal and
xfce4-terminal (clearing with a right click is a Konsole/Windows Terminal
trait).

`terminal.copy-on-select: true` (default) copies the selection to
**PRIMARY** when the mouse button is released, not to CLIPBOARD — as in
xterm/vte. The target is set by `terminal.copy-on-select-target:
auto|primary|clipboard|both|off` (auto keeps the legacy behavior: PRIMARY
when `copy-on-select: true`). `clipboard` is useful on Wayland/Windows/macOS
where PRIMARY is absent; `both` fills both buffers. On Wayland PRIMARY
needs `wl-copy`/`xclip`/`xsel`; on Windows/macOS there is no PRIMARY, and the
middle button pastes CLIPBOARD.
`terminal.allow-osc52: false` by default: programs cannot write to CLIPBOARD
via OSC 52 unless it is enabled.

In mobile mode (`--mobile`) gestures are different — as in Termux/Android:
**a finger drag SCROLLS the content** (terminal scrollback, the built-in
manual, the mobile settings list); the content follows the finger 1:1 and
never runs past the edges, with inertia after a fling. For debugging on a
desktop, holding the LEFT mouse button and dragging in `cterm --mobile`
does the same.

Selection in mobile mode is by long press (see below); there is no `Shift`
on a touch screen. If a program enabled mouse reporting (pi, vim, mc,
htop) the gesture goes to the program: a **vertical drag becomes the wheel**
64/65 — that is how fullscreen TUIs scroll (`terminal.drag-to-wheel:
auto|on|off`, default `auto` = on in `--mobile`) — while a horizontal drag
becomes mouse motion (selection inside the program). While the program
captures the mouse, finger selection (long press) is unavailable, exactly
as in xterm.

In a fullscreen program **without** mouse reporting (`less`, `man`) the
wheel sends arrow keys to the program (alternate scroll, as in VTE/GNOME
Terminal; `terminal.alternate-scroll`, default `true`). The wheel step in the
scrollback is **three lines per notch**, as in xfce4-terminal/VTE: smooth
wheels and touchpads accumulate fractional deltas instead of jumping whole
screens. The wheel, the scrollbar and `Shift+PageUp`/`Shift+PageDown` keep
working in mobile mode. The manual (help) window scrolls by the wheel with
the same step — three text lines.

Without `--mobile` the behavior is unchanged: a mouse drag selects text
(and, when a program captures the mouse, sends motion to it — xterm parity),
the scrollback is scrolled with the wheel, the scrollbar and
`Shift+PageUp`/`Shift+PageDown`.

**Parity with classic Linux terminal emulators** (xterm, GNOME Terminal/VTE,
xfce4-terminal, Konsole):

- **matches**: drag, double/triple click, drag after them, selection in the
  scrollback, edge auto-scroll, `Shift` override of mouse reporting,
  clearing the selection with any key, PRIMARY
  and middle-button paste, copy-on-select, `Ctrl+Shift+C`/`Ctrl+Shift+V`,
  "select all";

- **differences**: no keyboard selection (`Shift+arrows` scroll the
  history); word boundaries are set by a separator set (punctuation is not
  part of a word by default, as in VTE/Windows Terminal); triple click
  selects the visible row, not the whole logical line across wraps; copied
  wrapped lines keep their line breaks.

## 4. On-screen keyboard

The keyboard is embedded at the bottom of the window (Aurora, tablets, kiosks,
and for testing on a desktop with `--osk`). A character is sent **on press**
(no echo delay); holding a key **repeats** it (400 ms delay, then every 80 ms).
Service keys - layout switch, `?123`, Fn, "hide" - do not repeat, while Enter
and arrows do.

- by default the **compact** layout is used (5 rows, no digit row);
- **Fn + "Space"** switches between the compact (5 rows) and extended
  (6 rows) layouts: with Fn active the space key says what will happen next -
  "6 lines" or "5 lines";

- `?123` - digits and symbols, `Fn` - F1…F12, navigation (Ins/Home/End/PgUp/
  PgDn, coloured like their top-row relatives), Ctrl combinations;

- `RU`/`EN` - layout switch (initial layout follows the locale; on a Russian
  system it starts in ЙЦУКЕН); EN/RU layouts are built in, their order is set
  by `--osk-layout=ru,en`;

- "hide" collapses the keyboard to a single row, "▴" expands it;
- show/hide - `Ctrl+Alt+K` or the "⋯" menu → "On-Screen Keyboard";
- drag the top edge of the keyboard with the mouse to resize it (double
  click to reset); resizing the window does not change the keyboard height;
  the automatic height never takes more than half of the screen, but a
  manual size may exceed it; if the window is shorter than the keyboard,
  the keyboard shrinks so its bottom rows are not clipped.

The keyboard state (language, collapsed, compact mode) is stored in
`~/.local/state/cterm/osk.json`.

## 5. Appearance

13 built-in themes (`dark`, `light`, `gost`, `green-unix`, `youth`,
`cyberpunk`, dracula, gruvbox, nord, catppuccin, tokyo-night, one-dark,
one-half) plus your own YAML themes in `~/.config/cterm/themes/` or a file
(`--theme-file`). Colors are edited in Preferences → Colors with a preview and
import/export.

Selection highlight and pane numbers are guaranteed to be **measurably
readable** (WCAG contrast), not just "visible".

The default font is `DejaVu Sans Mono` 12 pt, weight `regular` - the same as
the system `Monospace` in Debian 13 (xfce4-terminal, gnome-terminal,
terminator). If no real bold face is installed, bold is synthesized
(`font.synthetic-bold: auto`). Preferences → Appearance has a single "Font"
row: a summary "family · size · weight" and a "Choose…" button. The dialog
picks family, size (with `[+]`/`[-]` buttons) and weight, and the sample shows
"The quick brown fox…" ("Съешь ещё этих мягких булок…" in Russian) in the
chosen font and size right away. Each family name in the list is drawn with
its own font, so you can see the typeface before choosing it. The separate
"Font file" row accepts a typed path or a file picked from the file dialog
(TTF/OTF/TTC).
In the same "Appearance" tab there is a **"UI scale (whole interface)"** row
(`ui.scale`, 0.1..10, default 1): it changes the size of the WHOLE
interface - buttons, menus, dialogs, tab labels and the terminal font
(font size = base size × scale). `Ctrl+plus` / `Ctrl+minus` / `Ctrl+0` and
`Ctrl+wheel` do the same; the value is applied by "Apply"/"OK" and saved,
so the scale survives a restart. The window SIZE does not change - only
the terminal grid is recalculated. Next to it is **"Font zoom (text only)"**
(`font.zoom`) - a DIFFERENT setting: it enlarges only the text, leaving
buttons and menus untouched.

## 6. Configuration

Two equivalent ways:

- file `~/.config/cterm/cterm.yaml` (or JSON) - `--mkconf` writes the current
  settings, `--updateconf` adds new keys, `--genconf-yaml` prints the default;

- Preferences window (`Ctrl+,`) - covers **every** key of the config.

Priority: command line flags > `CTERM_*` environment > config file > window
state > defaults.

Structure: sections `window`, `font`, `theme`, `terminal`, `tabs`, `layout`,
`keybindings`, `state`, `log`, plus `mobile`/`mobile-orientation` for the
mobile mode. New keys: `terminal.osc52`, `terminal.unsafe-paste`,
`terminal.scrollback`, `terminal.scroll-on-output`,
`terminal.scroll-on-keystroke`, `layout.pane-numbers` (or the
`--pane-numbers`/`--no-pane-numbers` flags). See `man cterm.yaml.5` for every
key. Keyboard shortcuts are
configured in `keybindings` (including `osk-toggle`, `osk-keys-up/down/reset` and `mobile-rotate`).

## 7. Transparency

Pseudo-transparency is drawn as a background: `desktop` (default - the desktop
wallpaper under the window), `file` (your own picture) or `screen` (a screen
snapshot, contains other windows - a warning is printed). Blur and darken are
available. With opacity 1 the picture is not loaded and the background is the
theme colour.

The transparency level is **workstation state**: it lives in `window.yaml`, not
in `cterm.yaml` (`state.save-opacity`, see §9). Change it with the hotkeys or
in "Settings → State → Transparency" and it is remembered. Do NOT put
`--opacity` into a launcher/.desktop entry: a flag wins over the state file
(SPEC C8), so every level set in the terminal would be replaced by the value
from the launcher on the next start. The start value is given ONCE (flag or
`CTERM_OPACITY`); after that `window.yaml` remembers it.

## 8. Mobile mode (tablet)

    cterm --mobile                 # auto: by screen shape
    cterm --mobile-portrait        # portrait
    cterm --mobile-landscape       # landscape
    cterm --mobile-orientation=landscape

The mobile presentation opens the window **full screen** in the chosen
orientation (portrait - the narrow side as width), enables the built-in
keyboard (compact by default) and removes the dependency on the window
manager. In mobile mode the "⋮" menu starts with "Preferences", "User Manual" and
"Rotate Screen"; then the mode switch ("Tiles"/"Tabs"), "Increase/Decrease
Font Size" (same actions as Ctrl+plus/Ctrl+minus, but they change the scale
of the WHOLE UI — SPEC W2c), "Increase/Decrease Keys" (only while the
on-screen keyboard is shown) and "On-Screen Keyboard". The window size is
never changed by font scaling: only the grid changes and it is centred
inside the available area (SPEC W11b).
`Ctrl+Shift+R` rotates the presentation by **90 degrees**:
portrait ↔ landscape, without recreating sessions or history; `F11` is ignored
in mobile mode.

The last orientation is remembered in the window state; `--reset` returns to
`auto`. Environment: `CTERM_MOBILE=1`,
`CTERM_MOBILE_ORIENTATION=auto|portrait|landscape`.

The physical screen rotation is performed by the OS/compositor; cterm
rearranges the window and keyboard layout for the orientation. On a Linux host
the window is limited by the screen (rotating without rotating the screen
itself cannot exceed its bounds).

In mobile mode Preferences (`Ctrl+,`) and this manual (`F1`) open **inside the
main window** - over the terminal, with a title and a "Back" button; they are
closed by the button, `Esc` or `X`, and focus returns to the terminal. No
separate OS windows are created; only one screen is open at a time. This is
described in `cterm/SPEC-MOBILE.md` (P3).

## 9. State and reset

`~/.local/state/cterm/window.yaml` stores the window size and position,
fullscreen, opacity, layout mode and preset, favourite layouts, font size,
mobile orientation and the geometry of the Preferences and manual windows.
The `state.save-*` keys control what is remembered; Preferences also has a
"Reset window state" button.

`~/.local/state/cterm/osk.json` stores the on-screen keyboard state
(language, collapsed, compact mode).

`cterm --reset` removes all configuration and state files, **including
`osk.json`** (see [§10 "Files"](#10-files); themes are kept), and returns the
state right after installation.

## 10. Files

| What              | Where                                          |
|-------------------|------------------------------------------------|
| configuration     | `~/.config/cterm/cterm.yaml`                   |
| window state      | `~/.local/state/cterm/window.yaml`             |
| keyboard state    | `~/.local/state/cterm/osk.json`                |
| themes            | `~/.config/cterm/themes/*.yaml`                |
| documentation     | `man cterm.1`, `man cterm.yaml.5`, `--help`    |

## 11. More documentation

- `man cterm.1` - all command line options, actions and default shortcuts;
- `man cterm.yaml.5` - all configuration keys with defaults and examples;
- `cterm --help` - list of actions and paths to configuration, state, themes
  and the log;

- `cterm --showconf` - the effective configuration and its source;
- `cterm/SPEC-MOBILE.md` - mobile presentation requirements;
- this manual is also shipped as ODT/PDF (`cterm-manual-en.*`).

## 12. Troubleshooting

- `cterm --showconf` prints the effective configuration and its source.
- Physical keyboard input stopped - toggle the on-screen keyboard with
  `Ctrl+Alt+K` (focus returns to the terminal) or click the terminal.

- The on-screen keyboard "does not hide" - press `Ctrl+Alt+K` (the shortcut
  works with any focus).

- Return to defaults - `cterm --reset` (themes are kept).

### Selecting text in the manual (tablet)

- a **long press (≈0.5 s)** selects the **word** and turns on selection
  mode: two **handles** (start and end) appear under the line; drag a
  handle to move that boundary character by character (the other one
  stays), and dragging in selection mode extends the range; double tap —
  word, triple tap — line;

- a bar appears above the press point: **"Copy" / "Copy All" / "Cancel"**;
  "Copy" takes the selection (the whole manual if nothing is selected),
  "Copy All" copies the whole manual, "Cancel" returns drag-to-scroll and
  keeps the reading position;

- while selecting, use the wheel or PgUp/PgDn/arrows to scroll;
- outside the selection a tap clears it (the mode goes off); any key — Esc
  included — does the same in the terminal itself;

- the manual is typeset in a monospace font (like `less`/`man`), so tables
  and command examples line up and selection boundaries are exact;

- in the SEPARATE help window (normal mode) the same works with the mouse:
  a drag selects text, and on release the same bar
  "Copy / Copy All / Cancel" appears; handles can be dragged with the
  mouse, and `Ctrl+Shift+C` works too.
