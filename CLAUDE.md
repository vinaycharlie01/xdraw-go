# CLAUDE.md

Xdraw, in Go alone: no HTML, CSS, TypeScript or JavaScript files. It is hexagonal: dependencies point inwards, and adapters are only wired in the composition roots.

The Go module is in `backend/`: `internal/{domain,port,service,adapter}`, wired in `cmd/*`. Read `backend/README.md` first.

What is still missing is in `ROADMAP.md`. Each task there links to a prompt in `roadmap/`, and `roadmap/README.md` says how a task is done.

| Command | Is |
| --- | --- |
| `cmd/xdraw-app` | The desktop app. The rules are in `internal/domain/editor`, the window in `internal/adapter/primary/ui` |
| `cmd/xdraw-server` | The backend, over HTTP |
| `cmd/xdraw` | The export on the command line |
| `cmd/xdraw-mcp-go` | The MCP server, for AI apps to draw with. The tools are in `internal/adapter/primary/mcp`, what they do in `service.Drawings` |

## Commands

`task` in the root lists all of them.

```bash
task check   # everything a change must pass
task app     # build and start the desktop app
```

## Conventions

- Services (HTTP, sockets, databases, files, dialogs) are used by secondary adapters only.
- What the mouse and keyboard do is decided in `domain/editor`, which knows nothing of windows. `ui` only draws it and passes on the input.
- Go tests are table-driven and use the standard library. What the editor does goes in the table `domain/editor/editortest/cases.json`, which is played on the editor and on the window.
- `testdata/parity.json` and the cases were recorded from the original TypeScript. Don't edit them to make a test pass.
- SQL goes in `queries/*.sql` for sqlc, and table changes in a new migration.
