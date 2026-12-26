# 5. Files and clipboard

Prompts for the pending tasks of this phase of the [roadmap](../ROADMAP.md). Copy one into an AI that works in this repository. How they are used, and what all have in common, is in the [README](README.md).

- [5.1 Export PNG](#51-export-png)
- [5.2 Export dialog](#52-export-dialog)
- [5.3 Open a picture with its drawing](#53-open-a-picture-with-its-drawing)
- [5.4 Copy as a picture](#54-copy-as-a-picture)
- [5.5 Save to the same file](#55-save-to-the-same-file)
- [5.6 Paste everything](#56-paste-everything)
- [5.7 Drop files on the window](#57-drop-files-on-the-window)
- [5.8 Name of the drawing](#58-name-of-the-drawing)
- [5.9 Only used characters of fonts](#59-only-used-characters-of-fonts)
- [5.10 All kinds of images](#510-all-kinds-of-images)
- [5.11 Keep the style](#511-keep-the-style)

## 5.1 Export PNG

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 5.1 of ROADMAP.md, "Export PNG", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person saves the drawing as a PNG.

WHAT IT DOES
- The size is that of the drawing with a padding of 10, times 1, 2 or 3.
- A picture of more than 1,000,000,000 pixels is asked about first, and offered at 1x (`imageExportDialog.largePng`).
- The drawing is in the file if chosen (task 5.2), in the same `tEXt` chunk as before, so that the old app opens it too.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/scene/export.ts
- frontend/packages/xdraw/scene/tiledPng.ts
- frontend/packages/xdraw/data/image.ts
- frontend/packages/xdraw/data/encode.ts
- frontend/packages/xdraw/components/PngExportButton.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/export.test.tsx

WHERE IT GOES
- `backend/internal/service/export.go` has the use case for SVG: PNG is beside it, with an outgoing port for drawing pixels. That is there already, in `adapter/secondary/raster`, with `xdraw export -o x.png`. What is missing is the button in the app, the drawing in the file, and large pictures in stripes.
- The chunk is a rule about bytes: `backend/internal/domain/drawing`.

WHAT TO TEST
- No steps to record. Compare the pixels with a PNG of the old app for each type of element, with a small tolerance. Test the chunk by reading files of the old app.

TAKE CARE
- Large pictures need much memory: draw them in stripes, and write each one before the next.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 5.2 Export dialog

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 5.2 of ROADMAP.md, "Export dialog", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person sees and sets what is exported.

WHAT IT DOES
- Ctrl+Shift+E opens it: a preview, the name, "Only selected", "Background", "Dark mode", "Include drawing data", scale 1, 2 and 3, padding, and buttons for PNG, SVG and copying.
- The preview follows each change. Settings are kept.
- What isn't possible is off, such as "Only selected" without a selection. An empty canvas says `alerts.cannotExportEmptyCanvas`.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/ImageExportDialog.tsx
- frontend/packages/xdraw/actions/actionExport.tsx
- frontend/packages/xdraw/data/index.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/export.test.tsx

WHERE IT GOES
- A dialog as of task 4.9 in a new file `backend/internal/adapter/primary/ui/export.go`. The options are those of `backend/internal/domain/export`.

WHAT TO TEST
- No steps to record. Test in a table which options each setting gives, and take a picture for `TestLook`.

TAKE CARE
- The preview must not block the window with a large drawing.

OTHER TASKS
It builds on: 4.9 for the dialog, 5.1 for PNG. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 5.3 Open a picture with its drawing

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 5.3 of ROADMAP.md, "Open a picture with its drawing", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person opens a PNG or SVG that was exported with the drawing in it.

WHAT IT DOES
- "Open" takes `.png` and `.svg`. If a drawing is in it, that is opened. If not, the message is `alerts.cannotRestoreFromImage`.
- Files of Excalidraw work too, by their own names for the data.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/data/blob.ts
- frontend/packages/xdraw/data/image.ts
- frontend/packages/xdraw/data/encode.ts
- frontend/packages/common/src/constants.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/export.test.tsx

WHERE IT GOES
- Reading in `backend/internal/domain/drawing`, called where `backend/internal/adapter/primary/ui/menus.go` opens a file. The chooser is in `backend/internal/adapter/secondary/dialogs`.

WHAT TO TEST
- No steps to record. Make files with the old app, put them into `testdata`, and read them in a table: PNG, SVG, one of Excalidraw, one without a drawing, one cut in half.

TAKE CARE
- The data is compressed and has its own encoding (`bstring`). A file comes from outside: limit the size of what is unpacked.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 5.4 Copy as a picture

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 5.4 of ROADMAP.md, "Copy as a picture", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person copies the drawing or the selection as PNG or SVG.

WHAT IT DOES
- Shift+Alt+C copies a PNG. The right-click menu has both.
- The selection is copied, or else everything, with the settings of the export dialog. The messages are `toast.copyToClipboardAsPng` and `toast.copyToClipboardAsSvg`.
- More than 40,000,000 pixels are offered smaller (`imageExportDialog.largeClipboard`).

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionClipboard.tsx
- frontend/packages/xdraw/clipboard.ts
- frontend/packages/xdraw/data/index.ts
- frontend/packages/xdraw/scene/export.ts

WHERE IT GOES
- See what the clipboard of mygo takes. If it takes only text, a PNG needs an outgoing port with an adapter for each system.

WHAT TO TEST
- Shift+Alt+C: drawing and selection stay. Test what is copied with a clipboard of the test.

OTHER TASKS
It builds on: 5.1 for PNG, 4.18 for the messages. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 5.5 Save to the same file

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 5.5 of ROADMAP.md, "Save to the same file", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person saves again without choosing the file again.

WHAT IT DOES
- Ctrl+S writes to the open file, or asks for one the first time. Ctrl+Shift+S always asks.
- The message is `toast.fileSavedToFilename`. The main menu has "Save to current file" when there is one.
- Opening a file makes it the current one, if it is a `.xdraw`. Resetting the canvas forgets it.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionExport.tsx
- frontend/packages/xdraw/data/filesystem.ts
- frontend/packages/xdraw/data/json.ts
- frontend/packages/xdraw/data/resave.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/filesystem.test.ts

WHERE IT GOES
- The chooser (`Chooser` in `backend/internal/port/desktop.go`) has to return where a file is, and a way to write there again. `backend/internal/adapter/secondary/dialogs` implements it.

WHAT TO TEST
- No steps to record. Test with a chooser of the test: first and second save, save as, open and save, a cancelled dialog, a file that can't be written.

TAKE CARE
- Write to a file beside it and rename that, so that a failure doesn't destroy the old one.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 5.6 Paste everything

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 5.6 of ROADMAP.md, "Paste everything", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person pastes images and text as in the old app.

WHAT IT DOES
- Images become elements at the pointer. Text with images becomes both, next to each other.
- Several lines become one text. The message offers to split it into one text per line (`toast.splitIntoTextElements`), and that choice is kept (`splitOnPaste`).
- Ctrl+Shift+V pastes plain text, even if it is a drawing or a link.
- Pasted into a selected empty shape, text becomes its label, if the source has it.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/clipboard.ts
- frontend/packages/xdraw/components/App.clipboard.ts
- frontend/packages/xdraw/actions/actionClipboard.tsx
- frontend/packages/element/src/positionElementsOnGrid.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/clipboard.test.tsx

WHERE IT GOES
- `backend/internal/domain/editor/clipboard.go` decides what to make of it, given the kinds of content. `backend/internal/adapter/primary/ui/app.go` reads the clipboard.

WHAT TO TEST
- paste a line, three lines, a long line, and text with empty lines
- Ctrl+Shift+V of elements
- twice at the same place

TAKE CARE
- The recorder needs a step `paste <text>`, and `plain <text>`. Images need a test of their own.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 5.7 Drop files on the window

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 5.7 of ROADMAP.md, "Drop files on the window", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person drags files onto the window.

WHAT IT DOES
- A drawing replaces the content, and with Shift is added to it. Images are added where they are dropped, several beside each other. A library is added to the library.
- While dragging, the window says what will happen (`fileDrop`).
- After replacing, the message says how to undo it.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/FileDropOverlay.tsx
- frontend/packages/xdraw/components/App.clipboard.ts
- frontend/packages/xdraw/data/blob.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/fileDrop.test.tsx

WHERE IT GOES
- See what mygo tells about dropped files. What each kind does is a rule of the editor. Reading them goes through a port.

WHAT TO TEST
- No steps to record. Test in a table: each kind of file, two at once, an unknown one, with and without Shift.

TAKE CARE
- Replacing has to be one step of the history.

OTHER TASKS
It builds on: 5.3 for pictures with a drawing, 6.1 for libraries. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 5.8 Name of the drawing

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 5.8 of ROADMAP.md, "Name of the drawing", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A drawing has a name.

WHAT IT DOES
- The export dialog has a field for it. It is the suggested name of all saved files. Without one it is the default of the source, with date and time.
- Opening a file gives its name. The title of the window shows it.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/actions/actionExport.tsx
- frontend/packages/xdraw/components/ProjectName.tsx
- frontend/packages/xdraw/data/index.ts
- frontend/packages/xdraw/components/App.tsx

WHERE IT GOES
- A field of the editor's state, saved as `name` where the source saves it.

WHAT TO TEST
- No steps to record. Test in a table: the default, a name with `/`, one with an ending, after opening.

TAKE CARE
- Signs that a system doesn't allow in names have to go.

OTHER TASKS
It builds on: 5.2 for the field. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 5.9 Only used characters of fonts

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 5.9 of ROADMAP.md, "Only used characters of fonts", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
Exported SVG files hold only the characters they need.

WHAT IT DOES
- Each font in an SVG has only the characters of the drawing, as WOFF2.
- The text looks the same, with its ligatures and kerning as far as the source keeps them.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/subset/subset-main.ts
- frontend/packages/xdraw/subset/subset-shared.chunk.ts
- frontend/packages/xdraw/fonts/XdrawFontFace.ts

WHERE IT GOES
- `backend/internal/domain/export` puts the fonts in. Cutting them is work on bytes: an outgoing port, or part of `backend/internal/adapter/secondary/fonts`, which reads WOFF2 and `glyf` already.

WHAT TO TEST
- No steps to record. Test that a cut font has the characters it should, that a drawing looks the same with it, and that it is smaller. Try Chinese text with the font Xiaolai, which is by far the largest.

TAKE CARE
- The old app uses HarfBuzz. Search for a Go package that cuts fonts before writing one, and name what you looked at.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 5.10 All kinds of images

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 5.10 of ROADMAP.md, "All kinds of images", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person inserts any common kind of image.

WHAT IT DOES
- SVG, PNG, JPEG, GIF, WebP, BMP, ICO and AVIF. Today only PNG, JPEG and GIF work.
- Images larger than 1440 pixels on a side are made smaller. Files over 4 MiB after that are refused with `errors.fileTooBig`, unknown ones with `errors.unsupportedFileType`.
- SVG stays SVG in the file, and is cleaned first.
- In the dark theme SVG images are drawn inverted, as `renderElement.ts` does and the export already has it. Other images are not. `painter.dark` in `ui/draw.go` says which theme it is.
- The id of an image is the SHA-1 of its content, as before, so that the same one is kept once.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/data/blob.ts
- frontend/packages/xdraw/data/image.ts
- frontend/packages/element/src/image.ts
- frontend/packages/xdraw/appState.ts
- frontend/packages/common/src/constants.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/image.test.tsx

WHERE IT GOES
- Decoding and resizing are an outgoing port with an adapter. `golang.org/x/image` has WebP and BMP. SVG and AVIF need another package in pure Go: compare two or three first.

WHAT TO TEST
- No steps to record. Read a small file of each kind in a table, one with a wrong ending, one that is broken, and one with an enormous size in its head.

TAKE CARE
- Check the size in the head before decoding: a small file can unpack to gigabytes.
- Turn photos by their EXIF data, as browsers do.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 5.11 Keep the style

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 5.11 of ROADMAP.md, "Keep the style", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
New elements look like the last ones, also after a restart.

WHAT IT DOES
- Everything that starts with `currentItem` is kept, and what else `appState.ts` marks for the browser: the tool, lock, zoom, scroll, open panels and so on.
- What it marks for the browser only isn't in exported files.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/appState.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/appState.test.tsx

WHERE IT GOES
- Saving and reading in `backend/internal/domain/editor/document.go`, stored by `Desk` in `backend/internal/service/desk.go`. Keep what belongs to the drawing apart from what belongs to the person.

WHAT TO TEST
- a file has the same fields as before: the cases for that exist
- Test in a table: set each, save, read into a new editor.

TAKE CARE
- A file of an older version without these fields has to open with the defaults. Unknown values are ignored.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```
