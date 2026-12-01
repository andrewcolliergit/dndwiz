# dndwiz

A terminal app that walks you through building a Dungeons & Dragons character, using the 2024 rules. Pick a class, species, background, ability scores, skills, and alignment from guided menus, then export a finished character sheet as a PDF.

Every screen has a `?` help page written for new players, so you don't need to know the rules to use it.

## Features

- **Character creation:** class (including the Fighter's primary ability), species with size and subspecies choices (Draconic Ancestry, Elven Lineage, Gnomish Lineage, Giant Ancestry, Fiendish Legacy), background, alignment, and name.
- **Ability scores** by Point Buy, the class's Standard Array, or rolling 4d6 drop the lowest, either die by die or all at once.
- **Skill selection** from the class's list, skipping skills the background already gives, with each skill's bonus shown.
- **Full rules text** for traits, features, and feats from the D&D 5e API.
- **PDF export** of the character sheet, dated in the sheet and the file name.

## How it fits together

dndwiz is a Go app that uses four small Python microservices over [ZeroMQ](https://zeromq.org). Each one is optional: dndwiz keeps working without it, using its own built-in data where it can.

| Service | Port | What dndwiz uses it for | Without it |
|---|---|---|---|
| [dice-roller-micro](https://github.com/dylanb922/dice-roller-micro) | 5555 | Rolling ability scores | Rolls dice locally |
| [pdf-out](https://github.com/andrewcolliergit/pdf-out) | 5556 | Turning the character sheet into a PDF | Export PDF explains how to start it |
| [dnd-api](https://github.com/andrewcolliergit/dnd-api) | 5557 | Full rules text from the [D&D 5e API](https://www.dnd5eapi.co) | Uses the built-in rules data |
| [timestamp-micro](https://github.com/dylanb922/timestamp-micro) | 5560 | The date on exported PDFs | Uses the computer's clock |

pdf-out and dnd-api default to port 5555 on their own, so they must be started on 5556 and 5557. `run.sh` does this for you.

## Requirements

- [Go](https://go.dev) 1.27 or newer
- Python 3 with [pyzmq](https://pypi.org/project/pyzmq/) (`pip install pyzmq`) for dice-roller-micro, dnd-api, and timestamp-micro
- Python 3.10 or newer for pdf-out, set up in its own virtual environment as its README describes
- An internet connection for dnd-api the first time it fetches each record

## Quick start

1. Clone dndwiz and the four services. Putting them side by side means no extra setup:

   ```
   ~/git/
     dndwiz/
     dice-roller-micro/
     pdf-out/
     dnd-api/
     timestamp-micro/
   ```

2. Set up pdf-out's virtual environment once, from the pdf-out folder:

   ```bash
   python3 -m venv .venv && .venv/bin/pip install -r requirements.txt
   ```

3. From the dndwiz folder, start everything:

   ```bash
   ./run.sh
   ```

`run.sh` starts any service that isn't already running, builds dndwiz as `./dndwiz` and runs it, and stops the services it started when you quit.

To run only the app, without the script:

```bash
go build -o dndwiz . && ./dndwiz
```

The `dndwiz` binary is ignored by git.

## Using run.sh

| Command | What it does |
|---|---|
| `./run.sh` | Start the services, build and run dndwiz, then stop the services it started |
| `./run.sh --keep` | Same, but leave the services running afterwards |
| `./run.sh start` | Start the services only |
| `./run.sh stop` | Stop the services `run.sh` started |
| `./run.sh status` | Show what's running on each port |
| `./run.sh ps` | Show the dndwiz and service processes (same as `./procs.sh`) |
| `./run.sh paths` | Show where each service is expected, and whether it's there |
| `./run.sh watch` | Follow all the service logs in one stream |
| `./run.sh help` | Show this list |

A service that's already running is reused and never stopped by the script.

### Where the services live

By default `run.sh` looks for each service in a folder next to dndwiz. If yours are elsewhere, copy `run.env.example` to `run.env` and set the paths:

```bash
DICE_DIR=~/git/dice-roller-micro
PDF_DIR=~/git/pdf-out
API_DIR=~/git/dnd-api
TIME_DIR=~/git/timestamp-micro
```

`run.env` is ignored by git, so your paths stay local. An environment variable of the same name overrides it for one run, for example `API_DIR=~/other/dnd-api ./run.sh`. Run `./run.sh paths` to check what it will use.

### Processes

dndwiz and each service run as separate processes. To list them, run this in a second terminal:

```bash
./procs.sh
```

```
NAME               PORT       PID    PPID     ELAPSED  COMMAND
dndwiz             -        50538   50383       00:01  ~/git/dndwiz/dndwiz
dice-roller-micro  5555     50397   50383       00:03  python3 -u dice_roller.py
pdf-out            5556     50434   50383       00:03  .venv/bin/python -u server.py --bind tcp://*:5556
dnd-api            5557     50450   50383       00:02  python3 -u dnd_service.py
timestamp-micro    5560     50491   50383       00:02  python3 -u timestamp.py
```

Services are found by the port they listen on, so ones you started yourself show up too. A program that isn't running shows `not running`, and the script then exits with status 1. When `run.sh` started everything, they share its PID as their PPID.

### Logs

Each service started by `run.sh` logs to `.run/` in the dndwiz folder: `dice.log`, `pdf.log`, `api.log`, and `time.log`. To follow them all at once, run this in a second terminal:

```bash
./run.sh watch
```

Each line is tagged with its service. Ctrl+C stops watching but leaves the services running.

### Keeping dnd-api running

dnd-api caches everything it fetches. When it has just started, dndwiz's background fetch of all the rules text takes about a minute. Screens show the built-in text until it arrives. If dnd-api is still running from before (`./run.sh --keep`), the fetch takes well under a second.

## Using dndwiz

| Key | Action |
|---|---|
| ↑ / ↓ | Move |
| Enter or Space | Choose |
| Shift+↑ / Shift+↓ | Scroll long descriptions |
| ? | Help for the current screen |
| Esc | Go back. On the character sheet, open the pause menu |
| Ctrl+C | Quit |

The character sheet is the home screen. Choose an item from its menu to edit that part of your character. The pause menu (Esc on the sheet) has **Export PDF**, which saves the sheet as `<character name>_<date>.pdf`, for example `Vex_11_30_2026.pdf`, in the folder you started dndwiz from. Exporting again on the same day replaces that day's file.

## Settings

dndwiz reads these environment variables. `run.sh` needs none of them with the default ports.

| Variable | Default | Meaning |
|---|---|---|
| `DNDWIZ_DICE_ADDR` | `tcp://127.0.0.1:5555` | dice-roller-micro's address |
| `DNDWIZ_PDF_ADDR` | `tcp://127.0.0.1:5556` | pdf-out's address |
| `DNDWIZ_API_ADDR` | `tcp://127.0.0.1:5557` | dnd-api's address |
| `DNDWIZ_TIME_ADDR` | `tcp://127.0.0.1:5560` | timestamp-micro's address |
| `DNDWIZ_EXPORT_DIR` | the current folder | Where Export PDF saves files |

If you start dnd-api yourself, start it with the 2024 rules on its own port:

```bash
ZMQ_BIND='tcp://*:5557' DND_API_VERSION=2024 python3 dnd_service.py
```

Without `DND_API_VERSION=2024` it serves the 2014 rules, which have no Goliaths, Orcs, or most backgrounds, so dndwiz falls back to its built-in data for them.

## Development

### Tests

```bash
go test ./...
```

The unit tests need no services: they use fakes and small ZeroMQ servers written in Go. Tests against the real services are opt-in. Start the services (`./run.sh start`), then run:

```bash
DNDWIZ_LIVE_DICE=1 go test ./dice -run Live
```

```bash
DNDWIZ_LIVE_PDF=1 go test ./pdfexport -run Live
```

```bash
DNDWIZ_LIVE_API=1 go test ./dndapi ./datacheck -run Live
```

```bash
DNDWIZ_LIVE_TIME=1 go test ./timestamp -run Live
```

### Checking the built-in data

dndwiz's own rules data is the source of truth for the app, and the fallback when dnd-api isn't running. To compare it with the D&D 5e API and list any differences, run this with dnd-api running:

```bash
go run ./cmd/datacheck
```

A few differences are intended, such as the Monk's weapon rules being stated as a rule rather than a list of weapons. Those are listed with their reason and don't count as failures. The command exits with status 1 for unexpected differences.

### Project layout

| Path | Contents |
|---|---|
| `main.go` | Wires up the services and starts the app |
| `character/` | The character and the built-in rules data: classes, species, backgrounds, skills, and so on |
| `tui/` | The interface, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea): screens in `pages/`, popups in `modal/`, the shared menu layout in `shell/` |
| `dice/` | Dice rolling: the dice-roller-micro client, with local dice as the backup |
| `dndapi/` | The dnd-api client and cache |
| `pdfexport/` | The pdf-out client |
| `timestamp/` | The timestamp-micro client, with the local clock as the backup |
| `sheet/` | Renders the character sheet as Markdown for the PDF |
| `datacheck/`, `cmd/datacheck/` | Compares the built-in data with the D&D 5e API |
| `internal/zmqreq/` | The ZeroMQ request code the clients share |
| `run.sh` | Starts the services and the app |
| `procs.sh` | Lists the app and service processes |

## License

[MIT](LICENSE)
