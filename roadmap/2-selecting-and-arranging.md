# 2. Selecting and arranging

Prompts for the pending tasks of this phase of the [roadmap](../ROADMAP.md). Copy one into an AI that works in this repository. How they are used, and what all have in common, is in the [README](README.md).

- [2.10 Lasso selection](#210-lasso-selection)
- [2.12 Change the type of a shape](#212-change-the-type-of-a-shape)
- [2.13 Frame tools](#213-frame-tools)
- [2.14 Right-click menu](#214-right-click-menu)

## 2.10 Lasso selection

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.10 of ROADMAP.md, "Lasso selection", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person selects by drawing around elements.

WHAT IT DOES
- The menu of the selection button in the toolbar has "lasso". The chosen one of the two is what `V` and `1` give from then on (`preferredSelectionTool`). The same button again switches between the two.
- What the path encloses is selected, or also what it touches, depending on task 2.11. Shift adds to the selection.
- Groups are selected as a whole, and what a frame cuts off doesn't count.
- The path is drawn dashed, and the dashes run.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/lasso/index.ts
- frontend/packages/xdraw/lasso/LassoPath.ts
- frontend/packages/xdraw/lasso/utils.ts
- frontend/packages/xdraw/components/App.selectionTool.ts
- frontend/packages/xdraw/components/Tools.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/lasso.test.tsx

WHERE IT GOES
- The state of the tool exists: a case has the tool `lasso` already (`backend/internal/domain/tool/state.go`). The rules in a new file `backend/internal/domain/editor/lasso.go`.

WHAT TO TEST
- around one, two and half of one
- with a hole
- over a group, a frame, a label and an arrow
- with Shift
- at zoom 2
- a click without a drag

TAKE CARE
- The recorder needs paths with many points: `drag` takes any number of them.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 2.12 Change the type of a shape

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.12 of ROADMAP.md, "Change the type of a shape", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
Tab turns shapes into other types.

WHAT IT DOES
- With rectangles, diamonds or ellipses selected, Tab opens a small panel below them, and each further Tab goes to the next type, Shift+Tab to the one before.
- Lines and arrows go through line, sharp, curved and elbow arrow.
- Escape or Enter closes the panel. The size stays, labels are fitted again, and attached arrows stay attached.
- Going round restores what an element had before, such as its points: see the caches in the source.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/ConvertElementTypePopup.tsx
- frontend/packages/xdraw/actions/actionToggleShapeSwitch.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/convertElementType.test.tsx
- frontend/packages/xdraw/tests/convertElementType.binding.test.tsx

WHERE IT GOES
- A new file `backend/internal/domain/editor/convert.go`. `SetArrowType` in `arrowtype.go` has the arrows already. The panel goes in `backend/internal/adapter/primary/ui/canvas.go`.

WHAT TO TEST
- Tab once, three times and with Shift for each type
- with a label, with attached arrows, with two different shapes
- lines of 2 and 4 points through all types and back
- a click on the panel
- undo

TAKE CARE
- Tab must not move the focus of the window.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 2.13 Frame tools

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.13 of ROADMAP.md, "Frame tools", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person works with frames as with sheets of paper.

WHAT IT DOES
- Wrap the selection in a frame, select all in a frame, take all out of it, and remove the frame alone.
- A double click on the name, or Enter, renames it. An empty name gives the default one.
- What lies in a frame is cut off at its edge. The settings for that, for the name and for the outline are in `frameRendering`.
- A frame that is resized takes in what it then surrounds, and lets go of what is out of it. While it is resized, a box shows around each of them (`getElementsInResizingFrame`); `Enclosed` does that for a frame that is drawn.
- These actions are in the right-click menu and the command palette. Until those exist, offer them in the panel.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionFrame.ts
- frontend/packages/element/src/frame.ts
- frontend/packages/xdraw/components/App.tsx
- frontend/packages/xdraw/renderer/staticScene.ts

WHERE IT GOES
- Frames hold elements already: `backend/internal/domain/editor/order.go` and `pointer.go`. Names are drawn in `backend/internal/adapter/primary/ui/draw.go`.

WHAT TO TEST
- wrap one, three and a group
- wrap what is in a frame already
- select all and take all out
- rename, and rename to nothing
- delete a frame with and without its elements
- undo each

TAKE CARE
- The actions need a test id for `choose`. If they have none in the old app, open the menu by a new step `right x,y` in the recorder.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 2.14 Right-click menu

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.14 of ROADMAP.md, "Right-click menu", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A right click opens a menu for the element or the canvas.

WHAT IT DOES
- For elements and for the canvas, with the items of `getItems` in this order and with these separators. Items for tasks that aren't done stay out. Whoever does those adds them.
- A right click on an element selects it first, a locked one too. On the canvas nothing changes.
- Dragging with the right button pans. It is a drag from 5 pixels on, and then the menu doesn't open.
- Items show their shortcut, and a check mark if they are on. Arrow keys, Enter and Escape work.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/App.contextMenu.tsx
- frontend/packages/xdraw/components/ContextMenu.tsx
- frontend/packages/xdraw/components/App.pan.ts
- frontend/packages/xdraw/actions/shortcuts.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/contextmenu.test.tsx
- frontend/packages/xdraw/tests/pan.test.tsx

WHERE IT GOES
- What the items are follows from the selection: a function of the editor that returns them. The menu itself in `backend/internal/adapter/primary/ui/menus.go`.
- `Down` of the editor needs to know the button.

WHAT TO TEST
- right-drag on the canvas and on an element: pans
- right click on an element, a selected one of three, a group, a locked one: what is selected afterwards
- right-drag of 4 and of 6 pixels

TAKE CARE
- The recorder needs the steps `right x,y` and `rightdrag`. Add them as described for a new step in roadmap/README.md.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```
