# 3. Shapes, text and style

Prompts for the pending tasks of this phase of the [roadmap](../ROADMAP.md). Copy one into an AI that works in this repository. How they are used, and what all have in common, is in the [README](README.md).

- [3.1 Font picker](#31-font-picker)
- [3.2 Font size by key](#32-font-size-by-key)
- [3.3 Vertical alignment of labels](#33-vertical-alignment-of-labels)
- [3.4 Text and its shape](#34-text-and-its-shape)
- [3.5 Wrapping and automatic width of text](#35-wrapping-and-automatic-width-of-text)
- [3.6 Numbered texts count on](#36-numbered-texts-count-on)
- [3.7 Web fonts](#37-web-fonts)
- [3.8 Color picker](#38-color-picker)
- [3.9 Eye dropper](#39-eye-dropper)
- [3.10 Pressure of strokes](#310-pressure-of-strokes)
- [3.11 Zigzag fill](#311-zigzag-fill)
- [3.12 Pie slices](#312-pie-slices)
- [3.13 Bucket fill](#313-bucket-fill)
- [3.14 Draw to shape](#314-draw-to-shape)
- [3.15 Crop images](#315-crop-images)
- [3.16 Links](#316-links)
- [3.17 Flowcharts from the keyboard](#317-flowcharts-from-the-keyboard)
- [3.18 Laser pointer](#318-laser-pointer)
- [3.19 Trail of the eraser](#319-trail-of-the-eraser)
- [3.20 Text tool](#320-text-tool)

## 3.1 Font picker

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.1 of ROADMAP.md, "Font picker", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person chooses among all fonts, not only three.

WHAT IT DOES
- The panel shows the picks (3) and a button that opens the list. Shift+F opens it too, with a selection or a tool that has a style.
- The list has a search field and the groups "In this scene", "Favorites" and "Available fonts". Old fonts have the badge "old".
- Pointing at a font shows it on the selected text right away, and leaving puts the old one back. Arrow keys, Enter and Escape work.
- A font can be dragged onto the picks to pin it, and the picks can be rearranged and reset. They are kept for the next start.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/FontPicker/FontPicker.tsx
- frontend/packages/xdraw/components/FontPicker/FontPickerList.tsx
- frontend/packages/xdraw/components/FontPicker/fontTopPicksDnD.ts
- frontend/packages/xdraw/components/FontPicker/keyboardNavHandlers.ts
- frontend/packages/xdraw/components/TopPicksDnD/topPicksDnD.tsx
- frontend/packages/xdraw/actions/actionProperties.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/fontTopPicks.test.ts
- frontend/packages/xdraw/tests/fonts.test.ts

WHERE IT GOES
- The font section of `backend/internal/adapter/primary/ui/panel.go`. Families are in `backend/internal/domain/font`, their files in `backend/internal/adapter/secondary/fonts/files`. The preview is a style that isn't captured in the history.

WHAT TO TEST
- each font on a text, a label, a sticky note and two texts
- the size of the text afterwards
- undo takes one step, however many fonts were pointed at

TAKE CARE
- Which fonts are offered, and the order, is in the source. Text is measured again after a change, which can take new lines.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.2 Font size by key

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.2 of ROADMAP.md, "Font size by key", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person makes text larger and smaller by key.

WHAT IT DOES
- Ctrl+Shift+> and Ctrl+Shift+< change the size by a tenth, rounded. The comma and the period do the same, as a Mac sends them.
- It works for selected texts, labels of selected shapes, and while writing.
- A label that no longer fits makes its shape taller.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionProperties.tsx
- frontend/packages/element/src/textElement.ts

WHERE IT GOES
- `backend/internal/domain/editor/style.go`, and the names of the two keys in `backend/internal/adapter/primary/ui/keys.go`.

WHAT TO TEST
- both keys on a text, a label, a sticky note, two texts of different sizes
- five times in a row
- while writing
- back to the first size
- undo

TAKE CARE
- Look up the step and the rounding in `FONT_SIZE_RELATIVE_INCREASE_STEP`.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.3 Vertical alignment of labels

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.3 of ROADMAP.md, "Vertical alignment of labels", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person puts a label at the top, middle or bottom of its shape.

WHAT IT DOES
- Three buttons in the panel, for shapes with a label and for labels: `alignTop`, `centerVertically`, `alignBottom`.
- The label moves at once, and stays there when the shape changes its size.
- Labels of arrows have no such choice.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionProperties.tsx
- frontend/packages/element/src/textElement.ts

WHERE IT GOES
- `Style` in `backend/internal/domain/editor/style.go`, placing in `text.go`, a section in `backend/internal/adapter/primary/ui/panel.go`.

WHAT TO TEST
- each of the three in a rectangle, diamond, ellipse and sticky note
- resize afterwards
- two shapes at once
- a new label afterwards
- undo

TAKE CARE
- The buttons have test ids, for `choose`.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.4 Text and its shape

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.4 of ROADMAP.md, "Text and its shape", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person puts a text into a shape, takes it out, or puts a shape around it.

WHAT IT DOES
- Bind: with one text and one shape without a label selected, the text becomes its label.
- Unbind: the label becomes a text of its own, with its original lines and size.
- Wrap in a container: each selected text gets a rectangle around it, in the style of new elements, and arrows that were attached to the text are attached to the rectangle.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionBoundText.tsx
- frontend/packages/element/src/textElement.ts
- frontend/packages/element/src/boundText.ts

WHERE IT GOES
- `backend/internal/domain/editor/text.go`. Offered in the right-click menu (task 2.14) and the palette (task 4.8). Until those exist, in the actions section of the panel.

WHAT TO TEST
- bind into each shape, a shape that is smaller than the text, and an arrow
- unbind from each
- wrap one, two, and one with an attached arrow
- bind and unbind a text in a group and in a frame
- undo each

TAKE CARE
- The order of the elements changes: a label is right after its shape.

OTHER TASKS
It builds on: 2.14 for the place of the actions. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.5 Wrapping and automatic width of text

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.5 of ROADMAP.md, "Wrapping and automatic width of text", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person switches between text that wraps and text that is as wide as its lines.

WHAT IT DOES
- Alt+W turns the automatic width of a text back on. A text that was made narrower has it off.
- W wraps the selection, or unwraps it. Read `App.wrap.ts` for what that means for texts, shapes and several elements.
- A text with a fixed width shows a small handle, and a click on it does the same as Alt+W.
- The hint is `hints.toggleTextAutoResize`.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionTextAutoResize.ts
- frontend/packages/xdraw/actions/actionToggleWrap.ts
- frontend/packages/xdraw/components/App.wrap.ts
- frontend/packages/xdraw/textAutoResizeHandle.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/wrap.test.tsx

WHERE IT GOES
- `backend/internal/domain/editor/text.go`; the handle in `backend/internal/domain/editor/handles.go` and `backend/internal/adapter/primary/ui/canvas.go`.

WHAT TO TEST
- Alt+W on a text that was made narrower, on one that wasn't, and while writing
- W on one text, two texts, a shape, a shape and a text, a group
- W twice
- a click on the handle
- undo

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.6 Numbered texts count on

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.6 of ROADMAP.md, "Numbered texts count on", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
Duplicating a text that starts with a number gives the next one.

WHAT IT DOES
- `1.` gives `2.`, and so do `1)`, `(1)`, `[1]`, `a.`, `(a)`, `A.` and `iv.`. A text that is only a number counts too.
- It counts to 42. Letters go up to h, and i starts the roman numerals, up to xcix.
- The number that comes next takes the others on the canvas into account, as the source has it.
- It works for Ctrl+D, Alt+drag and paste if the source says so, and for labels.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/listMarker.ts
- frontend/packages/element/src/duplicate.ts
- frontend/packages/xdraw/components/App.duplicate.ts

WHERE IT GOES
- The rule as a pure function in a new file `backend/internal/domain/element/marker.go`, with a table of tests. It is called where the editor duplicates (`backend/internal/domain/editor/clipboard.go` and `pointer.go`).

WHAT TO TEST
- each kind of marker
- 1. with 2. on the canvas already
- h., i., 42., xcix.
- `1.5` and `e.g.`: no change
- three numbered texts at once
- a label in a duplicated shape

TAKE CARE
- The text is measured again.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.7 Web fonts

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.7 of ROADMAP.md, "Web fonts", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A drawing can name fonts of Google Fonts, and a person can choose them.

WHAT IT DOES
- The font picker offers "Browse more fonts" and searches them. A chosen one is downloaded, used and named in the file.
- Opening a drawing that names such a font loads it. Until then, or without a connection, the usual replacement shows, and the text is measured again once it is there.
- What was downloaded is kept on the disk.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/fonts/google/index.ts
- frontend/packages/xdraw/fonts/FontRegistry.ts
- frontend/packages/xdraw/fonts/Fonts.ts
- frontend/packages/xdraw/components/FontPicker/useMoreFonts.ts
- frontend/packages/xdraw/components/App.fonts.ts
- frontend/xdraw-app/adapters/primary/ui/googleFonts.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/googleFonts.test.ts

WHERE IT GOES
- A new outgoing port in `backend/internal/port/` for a catalogue of fonts and their files. Its adapter in `backend/internal/adapter/secondary/` uses HTTP and keeps files through the disk adapter. `backend/internal/adapter/secondary/fonts` reads WOFF2 already.

WHAT TO TEST
- No steps to record: test the adapter with a local HTTP server, and the reading of names in files with a table.

TAKE CARE
- Downloading must not block the window. Tests must not use the network.

OTHER TASKS
It builds on: 3.1. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.8 Color picker

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.8 of ROADMAP.md, "Color picker", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person picks colors as in the old app.

WHAT IT DOES
- The panel shows picks for stroke, background and canvas, and the current color. `S` opens the picker for the stroke, `G` for the background.
- It has the most used custom colors, the palette, five shades of the chosen color, and a field for the hex code or a name. Invalid ones are refused with the messages in `colorPicker`.
- Each color of the palette has a letter, and 1 to 5 are the custom colors, as the labels on them say. Alt and I start the eye dropper (task 3.9). Arrow keys, Tab, Enter and Escape work.
- Colors can be dragged onto the picks, which can be rearranged and reset, and are kept.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/ColorPicker/ColorPicker.tsx
- frontend/packages/xdraw/components/ColorPicker/Picker.tsx
- frontend/packages/xdraw/components/ColorPicker/keyboardNavHandlers.ts
- frontend/packages/xdraw/components/ColorPicker/colorPickerUtils.ts
- frontend/packages/xdraw/components/ColorPicker/ColorInput.tsx
- frontend/packages/xdraw/components/ColorPicker/colorTopPicksDnD.ts
- frontend/packages/xdraw/actions/colorTargets.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/colorPickerHotkeys.test.ts
- frontend/packages/xdraw/tests/colorInput.test.tsx
- frontend/packages/xdraw/tests/colorTopPicks.test.ts
- frontend/packages/xdraw/tests/colorTargets.test.ts

WHERE IT GOES
- There is a picker already in `backend/internal/adapter/primary/ui/panel.go`: make it this one. Palettes and names are in `backend/internal/domain/color`. The moves between colors are rules: put them there, with a table of tests.

WHAT TO TEST
- S and a letter, G and a letter, arrow keys to another shade, each on a shape
- S without a selection: nothing happens
- a new shape afterwards
- a transparent background
- two shapes of different colors
- undo

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.9 Eye dropper

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.9 of ROADMAP.md, "Eye dropper", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person takes a color from the canvas.

WHAT IT DOES
- `I` and Shift+G pick for the background, Shift+S for the stroke. In the open color picker I, Alt and a button start it. What Alt does while it is open is in `swapPreviewOnAlt` and `keepOpenOnAlt`.
- A small swatch follows the pointer and shows the color under it. A click takes it, Escape stops. The selection gets it, or else it is the style of new elements.
- Holding the mouse button and moving previews the color on the selection.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/EyeDropper.tsx
- frontend/packages/xdraw/components/App.tsx
- frontend/packages/xdraw/actions/colorTargets.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/eyeDropper.test.tsx

WHERE IT GOES
- The color of a pixel comes from what was drawn: look for a way to read it from the canvas of mygo, and otherwise draw the few pixels around the pointer again, off the screen.

WHAT TO TEST
- pick the background and the stroke of another shape, with and without a selection
- Escape
- undo

TAKE CARE
- The color comes from the picture, so what lies on top and its opacity count. In dark mode the source converts it back.

OTHER TASKS
It builds on: 3.8. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.10 Pressure of strokes

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.10 of ROADMAP.md, "Pressure of strokes", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person chooses whether free-draw strokes are even or vary in width.

WHAT IT DOES
- The panel has the section "Pressure" with "Constant" and "Variable" for the free-draw tool and strokes. Constant is the default.
- It is kept as `strokeOptions.variability` of the element, and `simulatePressure` follows from the pointer.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionProperties.tsx
- frontend/packages/element/src/shape.ts
- frontend/packages/element/src/newElement.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/freedrawMode.test.tsx

WHERE IT GOES
- Reading and drawing exist: `VariabilityConstant` in `backend/internal/domain/element/element.go` and `freedraw.go`. Only choosing is missing: `backend/internal/domain/editor/style.go`, `backend/internal/adapter/primary/ui/panel.go`.

WHAT TO TEST
- a stroke with each
- change a stroke afterwards, both ways
- two strokes
- the next stroke
- undo

TAKE CARE
- Find the name of the field in the source by `currentItemStrokeVariability`.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.11 Zigzag fill

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.11 of ROADMAP.md, "Zigzag fill", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person can fill shapes with a zigzag.

WHAT IT DOES
- Alt+click on the hachure button (`fill-hachure`) gives `zigzag` if all selected shapes have the hachure fill, as `actionChangeFillStyle` has it. While all have zigzag, the button has its icon and name.
- Files with this fill look the same as in the old app, on the canvas and in SVG.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionProperties.tsx
- frontend/packages/element/src/shape.ts

WHERE IT GOES
- The generator is `backend/internal/domain/rough`: check that it knows the filler. The button in `backend/internal/adapter/primary/ui/panel.go`, an icon in `backend/internal/adapter/primary/ui/icons/`.

WHAT TO TEST
- each shape with the fill
- change it to and from the other fills
- the next shape

TAKE CARE
- Compare the paths with `testdata/parity.json` first: it may cover the filler already.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.12 Pie slices

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.12 of ROADMAP.md, "Pie slices", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person turns an ellipse into a slice and drags its sides.

WHAT IT DOES
- "Convert to pie slice" (`labels.convertToPieSlice`) for a single whole ellipse that isn't locked. The angles are in `arc` of the element.
- Two handles move its sides. Read in the source how they snap, and what the modifier keys do.
- A sweep of a full turn is a whole ellipse again.
- Arrows attach to the outline of the slice, and it is hit only where it is.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionPieSlice.ts
- frontend/packages/xdraw/components/App.ellipseArc.ts
- frontend/packages/xdraw/ellipseArcSide.ts
- frontend/packages/xdraw/ellipseArcUnit.ts
- frontend/packages/element/src/ellipseArc.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/ellipseArc.test.tsx

WHERE IT GOES
- `Arc` exists in `backend/internal/domain/element/element.go`, and is drawn. Handles in `backend/internal/domain/editor/handles.go`.

WHAT TO TEST
- convert, then drag each side
- past the other side, and to a full turn
- with the modifiers
- a turned and a flipped one
- an arrow onto it, and moving it
- a label in it
- undo

OTHER TASKS
It builds on: 2.14 for the place of the action. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.13 Bucket fill

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.13 of ROADMAP.md, "Bucket fill", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person fills an area that strokes and shapes enclose.

WHAT IT DOES
- `B` is the tool. A click looks for the closed area around the pointer and fills it: a shape gets a background, and an area between elements gets a new one behind them.
- `B` again goes to the next color of its picks. Alt is an eye dropper for as long as it is held.
- Without an area the message is `bucketfill.noRegion`, and `bucketfill.tooComplex` if it has too many parts.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/bucketFill.ts
- frontend/packages/xdraw/components/App.bucketFill.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/bucketFill.test.tsx

WHERE IT GOES
- A new package `backend/internal/domain/bucket` that takes segments and a point and returns a polygon. The tool and its icon are named in the toolbar already.

WHAT TO TEST
- in a rectangle, an ellipse, a drawn loop, and between four lines
- a loop with a small gap
- two shapes that overlap: each of the three areas
- an open area
- twice at the same place
- in a frame and in a group
- undo

TAKE CARE
- 1,915 lines, most of them for finding the outline. Port it function by function, each with a table of tests.

OTHER TASKS
It builds on: 3.8 for its colors, 3.9 for Alt, 4.18 for the messages. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.14 Draw to shape

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.14 of ROADMAP.md, "Draw to shape", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A sketch becomes a clean shape.

WHAT IT DOES
- Shift+X is the tool `autoshape`. A sketched rectangle, diamond, ellipse, line or arrow becomes that element on release. What isn't recognized goes away or stays as the source has it.
- While one draws, the path shows, and near the end the shape it would become.
- Arrows attach to the shapes they start and end on. The hint is `hints.autoshape`.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/convertToShape.ts
- frontend/packages/xdraw/components/App.drawshape.ts
- frontend/packages/xdraw/drawShapeTrail.ts
- frontend/packages/xdraw/animatedTrail.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/drawShape.test.tsx

WHERE IT GOES
- Recognizing in a new package `backend/internal/domain/sketch`: points in, type and box out. The statistics come from `packages/math` of the old app.

WHAT TO TEST
- a sketch of each type, neat and rough, small and large, each with at least 12 points
- turned ones
- a scribble
- an arrow between two shapes
- at zoom 2

TAKE CARE
- Record real sketches, not perfect shapes: take the points from `X/tests/drawShape.test.tsx`.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.15 Crop images

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.15 of ROADMAP.md, "Crop images", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person cuts an image to a part of it.

WHAT IT DOES
- A double click, Enter or the button starts it. The whole image shows faintly, and the handles at corners and sides move the edges. Dragging inside moves the image under the cut.
- Shift keeps the proportions. The smallest size is 10.
- Escape, Enter or a click outside ends it. The hints are `hints.enterCropEditor` and `hints.leaveCropEditor`.
- The cut is saved as `crop`. The image itself stays whole.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/cropElement.ts
- frontend/packages/xdraw/actions/actionCropEditor.tsx
- frontend/packages/element/src/transformHandles.ts
- frontend/packages/xdraw/components/App.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/image.test.tsx

WHERE IT GOES
- `Crop` and `UncroppedSize` exist in `backend/internal/domain/element/element.go`, and the export draws it. The editing goes in a new file `backend/internal/domain/editor/crop.go`.

WHAT TO TEST
- each handle, inwards and beyond the image
- moving the image inside
- with Shift
- a turned and a flipped image
- resize after the cut
- undo

TAKE CARE
- The recorder has no step for inserting an image. Start the case from pasted elements with an image, or add a step `image <file>` to it.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.16 Links

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.16 of ROADMAP.md, "Links", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person puts a link on an element, to a web page or to another element.

WHAT IT DOES
- Ctrl+K opens a small field above the element, with buttons to edit, remove and go to a target on the canvas.
- An element with a link has an icon at its corner. A click on it opens the page in the browser of the system, or goes to the element.
- Pointing at it shows the address after 300 ms.
- "Link to object" opens a dialog in which one clicks on the target. "Copy link to object" copies the link to the selected element or group.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/hyperlink/Hyperlink.tsx
- frontend/packages/xdraw/components/hyperlink/helpers.ts
- frontend/packages/xdraw/components/ElementLinkDialog.tsx
- frontend/packages/xdraw/actions/actionLink.tsx
- frontend/packages/xdraw/actions/actionElementLink.ts
- frontend/packages/element/src/elementLink.ts

WHERE IT GOES
- Addresses are made safe by `Normalize` in `backend/internal/domain/link`: every address goes through it. Opening a page is a new outgoing port with an adapter for the system.
- The place of the icon is a rule: `backend/internal/domain/element/`.

WHAT TO TEST
- set, change and remove a link, with undo
- a turned element
- a link to an element and to a group: where the canvas scrolls to
- `javascript:` as the address

TAKE CARE
- Never open an address that `Normalize` changed to blank.
- What an element link looks like without a web page is a decision: keep the old form, `?element=<id>`, so that files work in both.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.17 Flowcharts from the keyboard

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.17 of ROADMAP.md, "Flowcharts from the keyboard", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person builds a flowchart without the mouse.

WHAT IT DOES
- Ctrl+arrow on a selected shape shows a new shape of the same kind in that direction, with an elbow arrow. Each further press of the same arrow adds one more. Releasing Ctrl creates them.
- The new ones are 100 away. Where something is in the way the next free place is taken.
- Alt+arrow goes to the connected shape in that direction, and through several if there are more.
- The hint is `hints.createFlowchart`, which shows already.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/flowchart.ts
- frontend/packages/xdraw/components/App.flowchart.ts

WHERE IT GOES
- A new file `backend/internal/domain/editor/flowchart.go`. The elbow arrows and their binding exist. What isn't created yet is drawn faintly by `backend/internal/adapter/primary/ui/canvas.go`.

WHAT TO TEST
- one in each direction
- two and three to the right
- again from the same shape, and from the new one
- Alt+arrow in each direction, with one and with three neighbours
- from a diamond, a turned shape and one with a label
- Escape while Ctrl is held
- undo

TAKE CARE
- It is created when Ctrl is released. The recorder needs the steps described in task 1.11 for that.
- The tie rules (`NAVIGATION_TIE_TOLERANCE`, `NAVIGATION_SIDEWAYS_WEIGHT`) matter.

OTHER TASKS
It builds on: 1.11 for its new steps. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.18 Laser pointer

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.18 of ROADMAP.md, "Laser pointer", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person points at things while presenting.

WHAT IT DOES
- `K` is the tool. Dragging leaves a red trail that fades from its end. Nothing is added to the drawing, nor to the history.
- Several trails can fade at the same time. In view mode it works too.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/laserTrails.ts
- frontend/packages/xdraw/animatedTrail.ts
- frontend/packages/xdraw/components/LaserPointerButton.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/laser.test.tsx

WHERE IT GOES
- The outline is `backend/internal/domain/laser` already. The times and the fading are rules and go there. `backend/internal/adapter/primary/ui/canvas.go` asks for new frames only while a trail is visible.

WHAT TO TEST
- a drag with the tool on an empty canvas and over shapes: nothing changes
- the tool afterwards

TAKE CARE
- Look up the decay in time and in length in `laserTrails.ts`, and test it with a clock that the test moves.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.19 Trail of the eraser

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.19 of ROADMAP.md, "Trail of the eraser", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
The eraser leaves a short trail.

WHAT IT DOES
- While erasing, a grey trail follows the pointer and fades quickly.
- What will be deleted is faint, and Alt brings it back (`hints.eraserRevert`): check that this is as in the source.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/eraser/index.ts
- frontend/packages/xdraw/animatedTrail.ts

WHERE IT GOES
- The same helper as for the laser (task 3.18), with other numbers.

WHAT TO TEST
- erase quickly over thin lines, with few moves of the pointer
- over a shape without a background: only its edge counts
- over a group, a frame and a locked element
- with Alt

TAKE CARE
- Between two moves of the pointer the segment counts, not only its ends: the cases show if the port does that.

OTHER TASKS
It builds on: 3.18 for the fading trail. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 3.20 Text tool

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 3.20 of ROADMAP.md, "Text tool", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
The text tool can draw a box, and shows what a click would do.

WHAT IT DOES
- Dragging gives a text of that width that wraps. Below `TEXT_AUTOWRAP_THRESHOLD` it is a click.
- What a click would do is decided in this order: the free end of an arrow, a text under the pointer to edit, an empty shape near its middle to label, or else a new text. The target is outlined.
- The cursor changes with it.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/App.textTool.ts
- frontend/packages/xdraw/components/App.text.ts
- frontend/packages/xdraw/components/App.cursor.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/dragCreate.test.tsx

WHERE IT GOES
- `backend/internal/domain/editor/text.go`; the target as a method that the window asks, as `Attachment` is one.

WHAT TO TEST
- drag to the right, to the left, upwards and a short one
- a click on a text, near the middle of a shape, near its edge, on one with a label, on an arrow
- in a frame and in a group
- a drag that starts on a shape

OTHER TASKS
It builds on: 1.8 for the ends of arrows. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```
