# Bingo Master

🎱 A bingo drum for the browser, with shared rooms: one person draws the balls and everyone follows the game on their own phone.

This is the Go version of [deno-bingo-web](https://github.com/gdelgada/deno-bingo-web). In Spanish: [guía de despliegue](docs/DESPLIEGUE.md).

## Features

- **Shared rooms.** Players join with a six-character code or by scanning a QR code.
- **Games survive problems.** The server keeps the game: the host can continue after reloading the page, and players reconnect by themselves.
- **Game after game.** After the last ball, everyone keeps seeing the board until the host finishes the game. Everyone still sees it until the host starts another game in the same room: players stay in it, without scanning the QR code again.
- **Player names.** Players can write a name or alias when they join. The host sees everyone who has joined, anonymous or not, and who is offline now.
- **Automatic draws.** The host can have a ball drawn every few seconds, from 3 to 120, and pause at any time. It also pauses while the host is disconnected.
- **Accessible.** The host and each player can turn these on for their own device:
  - read each number aloud, in Spanish (Spain) or English
  - show the last ball as a very large, high-contrast number
  - vibrate with each new ball (not available on iPhone or iPad)
- **10 to 200 balls, three themes, English and Spanish.**
- **A single file.** Nothing to install, and it works without an internet connection.

## Quick start

1. Get the program:
   - **Download** the file for your system from the [latest release](https://github.com/gdelgada/golang-bingo-web/releases/latest) and extract it. There are downloads for Linux and Windows.
   - Or, on any system including macOS, **build it** with [Go](https://go.dev/dl/) 1.27 or later: `go install github.com/gdelgada/golang-bingo-web@latest`
2. Run it and open <http://localhost:8000>.
3. Create a room. Players on the same network scan the QR code.

The downloads are not signed, so Windows may warn you the first time. You can check a download against `checksums.txt`.

### Docker

```bash
PUBLIC_URL=http://192.168.1.50:8000 docker compose up -d
```

This builds the image from a copy of this repository. Use the address of your computer in your network: a container cannot find it out, and the QR code needs it.

The image is also published to Docker Hub as `golang-bingo-web`, with these tags:

| Tag | Contents |
| --- | --- |
| `latest` | The stable version (`main`) |
| `1.2.3`, `1.2` | A released version |
| `develop` | The next version, still being tested |

## Settings

Set them as environment variables or in a `.env` file next to where you run the program ([example](.env.example)).

| Variable | Meaning | Default |
| --- | --- | --- |
| `SERVER_PORT` or `PORT` | Port of the web server | `8000` |
| `PUBLIC_URL` | Address that players open, for the QR code | Worked out by the server |
| `TRUST_PROXY` | `true` if the server is behind a reverse proxy | `false` |
| `PUBLIC_DIR` | Serve the web page from this directory instead of the included one | |

To publish the server on the internet, read the [deployment guide](docs/DESPLIEGUE.md) (in Spanish) first.

## Good to know

- **Games are kept in memory.** Restarting the server ends them, and you can only run one instance.
- **A room waits 10 minutes** for its host to come back, and then closes.
- **There are limits** against abuse, such as 10 rooms and 100 connections per IP address, and 200 players per room. They are in [`limits.go`](internal/rooms/limits.go).

## Development

```bash
go run .                           # Start the server
PUBLIC_DIR=web/static go run .     # Same, but showing changes to the web page
go test -race ./...                # Test the server
node --test web/tests/*.test.mjs   # Test the web page (Node.js 22 or later)
docker compose up --build          # Build and run the Docker image
```

| Directory | Contents |
| --- | --- |
| `internal/game` | The bingo drum: draws and state |
| `internal/rooms` | Shared rooms over WebSocket, and their limits |
| `internal/server` | Web files, security headers and addresses |
| `internal/config` | Settings |
| `web` | The web page: plain HTML, CSS and JavaScript |

### Versions and downloads

Create branches from `develop` and open pull requests to `develop`. Only `develop` is merged into `main`. The [VERSION](VERSION) file holds the version being worked on: change it after each release.

| When | Programs for Linux and Windows | Docker image |
| --- | --- | --- |
| Each commit of a pull request, such as 4f94603 of #3 | `1.0.0-pr.3.4f94603`, for 90 days | |
| Code reaches `develop` | `1.0.0`, for 90 days | `develop` |
| Code reaches `main` | | `main`, `latest` |
| Tag `v1.0.0` on a commit of `main` | `1.0.0`, in a GitHub release that does not expire | `1.0.0`, `1.0` |

Everything is tested first, and nothing is deployed automatically. To get the programs of a pull request or of `develop`, sign in to GitHub, open the run of [Build](https://github.com/gdelgada/golang-bingo-web/actions/workflows/build.yml) and download the artifact at the bottom. `bingo -version` tells which one you are running.

When code reaches `develop`, the programs of the pull requests that are no longer open are deleted.

Publishing the image needs the variable `DOCKERHUB_USERNAME` and the secret `DOCKERHUB_TOKEN` in the settings of the repository.

## License

GNU General Public License v3.0. See [LICENSE](LICENSE) and [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt).
