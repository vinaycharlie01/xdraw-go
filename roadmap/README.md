# Prompts for the roadmap

Every pending task of the [roadmap](../ROADMAP.md) has a prompt here. It tells an AI all it needs to do the task: what the feature does, where it is in the old app, where it goes in Go, what to test and when it is done.

## Give a task to an AI

1. Open this repository in an AI that can read and change files and run commands. A chat alone isn't enough.
2. Pick the first open task in the roadmap and click its number. Tasks that need another one first say so.
3. Copy the whole block into the AI.

Or let it find the task itself:

```text
You work on Xdraw. You are in its repository. Read CLAUDE.md, backend/README.md, ROADMAP.md and roadmap/README.md.
Take the first task in ROADMAP.md that is open and whose needed tasks are done. Its number links to its prompt in roadmap/. Follow that prompt completely.
Do one task only. Then stop, and tell what you did, what you checked and how, and what is still different.
```

To go on until you stop it, replace the last line with: `When the task is done and committed, go on with the next one.`

| Phase | Prompts |
| --- | --- |
| 2 | [Selecting and arranging](2-selecting-and-arranging.md) |
| 3 | [Shapes, text and style](3-shapes-text-and-style.md) |
| 4 | [Look of the app](4-look-of-the-app.md) |
| 5 | [Files and clipboard](5-files-and-clipboard.md) |
| 6 | [Library, charts and diagrams](6-library-charts-and-diagrams.md) |
| 7 | [Working together](7-working-together.md) |
| 8 | [AI and the web](8-ai-and-the-web.md) |

The rest of this page is for the AI that does a task.

## Rules

- The old app decides what is right, down to the pixel: its source, and what it does when you run it. A prompt is a summary, and can be wrong. Don't guess what you can look up or record.
- Go only. No HTML, CSS, TypeScript or JavaScript files. No web view.
- Never change what was recorded, nor remove, skip or weaken a test, to make a test pass.
- One task at a time, on a branch, not on the main one. Leave what doesn't belong to the task alone.
- If a task can't be done as described, do the part that can, say why, and add what is left to the roadmap as a task of its own. Never tick what is half done.
- New dependencies need a reason: say which ones you compared. Check their licence.

## 1. Get the old app

It is in the history of this repository, at commit `bab6b59`. Put it beside this folder, with the changes that the recorder needs, and the cases of today:

```sh
git worktree add --detach ../xdraw-old bab6b59
git -C ../xdraw-old apply "$PWD/roadmap/recorder.patch"
cp backend/internal/domain/editor/editortest/cases.json ../xdraw-old/backend/internal/domain/editor/editortest/
```

Start it, which needs Node.js 22, pnpm and [task](https://taskfile.dev), and leave it running:

```sh
cd ../xdraw-old && task serve   # http://localhost:3002
```

Paths in the prompts that start with `frontend/` are in that folder. Without `task`, run the commands that are listed in `Taskfile.yml` under its name.

If you can't run it, read its source with `git show bab6b59:<path>`, write tests from it and from its old tests, and say clearly that nothing was recorded. Then the task isn't ticked.

Never commit in `../xdraw-old`. Remove it at the end with `git worktree remove --force ../xdraw-old`.

## 2. Record what it does

A case is a row in `backend/internal/domain/editor/editortest/cases.json`: a name, the steps, and what they led to. You write the name and the steps. The recorder writes the rest.

Add rows at the end of the file **in `../xdraw-old`**, with an empty result:

```json
{"name":"align left of two","steps":["key r","drag 300,300 400,380","key r","drag 600,450 720,550","ctrl a","ctrl+shift ArrowLeft"],"want":{}}
```

| Step | Does |
| --- | --- |
| `click rectangle` | Clicks a tool of the toolbar, or `lock` |
| `choose sharp-arrow` | Clicks what has this `data-testid`, such as a button of the panel |
| `choose break-polygon` | Breaks the selected polygons with the button of the panel, which has no `data-testid` |
| `choose align-left`, `choose distribute-x` | Clicks a button that arranges the selection. The others are `align-center-x`, `align-right`, `align-top`, `align-center-y`, `align-bottom` and `distribute-y` |
| `choose arrowBinding`, `choose midpointSnapping` | Switches a setting in the menu of the canvas |
| `choose unlockAllElements` | Unlocks all, in the menu of the canvas |
| `choose boxSelection-overlap`, `choose boxSelection-contain` | Chooses what a selection box takes, in the preferences of the main menu |
| `choose sloppiness-architect` | Draws without sloppiness, so that a curved line has the same box each time |
| `choose arrowhead_end circle` | Opens the picker of an end of an arrow, picks an arrowhead or `none`, and closes it. The other end is `arrowhead_start` |
| `key a`, `key Enter` | Presses and releases a key, named as in `KeyboardEvent.key` |
| `type hello` | Types a text |
| `hold`, `release` | Holds and releases the space key |
| `hold shift`, `release shift` | Presses `shift`, `ctrl` or `alt` on its own, and lets go of it. It stays held for the steps in between |
| `tap 300,300` | Clicks at a point of the window |
| `double 300,300` | Double clicks |
| `move 300,300` | Moves the pointer |
| `drag 300,300 350,320 400,380` | Presses at the first point, goes through the others, releases at the last |
| `press 300,300 350,320`, `drop 400,380` | A drag in two parts, to do something in between: `press` doesn't release, `drop` goes on and does |
| `let go` | Releases the button where the pointer is |
| `wheel 640,400 0,100` | Turns the wheel at a point |

`shift+`, `ctrl+` and `alt+` in front of a step of the mouse hold these keys, such as `shift+drag 300,300 400,350`. To press one in the middle of a drag, write `press 300,300 350,320` and then `ctrl+drop 400,380`. With another key it is `ctrl a` or `ctrl+shift z`, without `key`. The window is 1280 by 800, and the pointer ends at 640, 720. Look at the rows that are there for examples.

Then record, only your cases, and copy the file back:

```sh
cd ../xdraw-old/backend
(cd tools/uiparity && go build -o ../../bin/uiparity .)
bin/uiparity -record -run '^align' internal/domain/editor/editortest/cases.json
cp internal/domain/editor/editortest/cases.json ../../xdraw/backend/internal/domain/editor/editortest/   # the folder of this repository
```

It finds an installed Chromium, or takes the one that `-chromium` or `CHROMIUM` names. Afterwards:

- Read what was recorded. If a case did nothing, its steps are wrong.
- `git diff` must only show new rows. If an old one changed, find out why.
- Record a case twice if chance or time could play a part in it. If it differs, change its steps.
- Give a feature 10 to 40 cases: the usual way, the edges (just inside, just outside), modifier keys, turned and grouped elements, labels, frames, attached arrows, another zoom, and undo.

**A new kind of step** has to be added in four places: `parse` in `backend/tools/uiparity/play.go` of the old app, `Parse` in `editortest.go`, `play` in `editor_test.go` and `play` in `ui_test.go`. The first one is lost with the old app, so save it here:

```sh
git -C ../xdraw-old diff backend/tools > roadmap/recorder.patch
```

**What can't be recorded**, such as dialogs, colors or files, gets a table of tests with what the source says. Compare pictures too: `TestLook` in `ui_test.go` writes pictures of the window into the folder that `XDRAW_SHOTS` names, and a browser makes those of the old app.

## 3. Port it

| What | Where, in `backend/internal` |
| --- | --- |
| Rules about elements, without an editor | `domain/element`, or a new package beside it if it is large |
| What mouse and keys do, selection, history | `domain/editor`. It knows nothing of windows |
| Panels, menus, dialogs, drawing on the screen | `adapter/primary/ui`. It decides nothing, it asks the editor |
| Files, network, clipboard, dialogs of the system | An interface in `port`, a package in `adapter/secondary`, and wired in `cmd/xdraw-app/main.go` |
| Steps that use a port | `service` |

Reuse what is there. In the editor:

| Function | For |
| --- | --- |
| `Press` | Every shortcut |
| `changeOne`, `change`, `place`, `add` | Every change of elements |
| `capture` | One step of the history |
| `Restyle`, `SetArrowType` | The style of the selection and of new elements |

In the window:

| Function | For |
| --- | --- |
| `sectionsOf`, `section`, `choices`, `square` | The panel |
| `a.act`, `a.do`, `a.press` | Doing something and drawing again |
| `a.Texts.Text("labels.group")` | Every text. They are all in `domain/locale/en.json` |
| `icons/*.svg` | Icons. New ones come from `frontend/packages/xdraw/components/icons.tsx` |

New buttons get the `data-testid` of the old app: in `buttons` in `editor_test.go` and in `panel` in `ui_test.go`, so that `choose` works in both.

Port the source function by function, with the same order of calculations, as results have to match to 0.001. Write Go, not TypeScript in Go: the style is that of the files around it. Comments say why, not what.

The window is drawn with [mygo](https://github.com/egoist/mygo). Its version is in `go.mod`: read its source in the module cache (`go list -m -f '{{.Dir}}' github.com/egoist/mygo`) instead of guessing.

## 4. Check it

```sh
task check   # gofmt, go vet, golangci-lint, and all tests with the race detector
```

All old cases have to pass too. Start the app with `task app`, if there is a screen, and try the feature. Compare a picture of it with the old app.

If a case can't be the same, because the old app has a bug or the port is better on purpose, add it to `Different` in `editortest.go` with the reason, and to "Different on purpose" in the roadmap. That is an exception to explain, not a way to finish.

## 5. Finish it

In the same commit as the feature:

1. In `ROADMAP.md`, turn `- [ ] [**1.5**](…)` into `- [x] **1.5**`.
2. Change the counts there: the number of pending features at the top, the row of the phase, and the total.
3. Delete the prompt of the task here, with its line in the list at the top of the file. With the last one of a phase the file goes too.
4. If shortcuts, commands or folders changed, change `README.md` or `backend/README.md` too.

Write a commit message that says what one can do now. Then report: what you did, how many cases were recorded and pass, what you compared by eye, and what is still different.
