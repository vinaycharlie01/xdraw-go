# Backend

Everything is Go:

- `xdraw-app` is the editor as a [desktop app](#the-desktop-app).
- `xdraw-server` is the backend for drawings, share links, rooms, images, live collaboration, shape libraries and AI. The web app used it; the desktop app doesn't yet.
- `xdraw` turns drawings into SVG images on the command line, and the server does so over HTTP.

## Run it

From the root of the repository:

```sh
task app     # build and start the desktop app
task serve   # build and start the server on http://localhost:3002
```

Or the server in a container, with `docker-compose.yml` in the root. `bin/xdraw-server -h` lists the options. `-app` names a folder with a web app to serve, if you have one. Browsers only encrypt on `https://` and `localhost`, so put a proxy with a certificate in front of the server to use it from other computers.

## HTTP interface

Shared drawings, rooms and their images are encrypted in the browser. The key is only in the link, after `#`, which browsers don't send. Workspaces, the export, libraries and what is sent to the AI are not encrypted by the browser.

| Request | Does |
| --- | --- |
| `POST /api/v1/workspace` | Gives the browser a workspace, if it has none, as a cookie |
| `GET`, `PUT /api/v1/workspace/{drawing,library,chats}` | A document of the workspace. `PUT` needs `If-Match` or `If-None-Match: *`, like a room; `If-Match: *` replaces any version |
| `GET`, `PATCH /api/v1/workspace/settings` | Its settings. `PATCH` changes those in the body and keeps the others |
| `GET`, `PUT /api/v1/workspace/files/{id}` | An image of its drawing |
| `POST /api/v2/post/` | Stores a shared drawing; answers `{"id": …}` |
| `GET /api/v2/{id}` | Returns it |
| `GET /api/v1/rooms/{room}/scene` | Returns the drawing of a room, with its version as `ETag` |
| `PUT /api/v1/rooms/{room}/scene` | Replaces it. Needs `If-Match` with the version, or `If-None-Match: *` for a new room; answers 412 if someone else was faster |
| `GET`, `PUT /api/v1/files/{rooms,shareLinks}/{owner}/{id}` | An image of a room or a shared drawing. One of a shared drawing can't be replaced |
| `POST /api/v1/export/svg` | Turns the `.xdraw` file in the body into an image. Options: `dark`, `transparent`, `background`, `frame`, `noFonts`, `padding`, `scale`, `width`, `height`, `side`, `maxSide` |
| `GET /libraries`, `/libraries/{id}` | Pages with the approved libraries, or with one of them |
| `GET /libraries/{id}/{file,preview}` | Its shapes, and a picture of them |
| `POST /api/v1/libraries/submit` | Submits a library, as a form; answers `{"url": …}` with its page |
| `POST /api/v1/ai/text-to-diagram/chat-streaming` | Continues a conversation, `{"messages": [{"role", "content"}]}`, with Mermaid code |
| `POST /api/v1/ai/diagram-to-code/generate-streaming` | Turns a wireframe, `{"image", "texts", "theme"}`, into an HTML page |
| `/socket.io/` | Live collaboration, over WebSocket |
| `GET /healthz` | Answers `ok` |

The AI answers with server-sent events while it writes.

### Workspaces

What the web app keeps for a person is on the server, not in the browser. There are no accounts: the browser gets a random id in a cookie that scripts can't read and other sites can't use. Over `https://` no other subdomain can set it either, so a proxy in front must send `X-Forwarded-Proto: https`. All settings together can have 256 KiB. Without the cookie, as in another browser or after deleting cookies, there is a new, empty workspace. The browser drops it 400 days after the last visit. Those who run the server can read workspaces. Images that a drawing no longer uses stay on the server.

Whoever knows the id of a room can write to it. There are no accounts and no limit on how much is stored, so don't open the server to the internet without a proxy that limits requests.

All members of a room must be on the same server.

## Storage

|  | Where | For |
| --- | --- | --- |
| Default | Files under `-data`, for one server only | Trying it out, a small server |
| `DATABASE_URL` is set | PostgreSQL | Everything else; several servers can share it |

```sh
DATABASE_URL='postgres://user:password@host/database' task serve
```

`docker-compose.yml` in the root starts the server with a database. The server makes and updates its tables when it starts. Data isn't moved from files to the database.

The SQL is in `internal/adapter/secondary/postgres`. Tables are in `migrations`, which [goose](https://github.com/pressly/goose) applies, and queries in `queries`, from which [sqlc](https://sqlc.dev) generates the package `db`. To change a table, add a migration and run `task generate`.

## Shape libraries

A library that is published in the app waits for approval. The server logs its id, and its page is only found by those who have the link. With the same `DATABASE_URL` or `-data` as the server, which can keep running:

```sh
bin/xdraw-server -approve-library <id>   # show it to everyone
bin/xdraw-server -remove-library <id>
```

The collection starts empty. Links from `libraries.xdraw.com` still work.

## AI features

"Text to diagram" and "Wireframe to code" use Claude, and are off until the server gets the key of an Anthropic account:

```sh
ANTHROPIC_API_KEY=… task serve
```

The account pays for what everyone on the server asks. An address can make 100 requests a day; `-ai-limit` changes that. The count is kept in memory, by each server. Behind a proxy all users share the address of the proxy, so raise the limit and let the proxy count.

## Architecture

Hexagonal; dependencies point inwards only. [Pictures of it](../README.md#architecture) are in the main README.

| Package | Holds | May import |
| --- | --- | --- |
| `internal/domain/*` | Geometry, sketching, elements. Pure: no I/O, no context | domain |
| `internal/port` | Incoming and outgoing interfaces | domain |
| `internal/service` | Use cases | domain, port |
| `internal/adapter/primary/*` | Ways in: command line (`cli`), HTTP (`web`), collaboration (`socketio`), the window (`ui`) | port, domain |
| `internal/adapter/secondary/*` | Ways out: fonts (`fonts`), files (`disk`), database (`postgres`), AI (`claude`), file dialogs (`dialogs`), the log (`logging`) | port, domain |
| `cmd/*` | Composition roots | everything |

### Logging

`main` calls `logging.Setup` once. All other code calls `slog` itself, such as `slog.Warn("tool failed", "tool", name, "error", err)`: no logger in a struct or parameter. `internal/domain` doesn't log, as it is pure; it returns errors.

The log goes to standard error. `-v` adds debug messages, such as each request to the server. Never log what gives access to a drawing: ids of workspaces, rooms and shared drawings, addresses with these, or keys. Tests read the log with `logtest.Capture`.

## Export from the command line

```sh
bin/xdraw export -o drawing.svg drawing.xdraw
bin/xdraw export -dark -scale 2 - < drawing.xdraw > drawing.svg
```

## Parity

Much of `internal/domain` is a port of the TypeScript that used to be here. That code ran in Chromium, and what it returned is recorded in `internal/domain/*/testdata/parity.json`. `task test` replays the recordings and compares every number to the last bit. For `export`, 300 random drawings were exported with random settings, and the SVG files must be the same character for character. Widths of texts are in `internal/adapter/secondary/fonts/testdata/widths.json`; the port agrees to one part in a million.

The recordings can't be made anew without the TypeScript. It is in the history, before the commit that removed `frontend`; `task oracle` made them there, and `task record-cases` the cases of the editor.

- **Chromium is the reference, not Node.** Node 22 and Chromium return different last bits for `sin`, `cos`, `tan`, `atan2`, `asin` and `**`, and drawings are made in browsers.
- **Chromium's trigonometry returns the nearest float64**, so `jsnum` computes the correctly rounded result instead of copying an algorithm.
- **Known difference:** Chromium's `x ** 3` is one unit off for about one input in a thousand. The port returns the nearest float64. The geometry functions that cube a number are therefore compared with a tolerance of four units in the last place; they are listed in `geom_test.go`.
- Go evaluates constant expressions such as `math.Pi / 180` exactly, and may fuse `a*b + c` on arm64. Both change last bits: keep such expressions in variables, and wrap products in `float64(...)`.

Deliberate differences from the original, on input it hangs, crashes or gives up on:

- `rough.SVGPath` returns an error for a number after a closed path (`M0 0Z5`), where the original loops forever.
- `rough` stops a hachure whose coordinates are too large for the scan to advance.
- `rough.Work` limits how many lines a shape may take, as a small file can ask for billions. A shape above that isn't drawn, and `POST /api/v1/export/svg` refuses the drawing.
- `geom.Simplify` keeps more points of a zigzag that would take it forever.
- `geom.PointsOnBezier` returns for non-finite points, where the original overflows its stack.
- A line, stroke or frame without a position or size counts as 0 there. The original writes `NaN` as the size of the image, which shows nothing.

Other deliberate differences:

- `text` remembers the width of whole characters. The original does by their first UTF-16 unit, so that it takes the width of one emoji for others.
- `fonts` puts whole font files into an image, where the original puts in only the characters that are used. Images look the same but are larger.
- Characters that none of the fonts have are measured in Liberation Sans, or as a square. The original asks the system for a font, so its result depends on the computer.

Not in the SVG export yet: web pages in `iframe`s, and the drawing itself as metadata (`exportEmbedScene`). Metadata of fonts that the host app registers is not supported either.

## The desktop app

`cmd/xdraw-app` is the editor as a native program for Linux, macOS and Windows. It draws with [mygo](https://github.com/egoist/mygo), which is Go alone: no web page, no JavaScript, no C compiler.

```sh
task app
```

On Linux it needs GTK 4.14 or newer (`libgtk-4-1` on Debian and Ubuntu, `gtk4` on Fedora and Arch). The drawing is kept in `xdraw/drawing.xdraw` in the user's configuration folder; `-data` names another folder.

| Package | Does |
| --- | --- |
| `internal/domain/editor` | Decides what the mouse and keyboard do to the drawing. Knows nothing of windows |
| `internal/domain/editor/editortest` | The table of cases: steps, and what the React app did with them |
| `internal/adapter/primary/ui` | The window: draws the canvas, the toolbar and the menus, and passes on the input |
| `internal/adapter/secondary/dialogs` | The dialogs for opening and saving files |

The cases in `editortest/cases.json` are played twice: on the editor alone, and with a simulated mouse and keyboard on the whole window. Both must give the drawing, selection, zoom and tool that were recorded, and the window the same hint. `XDRAW_SHOTS=<folder> go test -run Look ./internal/adapter/primary/ui` writes pictures of the window.

What is still missing, compared with the React app, is in the [roadmap](../ROADMAP.md).

## Licenses

`licenses` has those of the code that parts of `internal/domain` were ported from.
