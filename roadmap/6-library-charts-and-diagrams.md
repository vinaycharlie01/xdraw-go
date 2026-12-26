# 6. Library, charts and diagrams

Prompts for the pending tasks of this phase of the [roadmap](../ROADMAP.md). Copy one into an AI that works in this repository. How they are used, and what all have in common, is in the [README](README.md).

- [6.1 Library](#61-library)
- [6.2 Shared libraries](#62-shared-libraries)
- [6.3 Charts from tables](#63-charts-from-tables)
- [6.4 Mermaid](#64-mermaid)

## 6.1 Library

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 6.1 of ROADMAP.md, "Library", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person keeps shapes to use again.

WHAT IT DOES
- The button at the top right opens a side bar with the own items and those of Xdraw. It can be docked.
- Selected elements are added with a click. A click on an item inserts it, dragging puts it where one lets go. Shift selects several, to remove or insert them together.
- It has a search, and a menu to open, save and reset. `.xdrawlib` and `.excalidrawlib` can be opened, versions 1 and 2.
- The library is kept on this computer.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/LibraryMenu.tsx
- frontend/packages/xdraw/components/LibraryMenuItems.tsx
- frontend/packages/xdraw/components/LibraryUnit.tsx
- frontend/packages/xdraw/components/LibraryMenuHeaderContent.tsx
- frontend/packages/xdraw/data/library.ts
- frontend/packages/xdraw/actions/actionAddToLibrary.ts
- frontend/packages/xdraw/components/Sidebar/Sidebar.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/library.test.tsx

WHERE IT GOES
- A new package `backend/internal/domain/library` for reading, merging and writing. An outgoing port to keep it, next to `Desk`. The side bar in `backend/internal/adapter/primary/ui/sidebar.go`.

WHAT TO TEST
- No steps to record without a library. Test in a table: files of both versions, adding the same twice, removing. Then insert into the editor: ids are new, groups and bindings stay.

TAKE CARE
- The pictures of the items are made once and kept.
- Two items are the same by their elements, not by their id: see `library.ts`.

OTHER TASKS
It builds on: 4.7 shares the side bar. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 6.2 Shared libraries

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 6.2 of ROADMAP.md, "Shared libraries", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person takes libraries of others, and publishes their own.

WHAT IT DOES
- "Browse libraries" opens the page of the server in the browser of the system. A library chosen there comes into the app, after the question `alerts.confirmAddLibrary`.
- "Publish" opens a form with name, author, description, website and a name for each item, checks it, and sends it.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/PublishLibrary.tsx
- frontend/packages/xdraw/components/LibraryMenuBrowseButton.tsx
- frontend/packages/xdraw/data/library.ts

WHERE IT GOES
- The server exists: `backend/internal/service/libraries.go` and "Shape libraries" in `backend/README.md`. The app needs an outgoing port with an HTTP adapter for it.

WHAT TO TEST
- No steps to record. Test the adapter against the real server of `backend/internal/adapter/primary/web`, started in the test.

TAKE CARE
- How does a page in the browser reach the app? An `xdraw://` address or a list inside of the app: propose one, say why, and write it into `backend/README.md`.
- Only load from addresses the source allows.

OTHER TASKS
It builds on: 6.1. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 6.3 Charts from tables

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 6.3 of ROADMAP.md, "Charts from tables", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A pasted table becomes a chart.

WHAT IT DOES
- Pasted cells, separated by tabs or commas, with numbers open a dialog with a bar, a line and a radar chart, as far as the data allows, or the plain text.
- The chosen chart is inserted as ordinary elements in a group.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/charts/charts.parse.ts
- frontend/packages/xdraw/charts/charts.bar.ts
- frontend/packages/xdraw/charts/charts.line.ts
- frontend/packages/xdraw/charts/charts.radar.ts
- frontend/packages/xdraw/charts/charts.helpers.ts
- frontend/packages/xdraw/components/PasteChartDialog.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/charts.test.tsx

WHERE IT GOES
- A new package `backend/internal/domain/chart`: text in, elements out. The dialog in `backend/internal/adapter/primary/ui/` with the helper of task 4.9.

WHAT TO TEST
- tables with 1, 2 and 5 columns, with and without a head, with currency signs, percent, negative numbers and gaps, each as every chart

TAKE CARE
- The colors are chosen at random: compare them as `seeded` cases, or give both the same source of chance.

OTHER TASKS
It builds on: 5.6 for the step `paste`, 4.9 for the dialog. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 6.4 Mermaid

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 6.4 of ROADMAP.md, "Mermaid", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A Mermaid text becomes shapes.

WHAT IT DOES
- The dialog "Mermaid" has the text on the left and the picture on the right, with errors below. "Insert" puts it on the canvas.
- Flowcharts, sequence and class diagrams become elements, with elbow arrows in flowcharts. Other kinds become one image.
- Pasting a text that looks like Mermaid does the same.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/mermaid.ts
- frontend/packages/xdraw/components/TTDDialog/MermaidToXdraw.tsx
- frontend/packages/xdraw/components/TTDDialog/common.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/MermaidToXdraw.test.tsx

WHERE IT GOES
- `backend/internal/domain/mermaid` has a parser for flowcharts and sequence diagrams already, and `domain/diagram` their layout, for the MCP server. They don't look as in the old app yet. A parser per kind, then the layout, then elements.
- The old app uses the npm package `@excalidraw/mermaid-to-excalidraw`, which uses Mermaid and its layout by dagre. Both need a counterpart in Go.

WHAT TO TEST
- No steps to record. Convert the examples of the package and of the Mermaid documentation in the old app, save the elements, and compare: the same shapes, texts and connections, and places within a tolerance.

TAKE CARE
- Larger than all others. Split it and add the parts to the roadmap: 1. parser and layout of flowcharts, 2. sequence, 3. class, 4. dialog and paste, 5. other kinds.
- Without a browser other kinds can't be drawn as in Mermaid. Say so in the dialog, until there is a way.
- Check the licence of what you port.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```
