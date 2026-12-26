# 1. Arrows and lines

Prompts for the pending tasks of this phase of the [roadmap](../ROADMAP.md). Copy one into an AI that works in this repository. How they are used, and what all have in common, is in the [README](README.md).

- [1.5 Arrowheads for both ends](#15-arrowheads-for-both-ends)
- [1.6 Edit the points of a line](#16-edit-the-points-of-a-line)
- [1.7 Lines and polygons](#17-lines-and-polygons)
- [1.8 Text at the end of an arrow](#18-text-at-the-end-of-an-arrow)
- [1.9 Settings for attaching arrows](#19-settings-for-attaching-arrows)
- [1.10 Drag the label of an arrow](#110-drag-the-label-of-an-arrow)
- [1.11 Modifier keys act at once](#111-modifier-keys-act-at-once)

## 1.5 Arrowheads for both ends

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 1.5 of ROADMAP.md, "Arrowheads for both ends", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person chooses what the start and the end of an arrow look like.

WHAT IT DOES
- The panel has a section "Arrowheads" with two buttons, one per end. Each opens a picker with none, arrow, triangle, triangle_outline, circle, circle_outline, diamond, diamond_outline and bar, and behind "More options" the ones for cardinality: one, many, one_or_many, exactly_one, zero_or_one, zero_or_many. Take the order, the groups and the keys of the picker from the source.
- The choice changes all selected arrows, and is the style of the next one. When selected arrows differ, nothing is marked.
- A double click on an end of an arrow switches its head on and off, as `handleCanvasDoubleClick` does it. The hint for it is `hints.toggleArrowhead`.
- An elbow arrow is routed again after a change, as its heads need space.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionProperties.tsx
- frontend/packages/element/src/arrowheads.ts
- frontend/packages/xdraw/components/IconPicker.tsx
- frontend/packages/xdraw/components/App.tsx
- frontend/packages/xdraw/components/HintViewer.tsx

WHERE IT GOES
- The heads are drawn already: `backend/internal/domain/element/arrowhead.go`. Only choosing them is missing.
- A method on the editor next to `SetArrowType` in `backend/internal/domain/editor/arrowtype.go`, and a section in `sectionsOf` in `backend/internal/adapter/primary/ui/panel.go`.

WHAT TO TEST
- every kind at the start and at the end
- two arrows with different heads, one choice for both
- the next arrow has the chosen heads
- double click on the start, on the end, twice, on a line, and on an elbow arrow
- bound elbow arrow with every size of head
- undo

TAKE CARE
- Lines have no heads: the section only shows for arrows.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 1.6 Edit the points of a line

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 1.6 of ROADMAP.md, "Edit the points of a line", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person edits a line or arrow point by point.

WHAT IT DOES
- Ctrl+Enter on a line or arrow, Enter or a double click on a line, or Ctrl+double click on an arrow starts it. Elbow arrows have no point editing.
- Click selects a point, Shift+click several, and a box around points selects those. Dragging moves all selected ones.
- Delete and Backspace remove the selected points, Ctrl+D duplicates them, and Alt+click adds one at the end.
- Escape, Enter or a click outside ends it.
- The hints are `hints.lineEditor_info`, `lineEditor_line_info`, `lineEditor_pointSelected` and `lineEditor_nothingSelected`.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/linearElementEditor.ts
- frontend/packages/xdraw/actions/actionLinearEditor.tsx
- frontend/packages/xdraw/actions/actionDeleteSelected.tsx
- frontend/packages/xdraw/actions/actionDuplicateSelection.tsx
- frontend/packages/xdraw/actions/actionFinalize.tsx
- frontend/packages/xdraw/components/App.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/multiPointCreate.test.tsx

WHERE IT GOES
- A new file `backend/internal/domain/editor/points.go`. Dragging a point and bending exist: `Points`, `Bending`, `KnobAt` and `MovesAt` in `backend/internal/domain/editor/handles.go`.
- Handles in `backend/internal/adapter/primary/ui/canvas.go`.

WHAT TO TEST
- start and end it in every way
- drag one point, three points, and the first
- remove one, all but one, and all
- duplicate one and several
- Alt+click for a new point
- the same on a bound arrow, a turned line and a closed line
- undo within it

TAKE CARE
- Points are relative to the first one: when that moves, x and y of the element change and all others too.
- Fewer than two points remove the element.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 1.7 Lines and polygons

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 1.7 of ROADMAP.md, "Lines and polygons", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person closes a line into a polygon and opens it again.

WHAT IT DOES
- A button in the panel shows for selected lines: `labels.polygon.convertToPolygon` or `labels.polygon.breakPolygon`.
- Closing sets `polygon` and makes the last point equal to the first, or adds one. Breaking takes the flag away and moves the last point so that one sees it.
- Moving the first or last point of a polygon moves both.
- Choosing a background for a line whose ends meet makes it a polygon (`actionChangeBackgroundColor`).

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionLinearEditor.tsx
- frontend/packages/xdraw/actions/actionProperties.tsx
- frontend/packages/element/src/shape.ts
- frontend/packages/element/src/linearElementEditor.ts
- frontend/packages/element/src/typeChecks.ts

WHERE IT GOES
- The rule in `backend/internal/domain/editor/`, next to the other changes of lines in `handles.go`. The button in the actions section of `backend/internal/adapter/primary/ui/panel.go`.

WHAT TO TEST
- close a line of 3 and of 5 points
- break it again
- drag its first point
- background on an open line and on a closed one
- two lines, one of them closed

TAKE CARE
- With too few points it can't be a polygon: see `canBecomePolygon`.

OTHER TASKS
It builds on: 1.6 helps, but is not needed. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 1.8 Text at the end of an arrow

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 1.8 of ROADMAP.md, "Text at the end of an arrow", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person writes a text right at the tip of an arrow, and the arrow stays where it is.

WHAT IT DOES
- With the text tool or a double click near a free end of an arrow a text starts there, attached to that end. Which side of the text the arrow meets, and how it is aligned, follow from the direction of the last segment.
- While the pointer is close enough, the end is marked.
- The text grows away from the arrow while one types. The arrow never moves for it. An empty text goes away with its binding.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/arrowEndpointText.ts
- frontend/packages/xdraw/components/App.arrowText.ts
- frontend/packages/xdraw/components/App.textTool.ts
- frontend/packages/element/src/binding.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/arrowEndpointTextBinding.test.tsx

WHERE IT GOES
- The placement as pure functions in `backend/internal/domain/element/`, the interaction in `backend/internal/domain/editor/text.go`. Binding is in `backend/internal/domain/editor/attach.go`.

WHAT TO TEST
- a text at the start and at the end of an arrow in each of 8 directions
- curved and elbow arrows
- two lines of text
- an empty text
- an end that is attached already
- moving the text afterwards

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 1.9 Settings for attaching arrows

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 1.9 of ROADMAP.md, "Settings for attaching arrows", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person turns off that arrows attach, and that they snap to the middle of sides.

WHAT IT DOES
- `arrowBinding`: when off, arrows attach only while Ctrl is held, so Ctrl does the opposite of its usual effect.
- `midpointSnapping`: when off, ends no longer jump to the middle of a side, and the dots there don't show.
- Both are items with a check mark, in Preferences (task 4.12) and in the menu of the canvas (task 2.14). Until those exist put them in the main menu.
- Both are kept for the next start.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionToggleArrowBinding.tsx
- frontend/packages/xdraw/actions/actionToggleMidpointSnapping.tsx
- frontend/packages/element/src/binding.ts
- frontend/packages/xdraw/appState.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/arrowBinding.test.tsx

WHERE IT GOES
- Two fields of the editor, read in `backend/internal/domain/editor/attach.go` (see `CloseMiddles`). They are saved with the drawing's state in `backend/internal/domain/editor/document.go`.

WHAT TO TEST
- draw an arrow onto a shape with binding off, with and without Ctrl
- drag an end onto a shape with it off
- drop an end near the middle of a side with snapping off
- an existing binding while a shape moves, with binding off

TAKE CARE
- The recorder can't open menus. Check whether a step `choose <data-testid>` reaches the item, or start the case from a menu item that has one.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 1.10 Drag the label of an arrow

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 1.10 of ROADMAP.md, "Drag the label of an arrow", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person moves the label of an arrow along the arrow.

WHAT IT DOES
- Dragging the label of a selected arrow slides it along the line. It stays on the line, at the place next to the pointer.
- The place is kept in the file, as the old app does it, and stays when the arrow changes.
- The cursor shows that it can be moved.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/App.tsx
- frontend/packages/xdraw/components/App.cursor.ts
- frontend/packages/element/src/linearElementEditor.ts
- frontend/packages/element/src/textElement.ts

WHERE IT GOES
- `backend/internal/domain/editor/text.go` places labels of arrows. `MovesAt` decides about the cursor.

WHAT TO TEST
- drag the label to the start, the end and beyond
- a sharp, a curved and an elbow arrow
- move a shape the arrow is attached to afterwards
- edit the text afterwards

TAKE CARE
- Search for `isBoundTextGrabbable` in `X/components` first, and follow it to what is saved.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 1.11 Modifier keys act at once

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 1.11 of ROADMAP.md, "Modifier keys act at once", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
Shift, Alt and Ctrl act on a dragged point when they are pressed or released, not at the next move of the pointer.

WHAT IT DOES
- While the end or a point of a line is dragged, pressing or releasing Shift (steps of the angle), Ctrl (don't attach) and Alt (attach at a fixed point) shows the result right away.
- The same while a new arrow is drawn, and for the segments of elbow arrows.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/App.tsx
- frontend/packages/xdraw/components/App.modifiers.ts
- frontend/packages/element/src/linearElementEditor.ts

WHERE IT GOES
- `Press` and `Release` of the editor repeat the last move with the new modifiers. `backend/internal/adapter/primary/ui/app.go` has to tell the editor about modifier keys too.

WHAT TO TEST
- press the key with the pointer still, then release the mouse
- release the key first, then the mouse

TAKE CARE
- The recorder has no step for a key that is held on its own. Add `press <key>` and `lift <key>` to it, to `Parse` in `editortest.go`, and to both players. Put the change to the recorder into `roadmap/recorder.patch`.
- In the source it is `maybeHandleArrowPointlikeDrag`.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```
