<p align="center">
  <img src="docs/assets/logo.svg" alt="lazycanvas" width="560">
</p>

<p align="center">
  <b>A simple terminal UI for Canvas LMS, written in Go.</b><br>
  Courses, assignments, deadlines, grades and files: one keystroke away, no browser tab required.
</p>

<p align="center">
  <a href="https://github.com/fariadepaula/lazycanvas/actions/workflows/ci.yml"><img src="https://github.com/fariadepaula/lazycanvas/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://goreportcard.com/report/github.com/fariadepaula/lazycanvas"><img src="https://goreportcard.com/badge/github.com/fariadepaula/lazycanvas" alt="Go Report Card"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/fariadepaula/lazycanvas" alt="Go version"></a>
</p>

<p align="center">
  <img src="docs/assets/demo.gif" alt="lazycanvas demo" width="100%">
</p>

<p align="center"><sub>All screenshots and GIFs use mock courses and assignments.</sub></p>

## Elevator Pitch

Minor rant incoming: checking what's due on Canvas is a chore. You open a browser, wait for the dashboard to load, click into a course, click into Assignments, scroll, click back, open the next course, and repeat for every class you're taking. Want to know your grade? That's another page. Need the lecture slides? Another page, then a download for every file, one at a time.

What if you could see every course, every deadline, and every grade on one screen, move around with `j`/`k`, and grab a week of lecture PDFs with a couple of keystrokes? That's lazycanvas.

It's modeled on [lazygit](https://github.com/jesseduffield/lazygit) and [lazydocker](https://github.com/jesseduffield/lazydocker): the same panel layout, the same colored border on the active panel, the same footer legend that changes with context, and the same habit of doing everything with single keystrokes instead of menus. It's even built on [gocui](https://github.com/jesseduffield/gocui), the terminal UI library lazygit uses, so a lot of that look and feel comes for free.

## Table of contents

- [Features](#features)
- [Requirements](#requirements)
- [Installation](#installation)
- [Usage](#usage)
- [Keybindings](#keybindings)
- [Configuration](#configuration)
- [How it works](#how-it-works)
- [Contributing](#contributing)
- [Q&A](#qa)

## Features

### Everything due, across every course, at a glance

The **To-do** panel merges everything due soon across all your courses into one list, color-coded by urgency. The **Detail** panel follows your selection and shows the description, due date, points, and submission status.

<p align="center">
  <img src="docs/assets/screenshot.png" alt="Main screen with assignment detail" width="100%">
</p>

| Icon | Meaning |
| :---: | --- |
| <img src="https://img.shields.io/badge/-%E2%9C%94-9ece6a?style=flat-square" alt="done"> | Submitted or graded |
| <img src="https://img.shields.io/badge/-%E2%97%B7-e0af68?style=flat-square" alt="due soon"> | Due within the next 72 hours |
| <img src="https://img.shields.io/badge/-%21-f7768e?style=flat-square" alt="overdue"> | Overdue |
| <img src="https://img.shields.io/badge/-%E2%9C%98-f7768e?style=flat-square" alt="missing"> | Marked missing by Canvas |

### One filter for every panel

Press `/` and start typing. The query narrows **Courses**, **Assignments**, and **To-do** at the same time, so you don't have to search three times to focus on one class.

<p align="center">
  <img src="docs/assets/filter.gif" alt="Shared filter" width="100%">
</p>

### Download course files in bulk

Press `f` on a course, check the files you want with `Space`, and press `Enter`. The overlay closes right away and the download runs in the background. A popup reports the result per file when it finishes, and everything is saved to a folder named after the course.

<p align="center">
  <img src="docs/assets/files.gif" alt="Downloading course files" width="100%">
</p>

### Grades overlay

Press `g` from anywhere to see your current score and letter grade in every course.

<p align="center">
  <img src="docs/assets/grades.png" alt="Grades overlay" width="100%">
</p>

### Works offline

The last successful sync is cached to disk. On launch, lazycanvas shows cached data immediately and refreshes in the background. If the network or the Canvas API is unavailable, the cached data stays on screen and the footer tells you the sync failed, instead of showing an error page.

## Requirements

- A Canvas LMS account and a [personal access token](#configuration)
- A terminal with a [Nerd Font](https://www.nerdfonts.com) for the status icons. Without one, the icons render as boxes; everything else still works.
- [Go](https://go.dev/dl/) 1.26 or newer, to install from source

## Installation

### Go

```sh
go install github.com/fariadepaula/lazycanvas@latest
```

### From source

```sh
git clone https://github.com/fariadepaula/lazycanvas.git
cd lazycanvas
go build -o lazycanvas .
```

## Usage

Just run:

```sh
lazycanvas
```

Tip: add an alias to your shell config:

```sh
echo "alias lc='lazycanvas'" >> ~/.zshrc
```

On first launch, lazycanvas asks for your institution's Canvas URL and an access token, then starts syncing. See [Configuration](#configuration).

<p align="center">
  <img src="docs/assets/splash.png" alt="lazycanvas on launch" width="100%">
</p>

## Keybindings

The footer always shows the keys for whatever panel or overlay has focus, and `?` opens the full reference in-app.

### Global

| Key | Action |
| --- | --- |
| `Tab` / `1`-`4` | Cycle or jump directly between panels |
| `j` / `k`, arrows | Move selection within a panel |
| `/` | Filter Courses, Assignments and To-do at once |
| `g` | Toggle the grades overlay |
| `s` | Sync now |
| `?` | Toggle the keybinding help overlay |
| `q` / `Ctrl+C` | Close the open overlay, or quit if none is open |

### Panels

| Panel | Key | Action |
| --- | --- | --- |
| Courses | `Enter` | Load the course's assignments |
| Courses | `f` | Browse and download course files |
| Assignments / To-do | `Enter` | Open the assignment in your browser |
| Detail | `Enter` | Expand to a full-screen overlay |

### Overlays

| Overlay | Key | Action |
| --- | --- | --- |
| Filter | `Enter` | Apply and close, keeping the filter active |
| Filter | `Esc` | Clear the filter and close |
| Course files | `Space` | Toggle a file's checkbox |
| Course files | `Enter` | Download checked files to `./<course>/` |
| Course files | `Esc` | Cancel without downloading |
| Detail / Help / Grades | `j` / `k` | Scroll |
| Detail / Help / Grades | `Esc` | Close |

## Configuration

You don't have to write a config file by hand. On first launch, a setup screen asks for:

1. **Canvas URL**: your institution's address, e.g. `https://yourschool.instructure.com`
2. **Access token**: create one in Canvas under **Account > Settings > New Access Token**

lazycanvas saves them to `config.yml` in your OS's standard config directory, with `0600` permissions since the file holds an access token:

| OS | Path |
| --- | --- |
| Linux | `~/.config/lazycanvas/config.yml` |
| macOS | `~/Library/Application Support/lazycanvas/config.yml` |
| Windows | `%AppData%\lazycanvas\config.yml` |

```yaml
instructure:
  url: https://yourschool.instructure.com
  access_token: <your token>
```

A `config.yml` in the current working directory takes priority, which is mainly useful for local development. The offline cache (`cache.json`) lives in the same directory.

## How it works

<details>
<summary><b>Implementation notes</b></summary>

- **Language and library**: Go, using `gocui` for the terminal UI. lazycanvas depends on an unreleased, tcell-based revision of gocui (rather than the last tagged, termbox-based release) because it needs real per-view `FrameColor`, `TitlePrefix`, and `Tabs` support to reproduce lazygit's border and title styling faithfully.
- **Canvas API client** (`internal/canvas`): a thin REST client that authenticates with a bearer token and follows Canvas's `Link`-header pagination (`rel="next"`) until it has the full result set, however many pages the API splits it into.
- **Offline-first data flow**: every sync (courses, assignments, to-do) writes to a local JSON cache in the same directory as `config.yml`. On launch, cached data renders instantly while a background sync refreshes it. If the sync fails, the cache stays on screen instead of an error page.
- **Layout** (`internal/ui`): the four content panels are laid out in two passes on every `gocui` layout call. First every view is created, then content is populated, since some content (like the to-do panel triggering a detail-panel refresh) reaches into other panels that must already exist.
- **Filtering**: one shared filter query applies to courses, assignments, and the to-do list at once, rather than being scoped per panel, so narrowing down to one topic doesn't require repeating the same search three times.
- **Modals**: detail expansion, help, course files, grades, the first-run setup form, and the download-result popup are all centered overlays sharing a common set of layout and keybinding helpers. Guards make sure global keys (like `q` or `Tab`) act on the open overlay instead of leaking through to the panel underneath.
- **Downloads**: checking files and pressing `Enter` closes the files overlay immediately and downloads in the background. A popup reports the result (with per-file success or failure) when the download actually finishes, so the overlay doesn't have to stay open the whole time.
- **Testing**: most of the UI logic is covered by tests running against a headless `gocui` instance (`gocui.NewGuiOpts{Headless: true}`), which exercises real modal, cursor, and rendering logic without a terminal attached.

</details>

```
lazycanvas/
├── main.go              # entry point: resolve config, start the UI
└── internal/
    ├── canvas/          # Canvas REST client + pagination
    ├── cache/           # offline JSON cache
    ├── config/          # config.yml load/save
    └── ui/              # gocui panels, overlays, keybindings
```

## Contributing

Issues and pull requests are welcome. Before opening a PR:

```sh
go build ./...
go vet ./...
go test ./...
```

CI runs the same checks on every push and pull request.

## Q&A

**Is this an official Canvas or Instructure product?**
No. It's a personal project built for my own coursework and isn't affiliated with Instructure.

**Does it work with any school's Canvas?**
It should work with any Canvas instance that lets students create personal access tokens. Some institutions disable this; if yours does, lazycanvas can't sign in.

**Can it submit assignments?**
No. lazycanvas is read-only: it lists, filters, shows details, and downloads files. `Enter` on an assignment opens it in your browser so you can submit there.

**Why are the icons showing up as boxes?**
Your terminal isn't using a [Nerd Font](https://www.nerdfonts.com). Install one and select it in your terminal's settings.

**Where is my token stored?**
In `config.yml` in your OS config directory, readable only by your user (`0600`).

## Alternatives

- The Canvas web dashboard and the official Canvas Student mobile app
- [lazygit](https://github.com/jesseduffield/lazygit) and [lazydocker](https://github.com/jesseduffield/lazydocker), not alternatives, but the inspiration for this project
