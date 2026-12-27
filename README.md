<p align="center">
  <img alt="xdraw logo" src=".github/assets/logo.svg" width="96" height="96">
</p>

<h1 align="center">xdraw</h1>

<p align="center">
  An open source whiteboard with a hand-drawn style, as a native desktop app in Go.
</p>

<p align="center">
  <a href="LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-blue.svg"></a>
  <a href="https://gophers.slack.com/archives/C0D17KG5C0G"><img alt="The xdraw channel on Gophers Slack" src="https://img.shields.io/badge/Gophers%20Slack-xdraw-4A154B.svg"></a>
</p>

<p align="center">
  <img alt="The xdraw window in dark mode, with a hand-drawn flowchart from an idea to a finished product, sticky notes and a remark in red" src="docs/app.png" width="1000">
</p>

## Features

- 🎨 **Infinite canvas**: zoom and pan without running out of room.
- ✍️ **Hand-drawn style**: shapes, arrows and text that look sketched, with a choice of fonts.
- ⚒️ **Tools**: rectangle, diamond, ellipse, arrow, line, free-draw, text, sticky notes, frames, images and eraser.
- 🌙 **Dark mode**: for the window and your drawings, always or as your system has it. The command line and an AI can export in dark colors too.
- 🖱️ **Editing**: resize, turn, group, order, label, copy and paste, undo and redo.
- 🖼️ **Files**: opens and saves `.xdraw` files, reads `.excalidraw` ones, and exports SVG and PNG.
- 💾 **Autosave**: your drawing is there when you start it again.
- 🪶 **Go alone**: one program, without a browser or web page inside.

The web app this began as had more, such as live collaboration and AI. The [roadmap](ROADMAP.md) lists what is still missing. Its TypeScript is in the history of this repository.

## Install it

With [Homebrew](https://brew.sh):

```bash
brew install --cask vinaycharlie01/tap/xdraw    # the desktop app, on macOS 13 or newer
brew install vinaycharlie01/tap/xdraw-mcp-go    # the MCP server, on macOS and Linux
```

The app is not notarized by Apple yet, so macOS blocks it the first time. Open it once, then choose "Open Anyway" in System Settings > Privacy & Security.

## Run it from source

It needs [Go](https://go.dev/dl/) 1.27 or newer and, to build with the commands below, [Task](https://taskfile.dev/installation/). On Linux it also needs GTK 4.14 or newer: `libgtk-4-1` on Debian and Ubuntu, `gtk4` on Fedora and Arch.

```bash
git clone https://github.com/vinaycharlie01/xdraw.git
cd xdraw
task app
```

Without Task: `go run ./cmd/xdraw-app`.

`task check` runs all tests and linters. It also needs [golangci-lint](https://golangci-lint.run/docs/welcome/install/). `task` lists the other commands.

## Draw with an AI

`xdraw-mcp-go` is an [MCP](https://modelcontextprotocol.io) server: it lets Claude and other AI apps draw in `.xdraw` files, by the same rules as the desktop app. It is one program in Go, without a window, and has no AI or key of its own. [Install it](#install-it) with Homebrew, or build it in the folder of this repository:

```bash
go build -o bin/ ./cmd/xdraw-mcp-go
```

Then tell the AI app to start it, with the folder for the drawings. Nothing outside of that folder is read or written. With Homebrew, the command is `xdraw-mcp-go`, and `which xdraw-mcp-go` prints its full path, which some apps need.

- Claude Code: `claude mcp add xdraw -- /path/to/bin/xdraw-mcp-go -folder /path/to/drawings`
- Claude Desktop, in `claude_desktop_config.json`, and Cursor, in `.cursor/mcp.json`:

  ```json
  {
    "mcpServers": {
      "xdraw": { "command": "/path/to/bin/xdraw-mcp-go", "args": ["-folder", "/path/to/drawings"] }
    }
  }
  ```

- VS Code, in `.vscode/mcp.json`: the same, but with `servers` instead of `mcpServers`.

Then ask for a drawing, such as "Draw how a user signs in, and save it as a PNG".

| Tool | Does |
| --- | --- |
| `create_drawing`, `open_drawing` | Makes a drawing, or opens one. Of an `.excalidraw` file it makes a copy |
| `create_graph` | Draws boxes and arrows, and places them itself |
| `create_from_mermaid` | Draws a Mermaid flowchart or sequence diagram |
| `add_elements`, `update_elements`, `delete_elements` | Changes shapes, texts, sticky notes, frames, lines and arrows |
| `organize_elements` | Groups, ungroups, duplicates, and moves to the front or back |
| `undo`, `redo` | Takes back what these tools did, while the server runs |
| `describe_drawing` | Lists what is in a drawing |
| `export_svg`, `export_png` | Saves an image, in light or dark colors |

Each change is saved right away. The desktop app doesn't notice that a file changed: open it again there to see the change, and before you save it.

`xdraw export -o picture.png drawing.xdraw` saves a PNG without an AI. A PNG has no emojis, as the fonts of Xdraw have none; an SVG shows those of the system.

## The server

`xdraw-server` stores drawings, share links, rooms, images and shape libraries, and has the server's side of live collaboration and AI. The desktop app doesn't use it yet. `task serve` starts it on http://localhost:3002, and so does Docker, with a database:

```bash
POSTGRES_PASSWORD=<choose one, of letters and digits> docker compose up --build
```

### Settings

For the server. All are optional without Docker.

| Variable | For |
| --- | --- |
| `DATABASE_URL` | Keeps data in an existing PostgreSQL database, such as `postgres://user:password@localhost:5432/xdraw?sslmode=disable`. Otherwise it goes to files in `data` |
| `ANTHROPIC_API_KEY` | Turns on the AI features. Your Anthropic account pays for them |
| `POSTGRES_PASSWORD` | The password of the database that Docker Compose starts. Needed there, and only there |

More about the server, such as approving shape libraries, is in [its README](docs/README.md).

## Architecture

The rules of drawing are in the middle and know nothing of windows, files or networks. Everything else is an adapter around them, so the desktop app, the server and the command line share one core. Adapters may also use the domain directly, which the picture leaves out.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/architecture/overview-dark.png">
  <img alt="Ways in on the left and ways out on the right both depend on the ports of the core; services and ports depend on the domain" src="docs/architecture/overview.png">
</picture>

### The desktop app

The window only passes on input and paints. The editor decides what happens, which is why the same table of recorded cases tests it with and without a window.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/architecture/edit-dark.png">
  <img alt="Input goes from the window to the editor, which changes the elements; these are sketched and painted on the canvas. The drawing is saved to disk by itself" src="docs/architecture/edit.png">
</picture>

### Inside the server

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/architecture/server-dark.png">
  <img alt="Requests go through web or socketio to a service, and from there to the AI, the fonts, a folder or PostgreSQL" src="docs/architecture/server.png">
</picture>

The diagrams were drawn with Xdraw, and so was [the one in the window](docs/app.xdraw) at the top. Open the `.xdraw` files in [docs/architecture](docs/architecture) to change them; `xdraw export -dark` makes the dark pictures. [The backend's README](docs/README.md#architecture) says which package may import which.

## Releasing

GitHub Actions builds every release. Push a tag from `main`:

```bash
git tag v1.2.0
git push origin v1.2.0
```

[The workflow](.github/workflows/release.yml) builds the desktop app and the MCP server, makes the GitHub release, and updates both in the [Homebrew tap](https://github.com/vinaycharlie01/homebrew-tap). It needs the secret `HOMEBREW_TAP_GITHUB_TOKEN`, a token that can write to the tap. A tag such as `v1.2.0-rc.1` makes a prerelease and leaves the tap alone.

## Contributing

Questions and ideas are welcome in [the xdraw channel](https://gophers.slack.com/archives/C0D17KG5C0G) on Gophers Slack. New there? [Get an invite](https://invite.slack.golangbridge.org/) first.

Found a bug or missing something? [Open an issue](https://github.com/vinaycharlie01/xdraw/issues). To send a change, see [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
