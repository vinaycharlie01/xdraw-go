<p align="center">
  <img alt="xdraw logo" src=".github/assets/logo.svg" width="96" height="96">
</p>

<h1 align="center">xdraw</h1>

<p align="center">
  An open source whiteboard with a hand-drawn style, as a native desktop app in Go.
</p>

<p align="center">
  <a href="LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-blue.svg"></a>
</p>

<p align="center">
  <img alt="The xdraw window with a diagram of its own architecture" src="docs/app.png" width="900">
</p>

## Features

- 🎨 **Infinite canvas**: zoom and pan without running out of room.
- ✍️ **Hand-drawn style**: shapes, arrows and text that look sketched, with a choice of fonts.
- ⚒️ **Tools**: rectangle, diamond, ellipse, arrow, line, free-draw, text, sticky notes, frames, images and eraser.
- 🖱️ **Editing**: resize, turn, group, order, label, copy and paste, undo and redo.
- 🖼️ **Files**: opens and saves `.xdraw` files, reads `.excalidraw` ones, and exports SVG.
- 💾 **Autosave**: your drawing is there when you start it again.
- 🪶 **Go alone**: one program, without a browser or web page inside.

The web app this began as had more, such as live collaboration and AI. The [roadmap](ROADMAP.md) lists what is still missing. Its TypeScript is in the history of this repository.

## Run it

It needs [Go](https://go.dev/dl/) 1.27 or newer and, to build with the commands below, [Task](https://taskfile.dev/installation/). On Linux it also needs GTK 4.14 or newer: `libgtk-4-1` on Debian and Ubuntu, `gtk4` on Fedora and Arch.

```bash
git clone https://github.com/vinaycharlie01/xdraw.git
cd xdraw
task app
```

Without Task: `cd backend && go run ./cmd/xdraw-app`.

`task check` runs all tests and linters. It also needs [golangci-lint](https://golangci-lint.run/docs/welcome/install/). `task` lists the other commands.

## The server

`xdraw-server` stores drawings, share links, rooms, images and shape libraries, and has the server's side of live collaboration and AI. The desktop app doesn't use it yet. `task serve` starts it on http://localhost:3002, and so does Docker, with a database:

```bash
POSTGRES_PASSWORD=<choose one, of letters and digits> docker compose up --build
```

### Settings

For the server. All are optional without Docker.

| Variable | For |
| --- | --- |
| `DATABASE_URL` | Keeps data in an existing PostgreSQL database, such as `postgres://user:password@localhost:5432/xdraw?sslmode=disable`. Otherwise it goes to files in `backend/data` |
| `ANTHROPIC_API_KEY` | Turns on the AI features. Your Anthropic account pays for them |
| `POSTGRES_PASSWORD` | The password of the database that Docker Compose starts. Needed there, and only there |

More about the server, such as approving shape libraries, is in [its README](backend/README.md).

## Architecture

The rules of drawing are in the middle and know nothing of windows, files or networks. Everything else is an adapter around them, so the desktop app, the server and the command line share one core. Adapters may also use the domain directly, which the picture leaves out.

![Ways in on the left and ways out on the right both depend on the ports of the core; services and ports depend on the domain](docs/architecture/overview.png)

### The desktop app

The window only passes on input and paints. The editor decides what happens, which is why the same table of recorded cases tests it with and without a window.

![Input goes from the window to the editor, which changes the elements; these are sketched and painted on the canvas. The drawing is saved to disk by itself](docs/architecture/edit.png)

### Inside the server

![Requests go through web or socketio to a service, and from there to the AI, the fonts, a folder or PostgreSQL](docs/architecture/server.png)

The diagrams were drawn with Xdraw. Open the `.xdraw` files in [docs/architecture](docs/architecture) to change them. [The backend's README](backend/README.md#architecture) says which package may import which.

## Contributing

Found a bug or missing something? [Open an issue](https://github.com/vinaycharlie01/xdraw/issues). To send a change, see [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
<<<<<<< HEAD
=======
# xdraw
# xdraw
>>>>>>> 0def735 (first commit)
