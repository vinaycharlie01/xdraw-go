# 4. Look of the app

Prompts for the pending tasks of this phase of the [roadmap](../ROADMAP.md). Copy one into an AI that works in this repository. How they are used, and what all have in common, is in the [README](README.md).

- [4.1 Dark mode](#41-dark-mode)
- [4.2 Languages](#42-languages)
- [4.3 Zoom menu and zoom to fit](#43-zoom-menu-and-zoom-to-fit)
- [4.4 Pages by key](#44-pages-by-key)
- [4.5 Scrollbars and the way back](#45-scrollbars-and-the-way-back)
- [4.6 Minimap](#46-minimap)
- [4.7 Search on the canvas](#47-search-on-the-canvas)
- [4.8 Command palette](#48-command-palette)
- [4.9 Help](#49-help)
- [4.10 Properties in numbers](#410-properties-in-numbers)
- [4.11 Zen mode and view mode](#411-zen-mode-and-view-mode)
- [4.12 Preferences](#412-preferences)
- [4.13 Welcome screen](#413-welcome-screen)
- [4.14 Questions before a drawing is lost](#414-questions-before-a-drawing-is-lost)
- [4.15 All hints](#415-all-hints)
- [4.16 Toolbar](#416-toolbar)
- [4.17 Small windows and touch](#417-small-windows-and-touch)
- [4.18 Short messages](#418-short-messages)

## 4.1 Dark mode

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.1 of ROADMAP.md, "Dark mode", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person chooses light, dark or that of the system.

WHAT IT DOES
- Alt+Shift+D switches. The main menu has three buttons: light, dark and system.
- The window and the drawing change. Colors of the drawing are converted when it is drawn, never in the file.
- Images aren't inverted, as the source has it for each kind. The choice is kept.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionCanvas.tsx
- frontend/packages/xdraw/components/DarkModeToggle.tsx
- frontend/packages/xdraw/css/theme.scss
- frontend/xdraw-app/adapters/primary/ui/useHandleAppTheme.ts
- frontend/packages/xdraw/components/main-menu/DefaultItems.tsx

WHERE IT GOES
- Colors of elements: `backend/internal/domain/color/dark.go` and `Look.Dark` in `backend/internal/domain/element/shape.go`. The colors of the window are in `backend/internal/adapter/primary/ui/`: gather them in one theme with two sets, so that no color is written twice.

WHAT TO TEST
- No steps to record. Take pictures of both apps with the same drawing, dialogs and menus, and compare them. Add the theme to `TestLook`.

TAKE CARE
- Cached pictures of elements have to be drawn again.
- Follow the system while the app runs: look for what mygo offers.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.2 Languages

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.2 of ROADMAP.md, "Languages", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person uses the app in their language.

WHAT IT DOES
- The main menu has a list of the languages with their own names. The choice is kept, and the first one is that of the system.
- Texts that a language lacks are English. Right-to-left languages mirror the window, not the drawing.

OLD SOURCE, at commit bab6b59
- frontend/xdraw-app/adapters/primary/ui/language/LanguageList.tsx
- frontend/packages/xdraw/i18n.ts
- frontend/packages/xdraw/locales/en.json

OLD TESTS, for more cases
- frontend/xdraw-app/tests/LanguageList.test.tsx

WHERE IT GOES
- `backend/internal/domain/locale` has `en.json`. Take the other files from `X/locales` unchanged. JSON is fine: it isn't a language of the web.
- Every text of `backend/internal/adapter/primary/ui/` comes from there. Look for ones that don't.

WHAT TO TEST
- No steps to record. Test in a table that every language loads, has the same placeholders as English, and falls back. Take pictures in German, Arabic and Japanese.

TAKE CARE
- The list has only languages above a threshold of completeness: see `i18n.ts`.
- The fonts of the window need the letters of all these languages.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.3 Zoom menu and zoom to fit

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.3 of ROADMAP.md, "Zoom menu and zoom to fit", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person gets the whole drawing or the selection into view.

WHAT IT DOES
- Shift+1 fits all elements, Shift+2 the selection in the window, and Shift+3 fits the selection as `zoomToFitSelection` does.
- The number between the zoom buttons opens a menu with these and with fixed steps, as the source has them.
- The canvas moves there smoothly, if the source animates it.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionCanvas.tsx
- frontend/packages/xdraw/components/App.viewport.ts
- frontend/packages/xdraw/viewport.ts
- frontend/packages/xdraw/components/Actions.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/fitToContent.test.tsx
- frontend/packages/xdraw/tests/zoomMenu.test.tsx

WHERE IT GOES
- `backend/internal/domain/editor/view.go`. The menu in `backend/internal/adapter/primary/ui/menus.go`.

WHAT TO TEST
- each key with one small, one huge and several elements
- with an empty canvas
- with a selection and without
- from another zoom and scroll

TAKE CARE
- The panels take space from the view: the source leaves them out (`getOffsets` or similar). Steps are rounded.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.4 Pages by key

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.4 of ROADMAP.md, "Pages by key", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person moves by a whole window.

WHAT IT DOES
- Page up and page down move the canvas by the height of the window, and with Shift by its width.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/App.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/scroll.test.tsx

WHERE IT GOES
- `Press` of the editor and `backend/internal/domain/editor/view.go`. Two more keys in `backend/internal/adapter/primary/ui/keys.go`.

WHAT TO TEST
- each key and Shift+key
- at zoom 2 and 0.5
- while writing a text: nothing happens

TAKE CARE
- Search for `KEYS.PAGE_UP`.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.5 Scrollbars and the way back

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.5 of ROADMAP.md, "Scrollbars and the way back", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person sees where they are, and finds back to the drawing.

WHAT IT DOES
- Two bars at the bottom and the right show the part in view, and can be dragged. They show when there is more than the window.
- When nothing of the drawing is in view, a button at the bottom says "Scroll back to content" and goes there.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/scene/scrollbars.ts
- frontend/packages/xdraw/components/App.tsx
- frontend/packages/xdraw/components/LayerUI.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/scroll.test.tsx

WHERE IT GOES
- The boxes of the bars in `backend/internal/domain/editor/view.go`, with the margin of 4 and width of 6. Drawn in `backend/internal/adapter/primary/ui/canvas.go`.

WHAT TO TEST
- drag each bar
- a press beside the bar
- with the button: the scroll afterwards

TAKE CARE
- A press on a bar must not draw or select. The places of the bars change with right-to-left languages.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.6 Minimap

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.6 of ROADMAP.md, "Minimap", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A small picture of the whole drawing.

WHAT IT DOES
- A toggle in the menu of the canvas and in Preferences shows it in a corner. It shows all elements and the part in view.
- Clicking or dragging in it moves the canvas. The wheel does what the source has.
- The choice is kept (`minimapEnabled`).

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/Minimap/Minimap.tsx
- frontend/packages/xdraw/components/Minimap/minimap-controller.chunk.ts
- frontend/packages/xdraw/components/Minimap/minimap-shared.chunk.ts
- frontend/packages/xdraw/actions/actionToggleMinimap.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/minimap.test.tsx

WHERE IT GOES
- What is where (scale, margins, from a point to the scroll) are rules: `backend/internal/domain/editor/view.go`. The picture in a new file `backend/internal/adapter/primary/ui/minimap.go`, drawn with the functions of `draw.go`.

WHAT TO TEST
- No steps before the toggle can be reached. Then: click and drag in the map. Test the math in a table.

TAKE CARE
- The old app draws it in a worker. Here it must not slow down drawing: keep the picture, and draw it again a little after the last change.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.7 Search on the canvas

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.7 of ROADMAP.md, "Search on the canvas", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person finds text in the drawing.

WHAT IT DOES
- Ctrl+F opens the side bar with a search field, and Ctrl+F again selects what is in it. Results are grouped into frames (by name) and texts, with their number.
- Matches are marked on the canvas. Enter and the arrow down go to the next, Shift+Enter and the arrow up to the one before. The canvas moves and zooms so that one can read it.
- Escape closes it.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/SearchMenu.tsx
- frontend/packages/xdraw/actions/actionToggleSearchMenu.ts
- frontend/packages/xdraw/components/DefaultSidebar.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/search.test.tsx

WHERE IT GOES
- Finding and the boxes of the matches in a new file `backend/internal/domain/editor/search.go`. The side bar in a new file `backend/internal/adapter/primary/ui/sidebar.go`, which task 6.1 uses too.

WHAT TO TEST
- the scroll and zoom after going to the first and third match
- with text in labels, in wrapped lines and in turned elements
- upper and lower case
- signs such as `(` and `*`

TAKE CARE
- A match can go over two wrapped lines.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.8 Command palette

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.8 of ROADMAP.md, "Command palette", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person finds every action by typing.

WHAT IT DOES
- Ctrl+/ and Ctrl+Shift+P open it. Ctrl+P only shows a message with the right shortcut (`commandPalette.shortcutHint`).
- Actions are grouped into App, Export, Tools, Editor, Elements, Links and Library, with icons and shortcuts. Only those that can be used now show. The last one used is on top.
- Typing filters, also by other words for the same (`keywords`). Arrow keys, Enter and Escape work.
- "Convert to polygon" is only here, not in the panel: see `actionTogglePolygon`. The rule is in `internal/domain/editor/polygon.go`.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/CommandPalette/CommandPalette.tsx
- frontend/packages/xdraw/components/CommandPalette/categories.ts
- frontend/packages/xdraw/actions/shortcuts.ts
- frontend/packages/xdraw/deburr.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/commandPalette.test.tsx

WHERE IT GOES
- One table of actions with name, group, keywords, shortcut, whether it can be used, and what it does. The main menu, the right-click menu (task 2.14), the help (task 4.9) and the palette read from it.

WHAT TO TEST
- the result of some actions, chosen with `key` steps after opening the palette

TAKE CARE
- The order of the results is that of the matching in the source: port that, with a table of tests.

OTHER TASKS
It builds on: 2.14, 4.9 can come before or after. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.9 Help

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.9 of ROADMAP.md, "Help", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person looks up the shortcuts.

WHAT IT DOES
- `?` and the button at the bottom right open a dialog with three groups: tools, view and editor. All rows and their order are in the source.
- Keys are shown for the system: Cmd and Option on a Mac.
- The links on top lead to pages of this project, or stay out.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/HelpDialog.tsx
- frontend/packages/xdraw/shortcut.ts
- frontend/packages/xdraw/actions/shortcuts.ts

WHERE IT GOES
- The first dialog of the app: a helper for dialogs in a new file `backend/internal/adapter/primary/ui/dialog.go`, with a title, a button to close it, Escape and a dimmed window. Later tasks use it.

WHAT TO TEST
- open with `?`, close with Escape: tool and selection stay

TAKE CARE
- Only list what works. Whoever adds a shortcut adds its row.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.10 Properties in numbers

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.10 of ROADMAP.md, "Properties in numbers", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person reads and edits position, size and angle in numbers.

WHAT IT DOES
- Alt+/ opens the panel. "General" has the number of shapes and the size of the drawing, "Shape properties" X, Y, W, H, angle, font size, and start and sweep of pie slices.
- One can type into a field, or drag its label to change the number. With Shift the number is rounded to steps: `STEP_SIZE` in each file.
- With several elements or a group selected it says "Mixed" where they differ, and a change applies to all as the source has it.
- The step of the grid can be edited too.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/Stats/index.tsx
- frontend/packages/xdraw/components/Stats/DragInput.tsx
- frontend/packages/xdraw/components/Stats/Dimension.tsx
- frontend/packages/xdraw/components/Stats/MultiDimension.tsx
- frontend/packages/xdraw/components/Stats/Position.tsx
- frontend/packages/xdraw/components/Stats/MultiPosition.tsx
- frontend/packages/xdraw/components/Stats/Angle.tsx
- frontend/packages/xdraw/components/Stats/utils.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/components/Stats/stats.test.tsx

WHERE IT GOES
- The changes as methods of the editor in a new file `backend/internal/domain/editor/numbers.go`, the panel in `backend/internal/adapter/primary/ui/numbers.go`.

WHAT TO TEST
- set each number on each type
- on a turned element, one with a label, one with attached arrows
- on two elements and a group
- zero, a negative and no number at all
- undo

TAKE CARE
- The recorder needs a step that fills a field by its test id. X and Y of a turned element aren't those in the file.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.11 Zen mode and view mode

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.11 of ROADMAP.md, "Zen mode and view mode", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person hides the panels, or only looks.

WHAT IT DOES
- Alt+Z hides everything but the toolbar and what the source keeps, with a button to leave it.
- Alt+R is for viewing: nothing can be changed or selected, dragging pans, links and the laser work. Escape there goes back to the selection tool.
- Panels move out and in smoothly.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionToggleZenMode.tsx
- frontend/packages/xdraw/actions/actionToggleViewMode.tsx
- frontend/packages/xdraw/components/LayerUI.tsx
- frontend/packages/xdraw/components/App.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/viewMode.test.tsx

WHERE IT GOES
- A flag of the editor for viewing, which every change asks. A single place for that, such as in `change` and `capture`.

WHAT TO TEST
- every tool key, delete, paste, Ctrl+Z, drag and double click in view mode
- back to editing afterwards
- selection before and after

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.12 Preferences

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.12 of ROADMAP.md, "Preferences", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person sets how the app behaves.

WHAT IT DOES
- The main menu has the item "Preferences" with a menu beside it: tool lock, box selection (wrap or overlap), input (automatic, trackpad or mouse), snap to objects, arrow binding, snap to midpoints, toolbar hints, grid, zen mode, view mode, minimap and properties. In the order of the source, and only those that work.
- Mouse or trackpad decides what the wheel does: zoom or pan.
- All are kept for the next start.
- "Snap to objects" is in the main menu itself until then: move it.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/main-menu/DefaultItems.tsx
- frontend/packages/xdraw/actions/actionToggleShowHints.tsx
- frontend/packages/xdraw/components/App.wheel.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/wheel.test.tsx

WHERE IT GOES
- `backend/internal/adapter/primary/ui/menus.go`, and the rule of the wheel in `backend/internal/domain/editor/view.go`. Settings are kept through the port `Desk` in `backend/internal/port/desktop.go`.

WHAT TO TEST
- the wheel with each kind of input, with and without Ctrl and Shift
- hints off: no hint

TAKE CARE
- The recorder has to open the menu first, by the test ids of its items.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.13 Welcome screen

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.13 of ROADMAP.md, "Welcome screen", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
An empty canvas greets with where to start.

WHAT IT DOES
- The logo, two lines of text, and items for opening, help, live collaboration and so on, for what exists. Hand-drawn arrows point to the menu, the toolbar and the help.
- It shows with an empty canvas and the selection tool, and goes with the first element.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/welcome-screen/WelcomeScreen.Center.tsx
- frontend/packages/xdraw/components/welcome-screen/WelcomeScreen.Hints.tsx
- frontend/xdraw-app/adapters/primary/ui/components/AppWelcomeScreen.tsx

WHERE IT GOES
- A new file `backend/internal/adapter/primary/ui/welcome.go`. Texts are in `welcomeScreen` of the locale. The drawing is on this computer now, so the text about the server doesn't fit: say what is true.

WHAT TO TEST
- No steps to record. A test for when it shows, and a picture in `TestLook`.

TAKE CARE
- It must not take clicks beside its items: one can draw through it.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.14 Questions before a drawing is lost

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.14 of ROADMAP.md, "Questions before a drawing is lost", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person is asked before the drawing is replaced or cleared.

WHAT IT DOES
- Ctrl+Delete, Ctrl+Backspace and "Reset the canvas" ask first (`clearCanvasDialog`, `alerts.clearReset`).
- Opening a file while there is a drawing asks, and offers to save it first (`overwriteConfirm`).
- Enter confirms, Escape cancels.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/ActiveConfirmDialog.tsx
- frontend/packages/xdraw/components/ConfirmDialog.tsx
- frontend/packages/xdraw/components/OverwriteConfirm/OverwriteConfirm.tsx
- frontend/packages/xdraw/components/OverwriteConfirm/OverwriteConfirmActions.tsx
- frontend/packages/xdraw/actions/actionCanvas.tsx

WHERE IT GOES
- With the helper for dialogs of task 4.9. Clearing keeps what the source keeps, such as the settings of the view.

WHAT TO TEST
- clear with a drawing and confirm, cancel, and undo after it
- the style and tool afterwards

TAKE CARE
- Check what the reset does today in `backend/internal/adapter/primary/ui/menus.go`.

OTHER TASKS
It builds on: 4.9 for the dialog. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.15 All hints

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.15 of ROADMAP.md, "All hints", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
The hint always says what can be done now, and only what works.

WHAT IT DOES
- Go through `getHints` in the source from top to bottom, and give each condition a row in the tables.
- Missing or to be checked: hints while resizing, turning, dragging the end of an arrow, writing, over elements that lie on each other, for cropping, snapping, point editing and searching.
- The hint next to the pointer (`CursorHint.tsx`) too.
- Hints can be turned off (`showHints`).

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/HintViewer.tsx
- frontend/packages/xdraw/components/CursorHint.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/cursorHint.test.tsx

WHERE IT GOES
- `hint` in `backend/internal/adapter/primary/ui/toolbar.go`. What it depends on are methods of the editor.

WHAT TO TEST
- one per hint, that ends while it shows, such as `hold` or a `key`

TAKE CARE
- Hints of tasks that aren't done yet show already in some cases, as the old app shows them. They stay, as these cases want them.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.16 Toolbar

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.16 of ROADMAP.md, "Toolbar", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
The toolbar does what the old one does.

WHAT IT DOES
- A sticky note can be dragged from the toolbar to the canvas, and is there where one lets go, ready to write. See `DRAGGABLE_TOOLS` for which tools can.
- In narrow windows tools move into the menu at its end, one after the other.
- With a pen the pen mode comes on: fingers pan and only the pen draws. A button turns it off.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/Toolbar.tsx
- frontend/packages/xdraw/components/Tools.tsx
- frontend/packages/xdraw/components/App.toolDrag.ts
- frontend/packages/xdraw/components/PenModeButton.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/toolDrag.test.tsx

WHERE IT GOES
- `backend/internal/adapter/primary/ui/toolbar.go`. What a drop creates is a method of the editor.

WHAT TO TEST
- drag the note to the canvas, to a frame, and back to the toolbar
- Escape while dragging
- type right after the drop

TAKE CARE
- Find out whether mygo tells pen, finger and mouse apart. If it doesn't, do the rest and keep pen mode in the roadmap as a task of its own.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.17 Small windows and touch

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.17 of ROADMAP.md, "Small windows and touch", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
The app can be used in a small window and by touch.

WHAT IT DOES
- Below the widths of the source the layout for phones shows: a toolbar at the bottom, the panel as a sheet, and the menu in a corner.
- Two fingers pan and zoom. A long press (500 ms) opens the right-click menu.
- Handles are larger for touch.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/MobileMenu.tsx
- frontend/packages/xdraw/components/MobileToolbar.tsx
- frontend/packages/common/src/editorInterface.ts
- frontend/packages/xdraw/components/LayerUI.tsx
- frontend/packages/xdraw/gesture.ts

OLD TESTS, for more cases
- frontend/xdraw-app/tests/MobileMenu.test.tsx

WHERE IT GOES
- The layout follows from the size of the window: one function that says which, with a table of tests. Then `backend/internal/adapter/primary/ui/app.go`.

WHAT TO TEST
- No steps to record at this size. Take pictures at 400x800 and 800x600 of both apps.

TAKE CARE
- Find out what mygo tells about touch. What it can't do goes into the roadmap as a task of its own, with the reason.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 4.18 Short messages

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 4.18 of ROADMAP.md, "Short messages", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
The app says what it did.

WHAT IT DOES
- A small message at the bottom shows, such as `toast.copyStyles`, and goes by itself after 5 seconds, or by its cross if it has one. It can have a link that does something. It stays while the pointer is on it.
- A new message replaces the one before.
- Go through all uses of `toast` in the source, and add those for what works already: copied, saved, and a replaced drawing with the way to undo it.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/Toast.tsx
- frontend/packages/xdraw/components/App.tsx
- frontend/packages/xdraw/components/App.clipboard.ts

WHERE IT GOES
- A method of the app that shows a text, in a new file `backend/internal/adapter/primary/ui/toast.go`, with the clock of `Config.Later`.

WHAT TO TEST
- No steps to record. Test with the clock: it shows, it goes, it stays under the pointer, a second one replaces it.

TAKE CARE
- Good to do early: many tasks want it.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```
