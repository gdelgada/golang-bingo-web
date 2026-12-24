# Bingo Master

🎱 A bingo drum simulator for the browser, with shared rooms.

This is the Go version of [deno-bingo-web](https://github.com/gdelgada/deno-bingo-web). The game is complete, but there are no downloads or Docker images yet: for now, build it from the source.

## Development

You need [Go](https://go.dev/dl/) 1.27 or later.

```bash
go run .              # Start the server at http://localhost:8000
go test -race ./...   # Run the tests
go build              # Build a single file with everything included

node --test web/tests/*.test.mjs   # Test the web page (Node.js 22 or later)
```

To see changes to the web page without building again, start the server with `PUBLIC_DIR=web/static go run .`

[.env.example](.env.example) describes the settings.

| Directory | Contents |
| --- | --- |
| `internal/game` | The bingo drum: draws and state |
| `internal/rooms` | Shared rooms over WebSocket, and their limits |
| `internal/server` | Web files, security headers and addresses |
| `internal/config` | Settings |
| `web` | The web page |

The server draws the balls and keeps the games in memory, so run a single instance: restarting it ends every game.

## License

GNU General Public License v3.0. See [LICENSE](LICENSE).
