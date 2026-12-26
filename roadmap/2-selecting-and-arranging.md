# 2. Selecting and arranging

Prompts for the pending tasks of this phase of the [roadmap](../ROADMAP.md). Copy one into an AI that works in this repository. How they are used, and what all have in common, is in the [README](README.md).

- [2.1 Select inside of a group](#21-select-inside-of-a-group)
- [2.2 Click through elements](#22-click-through-elements)
- [2.3 Align](#23-align)
- [2.4 Distribute](#24-distribute)
- [2.5 Flip](#25-flip)
- [2.6 Lock elements](#26-lock-elements)
- [2.7 Copy and paste styles](#27-copy-and-paste-styles)
- [2.9 Grid](#29-grid)
- [2.10 Lasso selection](#210-lasso-selection)
- [2.11 Box selection by touching](#211-box-selection-by-touching)
- [2.12 Change the type of a shape](#212-change-the-type-of-a-shape)
- [2.13 Frame tools](#213-frame-tools)
- [2.14 Right-click menu](#214-right-click-menu)
- [2.15 Show the target frame](#215-show-the-target-frame)

## 2.1 Select inside of a group

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.1 of ROADMAP.md, "Select inside of a group", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person reaches the elements in a group without taking the group apart.

WHAT IT DOES
- A double click on an element in a group enters the group and selects the element. In nested groups each double click goes one deeper.
- Ctrl+click selects the element itself at once. Ctrl+drag draws a box that selects elements and not their groups, also when it starts on an element (`hints.deepBoxSelect`).
- Inside of a group a click selects its members, and a click outside or Escape leaves it. `editingGroupId` is what is entered.
- The outline of the entered group shows, dashed.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/groups.ts
- frontend/packages/xdraw/components/App.selection.ts
- frontend/packages/xdraw/components/App.selectionTool.ts
- frontend/packages/xdraw/components/App.tsx
- frontend/packages/xdraw/actions/actionDeselect.ts
- frontend/packages/xdraw/renderer/interactiveScene.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/selection.test.tsx

WHERE IT GOES
- `backend/internal/domain/editor/select.go` and `pointer.go`. Outlines in `backend/internal/adapter/primary/ui/canvas.go`.

WHAT TO TEST
- enter by double click, in one and in two levels
- Ctrl+click, Ctrl+Shift+click
- Ctrl+drag over part of a group
- leave by a click outside and by Escape
- move, delete and duplicate a member while inside

TAKE CARE
- A double click on a shape in a group must not start its label at the first level.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 2.2 Click through elements

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.2 of ROADMAP.md, "Click through elements", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
Alt+click selects what lies beneath.

WHAT IT DOES
- Each Alt+click at the same place selects the next element below, and starts over after the last.
- Alt+drag still duplicates.
- While Alt is held over more than one element the hint is `hints.cycleSelection`.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/App.selectionTool.ts
- frontend/packages/xdraw/components/App.selection.ts
- frontend/packages/xdraw/components/HintViewer.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/selection.test.tsx

WHERE IT GOES
- `backend/internal/domain/editor/hit.go` needs all elements at a point, from top to bottom. The rest goes in `select.go`.

WHAT TO TEST
- three shapes on each other, one to four Alt+clicks
- with a group among them
- move the pointer between the clicks
- Alt+drag afterwards

TAKE CARE
- Start from `canCycleSelection`.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 2.3 Align

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.3 of ROADMAP.md, "Align", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person lines up the selected elements.

WHAT IT DOES
- Left, right, top and bottom by Ctrl+Shift+arrow, and both middles, which have no key.
- It works from two selected elements on. Groups move as one, and labels with their shape. Arrows that are attached follow.
- Six buttons show in the panel for two or more. Take their order from the source.
- Look in the source for when it is not offered, such as with frames in the selection.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/align.ts
- frontend/packages/xdraw/actions/actionAlign.tsx
- frontend/packages/element/src/groups.ts
- frontend/packages/xdraw/components/Actions.tsx

WHERE IT GOES
- A new file `backend/internal/domain/editor/arrange.go`, which task 2.4 uses too. Keys in `Press`, buttons in `backend/internal/adapter/primary/ui/panel.go`.

WHAT TO TEST
- each of the six with three shapes
- with a group and a shape
- with a turned shape
- with a label
- with an attached arrow
- with a single shape: nothing happens
- undo

TAKE CARE
- The middles have no key: record them with `choose` and the test id of the button.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 2.4 Distribute

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.4 of ROADMAP.md, "Distribute", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person spaces the selected elements evenly.

WHAT IT DOES
- Alt+H does it horizontally and Alt+V vertically, from three elements on.
- The outer ones stay. When the elements overlap too much for gaps, their middles are spaced instead.
- Two buttons, next to those for aligning.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/distribute.ts
- frontend/packages/xdraw/actions/actionDistribute.tsx

WHERE IT GOES
- Next to aligning in `backend/internal/domain/editor/arrange.go`.

WHAT TO TEST
- three and four shapes of different sizes
- overlapping ones
- a group among them
- two shapes: nothing happens
- undo

OTHER TASKS
It builds on: 2.3, which it shares its code with. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 2.5 Flip

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.5 of ROADMAP.md, "Flip", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person mirrors the selection.

WHAT IT DOES
- Shift+H flips horizontally and Shift+V vertically.
- Images are mirrored through `scale`, turned elements get the opposite angle, and the points of lines, arrows and strokes are mirrored.
- Several elements are mirrored about the middle of their box. Labels stay readable.
- Attached arrows stay attached, and elbow arrows are routed again.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionFlip.ts
- frontend/packages/element/src/resizeElements.ts
- frontend/packages/element/src/ellipseArc.ts
- frontend/packages/element/src/cropElement.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/flip.test.tsx
- frontend/packages/xdraw/actions/actionFlip.test.tsx

WHERE IT GOES
- The old app flips by resizing to the negative size. See whether the resizing in `backend/internal/domain/editor/handles.go` can do that too.

WHAT TO TEST
- every type alone, both ways
- the same, turned
- two shapes and an attached arrow
- an arrow alone that is attached to shapes
- a group with labels
- a flip twice

TAKE CARE
- Shift+V and Shift+H must not choose the selection and hand tools.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 2.6 Lock elements

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.6 of ROADMAP.md, "Lock elements", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person fixes elements so that they aren't moved by accident.

WHAT IT DOES
- Ctrl+Shift+L locks the selection, or unlocks it when one of its elements is locked.
- A locked element isn't selected by click or box, not moved and not erased, and doesn't take labels. Clicks go through as the source has it.
- A click on a locked element shows a small button with a lock next to it, which unlocks it (`activeLockedId`). Elements that were locked together are treated together (`lockedMultiSelections`).
- The menu of the canvas has "Unlock all" (`labels.elementLock.unlockAll`).

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionElementLock.ts
- frontend/packages/xdraw/components/UnlockPopup.tsx
- frontend/packages/xdraw/components/App.selection.ts
- frontend/packages/xdraw/components/App.selectionTool.ts
- frontend/packages/element/src/selection.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/elementLocking.test.tsx
- frontend/packages/xdraw/actions/actionElementLock.test.tsx

WHERE IT GOES
- `Locked` is a field of `element.Element` already. Hitting is in `backend/internal/domain/editor/hit.go`, the popup goes in `backend/internal/adapter/primary/ui/canvas.go`.

WHAT TO TEST
- lock one and three
- click, box and Ctrl+A over locked ones
- erase over one
- drag from a locked one
- unlock with the button
- arrow onto a locked shape
- undo

TAKE CARE
- The text of the button depends on the selection: `shouldLock`.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 2.7 Copy and paste styles

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.7 of ROADMAP.md, "Copy and paste styles", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person gives elements the look of another.

WHAT IT DOES
- Ctrl+Alt+C copies the style of the selected element, and that of its label. The message is `toast.copyStyles`.
- Ctrl+Alt+V gives it to all selected elements: colors, fill, width, stroke, sloppiness, opacity, edges, font, size, alignment and heads, each only where the type has it.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionStyles.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/actionStyles.test.tsx

WHERE IT GOES
- `backend/internal/domain/editor/style.go`. What is copied stays in the editor and doesn't go to the clipboard of the system.

WHAT TO TEST
- shape to shape, shape to text, text to shape with a label
- arrow to arrow, with heads
- sticky note both ways
- paste without a copy: nothing happens
- undo

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 2.9 Grid

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.9 of ROADMAP.md, "Grid", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person draws on a grid.

WHAT IT DOES
- Ctrl+' shows and hides it. It is 20 wide, and every 5th line is stronger (`gridSize`, `gridStep`).
- Moving, drawing, resizing and points of lines snap to it. Ctrl turns that off while it is held.
- The arrow keys move by one step of the grid.
- It is saved with the drawing (`gridModeEnabled`, `gridSize`, `gridStep`).

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionToggleGridMode.tsx
- frontend/packages/xdraw/renderer/staticScene.ts
- frontend/packages/xdraw/components/App.tsx
- frontend/packages/xdraw/components/Stats/CanvasGrid.tsx

WHERE IT GOES
- `getGridPoint` in the old `common` package is the rule. The lines are drawn in `backend/internal/adapter/primary/ui/draw.go`, only those in view.

WHAT TO TEST
- draw, move and resize every type of element
- with Ctrl
- several at once
- points of a line
- arrow keys
- at zoom 0.5 and 2
- a file with another size of the grid

TAKE CARE
- With both on, the grid and task 2.8 exclude each other: see `isSnappingEnabled` and `isGridModeEnabled` in `X/snapping.ts`.
- An elbow arrow snaps differently.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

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

## 2.11 Box selection by touching

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.11 of ROADMAP.md, "Box selection by touching", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person chooses whether the box has to hold an element or only touch it.

WHAT IT DOES
- The setting is `boxSelectionMode`, "Wrap" (contain, the default) or "Overlap", under `labels.boxSelectionMode`.
- Touching is tested with the real outline, not the box around the element. The lasso obeys the setting too.
- It is an item in Preferences (task 4.12), and kept for the next start.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/selection.ts
- frontend/packages/xdraw/components/App.selectionTool.ts
- frontend/packages/xdraw/components/main-menu/DefaultItems.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/selection.test.tsx

WHERE IT GOES
- `backend/internal/domain/editor/select.go`. The outlines of all types are in `backend/internal/domain/element/outline.go`.

WHAT TO TEST
- a box that cuts each type of element
- one that lies in a shape without and with a background
- one over the empty corner of an ellipse
- groups, frames and labels
- with Shift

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

## 2.15 Show the target frame

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 2.15 of ROADMAP.md, "Show the target frame", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
While elements are dragged, the frame they would go into is outlined.

WHAT IT DOES
- It shows as soon as dropping would add the elements to a frame they aren't in, for moving as well as for drawing in it.
- It goes away on release, and when Ctrl or leaving the frame changes the target.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/App.tsx
- frontend/packages/element/src/frame.ts
- frontend/packages/xdraw/renderer/interactiveScene.ts

WHERE IT GOES
- The editor knows the target when it drops (`backend/internal/domain/editor/pointer.go`): make it a method that the window asks, like `Attachment`. Drawn in `backend/internal/adapter/primary/ui/canvas.go`.

WHAT TO TEST
- The result of the drop is recorded already. Test the method in a table: over a frame, beside it, out of its own frame, a group half in it.

TAKE CARE
- Search the source for `frameToHighlight` and `elementsToHighlight`.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```
