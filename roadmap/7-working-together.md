# 7. Working together

Prompts for the pending tasks of this phase of the [roadmap](../ROADMAP.md). Copy one into an AI that works in this repository. How they are used, and what all have in common, is in the [README](README.md).

- [7.1 End-to-end encryption](#71-end-to-end-encryption)
- [7.2 Share by link](#72-share-by-link)
- [7.3 Live collaboration](#73-live-collaboration)
- [7.4 Cursors of others](#74-cursors-of-others)
- [7.5 Share dialog](#75-share-dialog)
- [7.6 Drawing on the server](#76-drawing-on-the-server)

## 7.1 End-to-end encryption

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 7.1 of ROADMAP.md, "End-to-end encryption", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
Shared drawings are encrypted as before, so that both apps can read them.

WHAT IT DOES
- AES-GCM with a key of 128 bits and a random IV of 12 bytes for each message. The key is written as in a JWK: base64url without padding, 22 characters.
- The container of `compressData` has a version, the metadata, the IV and the compressed content.
- The older format, with the IV in front, is read too.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/data/encryption.ts
- frontend/packages/xdraw/data/encode.ts
- frontend/xdraw-app/application/shareLinks.ts

WHERE IT GOES
- A new package `backend/internal/domain/secret` with `crypto/aes` and `crypto/cipher`. Random bytes come from outside as an `io.Reader`, `crypto/rand` in the composition root.

WHAT TO TEST
- No steps to record. Encrypt with the old app, put the bytes and the key into `testdata`, and read them. Then the other way. Add a changed byte, a wrong key and a cut file.

TAKE CARE
- Never use an IV twice with one key. Never write a key to a log or into an error.
- Limit the size of what is unpacked.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 7.2 Share by link

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 7.2 of ROADMAP.md, "Share by link", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person shares a drawing by a link, and opens such a link.

WHAT IT DOES
- "Shareable link" encrypts the drawing and its images, sends them to the server, and shows the link: `…#json=<id>,<key>`.
- Opening one asks before it replaces the drawing (`overwriteConfirm.modal.shareableLink`).
- Errors are those in `alerts`, such as `couldNotCreateShareableLinkTooBig`.

OLD SOURCE, at commit bab6b59
- frontend/xdraw-app/application/shareLinks.ts
- frontend/xdraw-app/application/FileManager.ts
- frontend/xdraw-app/adapters/secondary/server.ts
- frontend/packages/xdraw/components/ShareableLinkDialog.tsx
- frontend/packages/xdraw/components/JSONExportDialog.tsx

WHERE IT GOES
- The server exists: `POST /api/v2/post/` and `GET /api/v2/{id}`. The app needs an outgoing port for shared drawings with an HTTP adapter, and a service that uses it with task 7.1. The address of the server is an option of `xdraw-app`.

WHAT TO TEST
- No steps to record. Test against the real server, started in the test: share, open, a wrong key, a missing id, a drawing with images, one that is too large.

TAKE CARE
- The part after `#` is never sent to the server.
- A link can be opened from a field in the app. Whether the system opens `xdraw://` with it is a second step.

OTHER TASKS
It builds on: 7.1, 4.9 for the dialog. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 7.3 Live collaboration

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 7.3 of ROADMAP.md, "Live collaboration", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
Several people draw on the same canvas at the same time.

WHAT IT DOES
- Starting a session makes a room, `#room=<id>,<key>`, and shares the drawing. Others join with the link.
- Changes are sent encrypted and merged by `version` and `versionNonce`. The order is kept by `index`. Every 20 seconds everything is sent.
- Images go through the server, encrypted. The room is saved on the server too, for those who come later.
- Without a connection one can go on, and everything is merged afterwards. Undo only takes back one's own changes.

OLD SOURCE, at commit bab6b59
- frontend/xdraw-app/application/collab/Collab.tsx
- frontend/xdraw-app/application/collab/Portal.tsx
- frontend/xdraw-app/application/roomData.ts
- frontend/xdraw-app/application/roomLinks.ts
- frontend/xdraw-app/domain/constants.ts
- frontend/xdraw-app/domain/messages.ts
- frontend/xdraw-app/domain/joinAnswers.ts
- frontend/xdraw-app/adapters/secondary/socketio.ts
- frontend/xdraw-app/adapters/secondary/reconnectPacing.ts
- frontend/packages/xdraw/data/reconcile.ts

OLD TESTS, for more cases
- frontend/xdraw-app/tests/collab.test.tsx
- frontend/xdraw-app/tests/joinAnswers.test.ts
- frontend/xdraw-app/tests/reconnectPacing.test.ts
- frontend/xdraw-app/tests/roomData.test.ts

WHERE IT GOES
- The server exists: `backend/internal/service/relay.go` and `backend/internal/adapter/primary/socketio`. The app needs a client for it as an outgoing port with an adapter.
- Merging is a pure function: a new package `backend/internal/domain/reconcile`. The course of a session is a service.

WHAT TO TEST
- No steps to record. Tables from the old tests for merging. Then two editors, connected through the real server in one test: both change, one is offline for a while, one joins later. In the end both are the same.
- Then the old app and this one in the same room.

TAKE CARE
- Do it in parts, each with its own commit: 1. merging, 2. the client, 3. the session, 4. images, 5. reconnecting, 6. what the window shows.
- Changes from others come on another goroutine: hand them to the main one by `mygo.RunOnMain`.
- An element that is being edited here isn't replaced from outside: see `reconcile.ts`.

OTHER TASKS
It builds on: 7.1, 7.2. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 7.4 Cursors of others

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 7.4 of ROADMAP.md, "Cursors of others", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person sees where others are and what they do.

WHAT IT DOES
- Cursors with name and color, moving smoothly, and faint when someone is away. The colors follow from the id, as before.
- What others have selected is outlined in their color, and so are their selection box and lasso. Their laser shows.
- A list of all at the top. A click on someone follows them: the canvas shows what they see, with a frame around it, until one moves it oneself.

OLD SOURCE, at commit bab6b59
- frontend/packages/xdraw/remoteCursors.ts
- frontend/packages/xdraw/remoteTransforms.ts
- frontend/packages/xdraw/clients.ts
- frontend/packages/xdraw/components/UserList.tsx
- frontend/packages/xdraw/components/ViewportStatusFrame/ViewportStatusFrame.tsx
- frontend/packages/xdraw/renderer/interactiveScene.ts
- frontend/xdraw-app/domain/messages.ts

OLD TESTS, for more cases
- frontend/packages/xdraw/tests/remoteCursors.test.ts
- frontend/packages/xdraw/tests/remoteSelection.test.tsx
- frontend/packages/xdraw/tests/remoteTransforms.test.ts
- frontend/packages/xdraw/tests/clients.test.ts

WHERE IT GOES
- The smoothing (`samples` in `MOUSE_LOCATION`) is a rule: a new package in `backend/internal/domain`. Drawing in `backend/internal/adapter/primary/ui/canvas.go`.

WHAT TO TEST
- No steps to record. Tables from the old tests, with a clock of the test.

TAKE CARE
- Not more than one message per frame is sent. A cursor outside of the view shows at its edge.

OTHER TASKS
It builds on: 7.3, 3.18 for the laser. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 7.5 Share dialog

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 7.5 of ROADMAP.md, "Share dialog", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person starts a session and passes on the link.

WHAT IT DOES
- The "Share" button opens it: start a session, or a link to a copy. In a session: one's name, the link with a button to copy it, a QR code, and "Stop session".
- Stopping warns that the drawing from before will be replaced (`alerts.collabStopOverridePrompt`), if that is so.
- The button shows how many are there.

OLD SOURCE, at commit bab6b59
- frontend/xdraw-app/adapters/primary/ui/share/ShareDialog.tsx
- frontend/xdraw-app/adapters/primary/ui/share/ShareDialogContent.tsx
- frontend/xdraw-app/adapters/primary/ui/share/QRCode.tsx

WHERE IT GOES
- The helper for dialogs of task 4.9. A QR code is a pure function: a small package in Go or one of one's own.

WHAT TO TEST
- No steps to record. Test what the dialog shows in each state, and read the QR code back in a test.

TAKE CARE
- The name is kept for the next time.

OTHER TASKS
It builds on: 7.2, 7.3. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```

## 7.6 Drawing on the server

```text
You work on Xdraw, a whiteboard app that is ported from TypeScript to Go. You are in its repository.
Do task 7.6 of ROADMAP.md, "Drawing on the server", completely, and no other task.

First read CLAUDE.md, backend/README.md and roadmap/README.md, and follow them. They say how to run the old app, record its behavior, and check your work. The old app decides: if this prompt and its source disagree, follow the source, and say so at the end.

GOAL
A person keeps the drawing on a server instead of on this computer, if they want.

WHAT IT DOES
- An option of the app names the server. The drawing, images, library, chats and settings are kept there.
- It saves 500 ms after the last change, and tries again after 5 s. Until it is saved, closing the window warns. The message is `alerts.savingFailed`.
- If the drawing was changed elsewhere, nobody's work is lost: see how the source uses the version.

OLD SOURCE, at commit bab6b59
- frontend/xdraw-app/application/Autosave.ts
- frontend/xdraw-app/adapters/secondary/workspace.ts
- frontend/xdraw-app/adapters/secondary/saveEach.ts

OLD TESTS, for more cases
- frontend/xdraw-app/tests/autosave.test.ts
- frontend/xdraw-app/tests/workspace.test.ts

WHERE IT GOES
- The server exists: "Workspaces" in `backend/README.md`. The app gets a second adapter for the port `Desk` that uses HTTP. `backend/cmd/xdraw-app/main.go` chooses.

WHAT TO TEST
- No steps to record. Test against the real server, started in the test: save and read, a conflict of versions (412), no connection, and one that comes back.

TAKE CARE
- The server knows a workspace by a cookie. Keep its value in a file only the user can read.
- On this computer stays the default.

OTHER TASKS
It builds on: 5.11. Check in ROADMAP.md what is done.

DONE WHEN
- The app does all of the above, and looks like the old app.
- What can be recorded is in cases.json and passes on the editor and in the window. The rest has tables of tests.
- `task check` passes, with no test removed, skipped or weakened.
- ROADMAP.md and this prompt are updated in the same commit, as roadmap/README.md says.
Then tell what you did, what you checked and how, and what is still different.
```
