# Roadmap

What the desktop app in Go has of the web app it replaces, and what is still missing. The goal is the same features, look and behavior. The list was made from the source of the web app: its actions, tools, shortcuts, menus and dialogs.

**63 features are pending.** They are done one by one, from top to bottom.

| Phase | Done | Pending |
| --- | --- | --- |
| [1. Arrows and lines](#1-arrows-and-lines) | 11 | 0 |
| [2. Selecting and arranging](#2-selecting-and-arranging) | 11 | 4 |
| [3. Shapes, text and style](#3-shapes-text-and-style) | 1 | 19 |
| [4. Look of the app](#4-look-of-the-app) | 1 | 17 |
| [5. Files and clipboard](#5-files-and-clipboard) | 2 | 9 |
| [6. Library, charts and diagrams](#6-library-charts-and-diagrams) | 0 | 4 |
| [7. Working together](#7-working-together) | 0 | 6 |
| [8. AI and the web](#8-ai-and-the-web) | 0 | 4 |
| **Total** | **26** | **63** |

S, M and L are the sizes of the work: small, medium, large. The names after it are where the feature is in the old source, under `frontend/packages` or `frontend/xdraw-app` of commit `bab6b59`.

`cmd/xdraw-mcp-go`, which lets an AI draw, wasn't in the web app and isn't counted. It could still get tools to align and distribute, to check and compare drawings, to use shape libraries and charts, and to draw in the app while it is open.

## How a feature gets done

Every pending feature has a full prompt: click its number, copy the block, and give it to an AI that works in this repository. [roadmap/README.md](roadmap/README.md) explains how, and also has one prompt that takes the next task by itself.

A person or an AI does the same with each:

1. Get the old app beside this one, at commit `bab6b59`.
2. Record cases of the feature with it, into `editortest/cases.json`.
3. Port the rules to `internal/domain`, and what one sees to `internal/adapter/primary/ui`, until `task check` passes. For what has no steps to record, compare pictures of both.
4. Tick the feature here, change the counts and delete its prompt, in the same commit.

A feature is only ticked when its cases are the same as in the old app. A difference that stays is listed in `Different` in `editortest.go`, with the reason.

## 1. Arrows and lines

First, as most drawings use them.

- [x] **1.1** New arrows attach to shapes, and to a side or a fixed point of them; Ctrl draws without · L · `element/binding.ts`
- [x] **1.2** Attached arrows find the best place on the outline again when a shape moves · M · `element/binding.ts`
- [x] **1.3** Arrow types to choose: sharp, curved, elbow (`A` again switches) · M · `changeArrowType`
- [x] **1.4** Elbow arrows that find their way around shapes, with segments to drag · L · `element/elbowArrow.ts`
- [x] **1.5** Arrowheads to choose for both ends, 14 kinds and none · S · `changeArrowhead`
- [x] **1.6** Edit the points of a line one by one: add, delete, select several (Ctrl+Enter) · M · `toggleLinearEditor`
- [x] **1.7** Close a line into a polygon, and open it · S · `togglePolygon`
- [x] **1.8** Text at the end of an arrow, with the text tool · M · `element/arrowEndpointText.ts`
- [x] **1.9** Settings: attach arrows, snap to the middle of sides · S · `arrowBinding`, `midpointSnapping`
- [x] **1.10** Drag the label of an arrow along it · S · `isBoundTextGrabbable`
- [x] **1.11** Shift, Alt and Ctrl act on the point being dragged as soon as they are pressed, not only once the pointer moves · S · `maybeHandleArrowPointlikeDrag`

## 2. Selecting and arranging

- [x] **2.1** Select inside of a group: double click to enter, Ctrl+click, Ctrl+drag · M · `App.tsx`, `element/groups.ts`
- [x] **2.2** Alt+click goes through elements that lie on each other · S · `App.tsx`
- [x] **2.3** Align left, right, top, bottom and to the middles (Ctrl+Shift+arrows) · S · `element/align.ts`
- [x] **2.4** Distribute evenly, both ways · S · `element/distribute.ts`
- [x] **2.5** Flip, both ways (Shift+H, Shift+V) · M · `actionFlip.ts`
- [x] **2.6** Lock elements, and unlock one or all (Ctrl+Shift+L) · M · `actionElementLock.ts`
- [x] **2.7** Copy and paste styles (Ctrl+Alt+C, Ctrl+Alt+V) · S · `actionStyles.ts`
- [x] **2.8** Guides that snap to other elements and gaps (Alt+S) · L · `snapping.ts`
- [x] **2.9** Grid: show it and snap to it (Ctrl+') · M · `gridMode`
- [ ] [**2.10**](roadmap/2-selecting-and-arranging.md#210-lasso-selection) Lasso selection · M · `lasso`
- [x] **2.11** Box selection that also takes what it only touches · S · `boxSelectionMode`
- [ ] [**2.12**](roadmap/2-selecting-and-arranging.md#212-change-the-type-of-a-shape) Change a shape into another type (Tab) · M · `ConvertElementTypePopup.tsx`
- [ ] [**2.13**](roadmap/2-selecting-and-arranging.md#213-frame-tools) Frame tools: wrap the selection, select all in it, take all out, rename, clipping and visibility; a frame that is resized takes in what it then surrounds · M · `actionFrame.ts`
- [ ] [**2.14**](roadmap/2-selecting-and-arranging.md#214-right-click-menu) Right-click menu, for elements and the canvas; dragging with the right button pans · M · `App.contextMenu.tsx`
- [x] **2.15** Outline the frame that what is dragged would go into · S · `frameToHighlight`

## 3. Shapes, text and style

- [ ] [**3.1**](roadmap/3-shapes-text-and-style.md#31-font-picker) Font picker with all fonts, search, and picks to rearrange (Shift+F) · M · `FontPicker`
- [ ] [**3.2**](roadmap/3-shapes-text-and-style.md#32-font-size-by-key) Larger and smaller font size by key (Ctrl+Shift+> and <) · S · `increaseFontSize`
- [ ] [**3.3**](roadmap/3-shapes-text-and-style.md#33-vertical-alignment-of-labels) Vertical alignment of labels · S · `changeVerticalAlign`
- [ ] [**3.4**](roadmap/3-shapes-text-and-style.md#34-text-and-its-shape) Bind text to a shape, unbind it, wrap text in a shape · M · `actionBoundText.tsx`
- [ ] [**3.5**](roadmap/3-shapes-text-and-style.md#35-wrapping-and-automatic-width-of-text) Turn wrapping (W) and automatic width (Alt+W) of text on and off, the latter also by its handle · S · `toggleWrap`, `autoResize`
- [ ] [**3.6**](roadmap/3-shapes-text-and-style.md#36-numbered-texts-count-on) Duplicating a numbered text counts on: `1.` gives `2.` · S · `element/listMarker.ts`
- [ ] [**3.7**](roadmap/3-shapes-text-and-style.md#37-web-fonts) Web fonts that a drawing names · M · `fonts/google`
- [ ] [**3.8**](roadmap/3-shapes-text-and-style.md#38-color-picker) Color picker with shades, keys, custom and recent colors, and picks to rearrange (S, G) · M · `ColorPicker`
- [ ] [**3.9**](roadmap/3-shapes-text-and-style.md#39-eye-dropper) Eye dropper (I, Shift+S, Shift+G) · M · `EyeDropper.tsx`
- [ ] [**3.10**](roadmap/3-shapes-text-and-style.md#310-pressure-of-strokes) Pressure of free-draw strokes: even or varying · S · `changeFreedrawMode`
- [ ] [**3.11**](roadmap/3-shapes-text-and-style.md#311-zigzag-fill) Zigzag fill · S · `changeFillStyle`
- [ ] [**3.12**](roadmap/3-shapes-text-and-style.md#312-pie-slices) Pie slices: turn an ellipse into one and drag its sides · M · `actionPieSlice.ts`
- [ ] [**3.13**](roadmap/3-shapes-text-and-style.md#313-bucket-fill) Bucket fill (B) · M · `element/bucketFill.ts`
- [ ] [**3.14**](roadmap/3-shapes-text-and-style.md#314-draw-to-shape) Draw to shape: sketches become clean shapes (Shift+X) · M · `element/convertToShape.ts`
- [ ] [**3.15**](roadmap/3-shapes-text-and-style.md#315-crop-images) Crop images (double click or Enter) · M · `actionCropEditor.tsx`
- [ ] [**3.16**](roadmap/3-shapes-text-and-style.md#316-links) Links on elements, and to other elements (Ctrl+K) · M · `hyperlink`, `ElementLinkDialog.tsx`
- [ ] [**3.17**](roadmap/3-shapes-text-and-style.md#317-flowcharts-from-the-keyboard) Flowcharts from the keyboard (Ctrl+arrows, Alt+arrows) · M · `element/flowchart.ts`
- [ ] [**3.18**](roadmap/3-shapes-text-and-style.md#318-laser-pointer) Laser pointer (K) · M · `laserTrails.ts`
- [x] **3.19** Trail behind the eraser · S · `eraser/index.ts`
- [ ] [**3.20**](roadmap/3-shapes-text-and-style.md#320-text-tool) Text tool: drag for a text of a fixed width, and show what a click would label or edit · M · `App.textTool.ts`

## 4. Look of the app

- [x] **4.1** Dark mode, light mode and that of the system (Alt+Shift+D) · M · `toggleTheme`
- [ ] [**4.2**](roadmap/4-look-of-the-app.md#42-languages) Choose the language, of 31, with the window mirrored for right-to-left ones · M · `LanguageList.tsx`
- [ ] [**4.3**](roadmap/4-look-of-the-app.md#43-zoom-menu-and-zoom-to-fit) Zoom menu; zoom to fit (Shift+1) and to the selection (Shift+2) · S · `actionCanvas.tsx`
- [ ] [**4.4**](roadmap/4-look-of-the-app.md#44-pages-by-key) Page up, down, left and right by key · S · `App.tsx`
- [ ] [**4.5**](roadmap/4-look-of-the-app.md#45-scrollbars-and-the-way-back) Scrollbars, and a button back to the drawing · S · `scene/scrollbars.ts`
- [ ] [**4.6**](roadmap/4-look-of-the-app.md#46-minimap) Minimap · M · `Minimap`
- [ ] [**4.7**](roadmap/4-look-of-the-app.md#47-search-on-the-canvas) Search text on the canvas (Ctrl+F) · M · `SearchMenu.tsx`
- [ ] [**4.8**](roadmap/4-look-of-the-app.md#48-command-palette) Command palette (Ctrl+/, Ctrl+Shift+P) · M · `CommandPalette`
- [ ] [**4.9**](roadmap/4-look-of-the-app.md#49-help) Help with all shortcuts (?) · S · `HelpDialog.tsx`
- [ ] [**4.10**](roadmap/4-look-of-the-app.md#410-properties-in-numbers) Properties with numbers to edit: position, size, angle (Alt+/) · M · `Stats`
- [ ] [**4.11**](roadmap/4-look-of-the-app.md#411-zen-mode-and-view-mode) Zen mode (Alt+Z) and view mode (Alt+R) · S · `zenMode`, `viewMode`
- [ ] [**4.12**](roadmap/4-look-of-the-app.md#412-preferences) Preferences menu, hints on and off, mouse or trackpad · S · `DefaultItems.tsx`
- [ ] [**4.13**](roadmap/4-look-of-the-app.md#413-welcome-screen) Welcome screen · S · `welcome-screen`
- [ ] [**4.14**](roadmap/4-look-of-the-app.md#414-questions-before-a-drawing-is-lost) Question before clearing (Ctrl+Delete) or overwriting a drawing · S · `ConfirmDialog.tsx`, `OverwriteConfirm`
- [ ] [**4.15**](roadmap/4-look-of-the-app.md#415-all-hints) All hints, and only for what works: those for flowcharts and point editing show already · S · `HintViewer.tsx`, `CursorHint.tsx`
- [ ] [**4.16**](roadmap/4-look-of-the-app.md#416-toolbar) Toolbar: drag a tool to the canvas, fold in narrow windows, pen mode · M · `Toolbar.tsx`
- [ ] [**4.17**](roadmap/4-look-of-the-app.md#417-small-windows-and-touch) Layouts for small windows and touch · M · `MobileMenu.tsx`
- [ ] [**4.18**](roadmap/4-look-of-the-app.md#418-short-messages) Short messages about what was done, such as copied or saved · S · `Toast.tsx`

## 5. Files and clipboard

- [x] **5.1** Export PNG, with scale and a check of the size · M · `scene/export.ts`
- [ ] [**5.2**](roadmap/5-files-and-clipboard.md#52-export-dialog) Export dialog: preview, background, dark, padding, only the selection, drawing data in the image · M · `ImageExportDialog.tsx`
- [x] **5.3** Open a PNG or SVG that has its drawing in it · S · `data/blob.ts`
- [ ] [**5.4**](roadmap/5-files-and-clipboard.md#54-copy-as-a-picture) Copy as PNG (Shift+Alt+C) and as SVG · S · `actionClipboard.tsx`
- [ ] [**5.5**](roadmap/5-files-and-clipboard.md#55-save-to-the-same-file) Save to the open file again without asking (Ctrl+S), and save as · S · `saveToActiveFile`
- [ ] [**5.6**](roadmap/5-files-and-clipboard.md#56-paste-everything) Paste images, and text with images; paste as plain text (Ctrl+Shift+V); lines as one text or several · M · `clipboard.ts`
- [ ] [**5.7**](roadmap/5-files-and-clipboard.md#57-drop-files-on-the-window) Drop files, images and libraries on the window · S · `FileDropOverlay.tsx`
- [ ] [**5.8**](roadmap/5-files-and-clipboard.md#58-name-of-the-drawing) Name of the drawing · S · `changeProjectName`
- [ ] [**5.9**](roadmap/5-files-and-clipboard.md#59-only-used-characters-of-fonts) Only the used characters of fonts in exported images · M · `subset`
- [ ] [**5.10**](roadmap/5-files-and-clipboard.md#510-all-kinds-of-images) Insert SVG, WebP, BMP, ICO and AVIF images, make large ones smaller, and refuse files that are too large · M · `imageOptions`
- [ ] [**5.11**](roadmap/5-files-and-clipboard.md#511-keep-the-style) Keep the chosen style of new elements when the app is started again · S · `appState.ts`

## 6. Library, charts and diagrams

- [ ] [**6.1**](roadmap/6-library-charts-and-diagrams.md#61-library) Library sidebar: add, insert, search, remove, open and save · L · `LibraryMenu.tsx`
- [ ] [**6.2**](roadmap/6-library-charts-and-diagrams.md#62-shared-libraries) Browse shared libraries and publish one · M · `PublishLibrary.tsx`; the server part exists
- [ ] [**6.3**](roadmap/6-library-charts-and-diagrams.md#63-charts-from-tables) Paste a table as a bar, line or radar chart · M · `charts`
- [ ] [**6.4**](roadmap/6-library-charts-and-diagrams.md#64-mermaid) Mermaid flowcharts, sequence and class diagrams into shapes; others as an image · L · `mermaid.ts`; the package it uses needs a port too

## 7. Working together

The server part of these exists.

- [ ] [**7.1**](roadmap/7-working-together.md#71-end-to-end-encryption) End-to-end encryption, the same as before · S · `data/encryption.ts`
- [ ] [**7.2**](roadmap/7-working-together.md#72-share-by-link) Share a drawing by link, and open one · M · `shareLinks.ts`
- [ ] [**7.3**](roadmap/7-working-together.md#73-live-collaboration) Live collaboration: rooms, changes and images · L · `Collab.tsx`, `data/reconcile.ts`
- [ ] [**7.4**](roadmap/7-working-together.md#74-cursors-of-others) Cursors, selections and names of others; follow someone; laser for others · M · `remoteCursors.ts`, `UserList.tsx`
- [ ] [**7.5**](roadmap/7-working-together.md#75-share-dialog) Share dialog with QR code · S · `ShareDialog.tsx`
- [ ] [**7.6**](roadmap/7-working-together.md#76-drawing-on-the-server) Keep the drawing on the server instead of on this computer, if wanted · M · `Autosave.ts`

## 8. AI and the web

The server part of AI exists.

- [ ] [**8.1**](roadmap/8-ai-and-the-web.md#81-text-to-diagram) Text to diagram, as a chat with its history (needs Mermaid) · L · `TTDDialog`
- [ ] [**8.2**](roadmap/8-ai-and-the-web.md#82-wireframe-to-code) Wireframe to code, in a magic frame · M · `DiagramToCodePlugin`
- [ ] [**8.3**](roadmap/8-ai-and-the-web.md#83-web-embeds) Web embeds: draw and link one, with a picture in its place · M · `element/embeddable.ts`
- [ ] [**8.4**](roadmap/8-ai-and-the-web.md#84-live-web-embeds) Web embeds that show the live page · L · needs a web view of the system; may not match exactly

## Done

1703 of 1726 recorded cases give the same result as in the old app. They cover the features below and those ticked above, not the pending ones. The other 23 are under [Different on purpose](#different-on-purpose).

**Tools**

- [x] Hand, selection, rectangle, diamond, ellipse, arrow, line, free-draw, text, sticky note, eraser, frame
- [x] Insert an image from a file
- [x] Keep the tool after drawing (`Q`)
- [x] All tool shortcuts, letters and numbers
- [x] Hold Shift, Alt or Space while drawing, moving, resizing, turning and panning; what is dragged follows a key as soon as it is pressed

**Editing**

- [x] Select by click, Shift+click and box; select all
- [x] Move, resize, turn, duplicate, delete, nudge with the arrow keys
- [x] Group and ungroup; four ways to reorder
- [x] Reach what is in a group: a double click enters it, Ctrl+click and Ctrl+drag select the elements themselves, Escape leaves it again; all of it works inside of nested groups
- [x] Go through what lies on each other with Alt+click
- [x] Align with Ctrl+Shift+arrow and distribute with Alt+H and Alt+V, or with the buttons in the panel; a group moves as one
- [x] Mirror with Shift+H and Shift+V; an arrow that is attached swaps its heads
- [x] Lock with Ctrl+Shift+L. A click on something locked shows a button that unlocks it, and the menu unlocks all
- [x] A grid with Ctrl+' or from the menu, that everything lands on; Ctrl puts something beside it. Its size is read from files and saved in them
- [x] A selection box that takes what it surrounds, or also what it touches, as chosen in the menu
- [x] Copy and paste styles, with Ctrl+Alt+C and Ctrl+Alt+V
- [x] Labels in shapes and on arrows, with wrapping; sticky notes that fit their text
- [x] Drag the points of a line or arrow, and bend it; edit them one by one, with Ctrl+Enter, a double click on a line or a button in the panel
- [x] Close lines into polygons by choosing a background, and break them open again in the panel
- [x] Frames that hold, move and drop what is in them; the one that something would go into is outlined, and so is what a new frame takes in
- [x] Arrows that attach to shapes and follow them; sharp, curved and elbow ones, to choose in the panel or with `A`
- [x] Labels of arrows that can be dragged along them
- [x] In the menu: whether arrows attach (Ctrl does the opposite), and whether they snap to the middles of sides; both are kept
- [x] Arrowheads for both ends of an arrow, with a key for most of them
- [x] Elbow arrows that go around shapes, snap to the middles of sides, and have segments to drag, pin and release
- [x] Erase by dragging: what will go is faint until the release, Alt (Option on a Mac) spares it again, and a trail follows the pointer
- [x] Undo and redo
- [x] Copy, cut and paste elements and plain text

**Look**

- [x] Light and dark theme, or that of the system, for the window and the drawing; the choice is kept
- [x] Stroke, background and canvas color, with a picker
- [x] Fill, stroke width and style, sloppiness, edges, opacity
- [x] The point of a line under the pointer lights up, the cursor shows what a drag would do, and the type of a new arrow shows next to it
- [x] Three fonts, four sizes, alignment
- [x] Hand-drawn rendering of all element types, arrowheads and elbow arrows in files included

**App**

- [x] Toolbar, hints, properties panel, main menu, zoom and undo buttons
- [x] Zoom and pan by wheel, pinch and keys
- [x] Open and save `.xdraw`, open `.excalidraw` and pictures with their drawing, export SVG and PNG
- [x] Autosave on this computer
- [x] Linux, macOS and Windows builds; only Linux has been run

## Different on purpose

- An elbow arrow's end always attaches to the shape it is dropped on. In the old app it doesn't when the last move of the pointer changed how many corners the arrow has.
- The label of an arrow is saved where it is. The old app saves where it was before the shape moved, and only draws it in the right place.
- While the points of a line are edited:
  - One Ctrl+Z brings back a line all points of which were deleted. The old app needs two, and doesn't select it.
  - Dragging the whole line can be undone. In the old app nothing can be undone after that.
  - Clicking the line of an attached arrow leaves it attached. The old app lets go of its end.
  - Escape drops the new point that follows the pointer with Alt. The old app keeps it.
  - Clicking the label of the arrow does nothing. The old app is left with the points of an arrow that isn't selected.
  - Alt+Shift+click always locks the angle from the last point. In the old app it is the one before that until the pointer moves again.
- A new arrow is selected even if Ctrl is held at the click that ends it. The old app leaves it unselected.
- A line whose ends join when it gets a background is saved with its new size. The old app saves the one from before.
- Aligning or distributing a frame takes along what is in it. The old app moves only the frame.
- The label of a shape in a group is selected with its shape. After typing it, the old app also counts it as an element of its own.
- The grid, the kind of selection box and "Unlock all" are in the main menu, until there is a [right-click menu](roadmap/2-selecting-and-arranging.md#214-right-click-menu). "Unlock all" is always listed, and does nothing when nothing is locked or something is selected.
- Every turn of the wheel zooms. The old app loses one right after it zoomed.
- While resizing and drawing, the guides show at once. In the old app they show one movement of the pointer late.
- The old app says "Double-click to toggle the arrowhead" over the end of an arrow, but a double click there writes its label. The port does the same, without saying otherwise.

## Left out

- Links to Xdraw+ and social media, and the visual debugger: not features of the drawing.
- Embedding the editor into other web pages as a React package: there is no web page any more.
- Using the app in a browser. It is a desktop app now.
