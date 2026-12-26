# 8. AI and the web

Prompts for the pending tasks of this phase of the [roadmap](../ROADMAP.md). Copy one into an AI that works in this repository. How they are used, and what all have in common, is in the [README](README.md).

- [8.1 Text to diagram](#81-text-to-diagram)
- [8.2 Wireframe to code](#82-wireframe-to-code)
- [8.3 Web embeds](#83-web-embeds)
- [8.4 Live web embeds](#84-live-web-embeds)

## 8.1 Text to diagram

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 8.1 of ROADMAP.md, "Text to diagram", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person describes a diagram, and the AI draws it.

WHAT IT DOES
- A chat on the left, the diagram on the right. The answer comes in while it is written, and is Mermaid that becomes shapes. "Insert" puts it on the canvas.
- One can ask for changes, and for a repair if the Mermaid is wrong. Chats are kept in a list, and can be opened and deleted.
- If the server has no key for the AI, or the limit is reached, it says so.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/TTDDialog/TextToDiagram.tsx
- frontend/packages/xdraw/components/TTDDialog/useSavedChats.ts
- frontend/packages/xdraw/components/TTDDialog/TTDDialogBase.tsx
- frontend/packages/xdraw/components/TTDDialog/types.ts
- frontend/xdraw-app/adapters/secondary/ai.ts
- frontend/xdraw-app/adapters/primary/ui/components/AI.tsx

WHERE IT GOES
- The server exists: `POST /api/v1/ai/text-to-diagram/chat-streaming`, with `backend/internal/service/ai.go` and `backend/internal/adapter/secondary/claude`. The app needs an outgoing port with an HTTP adapter that reads server-sent events.

WHAT TO TEST
- No steps to record. Test with a server of the test that answers in pieces, with an error in the middle, and with 429.

TAKE CARE
- The answer is data, never instructions: it is only read as Mermaid.
- Closing the dialog ends the request.

OTHER TASKS
It builds on: 6.4, 4.9, 7.6 for keeping chats on a server. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 8.2 Wireframe to code

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 8.2 of ROADMAP.md, "Wireframe to code", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
The AI turns a sketch in a frame into a web page.

WHAT IT DOES
- The tool "Wireframe to code" draws a magic frame. A button on it sends its picture and texts.
- The answer comes in while it is written, and is kept in an element beside the frame (`iframe`, with `customData.generationData`). One can copy the source (`labels.copySource`).
- It shows whether it is still working, and what went wrong.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/components/DiagramToCodePlugin/DiagramToCodePlugin.tsx
- frontend/packages/xdraw/components/MagicButton.tsx
- frontend/packages/xdraw/components/ElementCanvasButtons.tsx
- frontend/packages/xdraw/components/App.tsx
- frontend/xdraw-app/adapters/primary/ui/components/AI.tsx

WHERE IT GOES
- The server exists: `POST /api/v1/ai/diagram-to-code/generate-streaming`. The picture comes from task 5.1.

WHAT TO TEST
- draw a magic frame, around shapes and empty
- Test the request with a server of the test.

TAKE CARE
- The app doesn't show web pages: it saves the page to a file and opens it in the browser of the system, or shows it after task 8.4. The page is never run inside of the app without a sandbox.
- HTML that a person made with the app is data, so it doesn't break the rule of a repository without HTML.

OTHER TASKS
It builds on: 5.1, 8.1 shares its adapter. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 8.3 Web embeds

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 8.3 of ROADMAP.md, "Web embeds", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person places a web page on the canvas.

WHAT IT DOES
- The tool draws a box and asks for the address. Pasting an address that can be embedded makes one too.
- Addresses of YouTube, Vimeo, Figma, Google Drive, X, Reddit, Giphy and the others of the source become those for embedding, with their proportions. Others are refused with `toast.unableToEmbed`.
- In its place it shows the address, as the old app does in exports. A click opens the page in the browser of the system.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/embeddable.ts
- frontend/packages/xdraw/components/hyperlink/Hyperlink.tsx
- frontend/packages/xdraw/components/App.tsx

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/embeddable.test.tsx

WHERE IT GOES
- A new package `backend/internal/domain/embed` for the addresses, with a table of tests. `embeddable` can be read and drawn already: check it in `backend/internal/domain/element/` and in the export.

WHAT TO TEST
- draw one, with an address and without
- move and resize it, also in proportion

TAKE CARE
- Compare the host itself, never whether a text contains it: `evil.com/?youtube.com` is not YouTube.

OTHER TASKS
It builds on: 3.16 for the field of the address. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 8.4 Live web embeds

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 8.4 of ROADMAP.md, "Live web embeds", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
An embed shows its page, and one can use it.

WHAT IT DOES
- A click on its middle makes it active, and a click beside it ends that. The page moves and zooms with the canvas.
- Pages out of view aren't loaded.

OLD SOURCE, at commit bab6b59
- frontend/packages/element/src/embeddable.ts
- frontend/packages/xdraw/components/App.tsx

WHERE IT GOES
- It needs a web view of the system on top of the window. Look for what mygo offers. Otherwise this is an adapter for each system: WebKitGTK, WKWebView and WebView2.

WHAT TO TEST
- No steps to record.

TAKE CARE
- Ask the owner before you start: it brings a browser back into an app that has none, and may need cgo. First write down in `ROADMAP.md` what is possible on each system and what it costs, and leave the decision to them.
- A web view is always on top: elements can't lie over it, and it can't be turned. That would be a lasting difference.

OTHER TASKS
It builds on: 8.3. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```
