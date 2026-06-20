# docli

A small command-line tool for managing my DigitalOcean stuff. I built it because
I wanted a convenient way to spin up, list, and check on droplets without
clicking through the web dashboard every time.

## Install

```bash
./build.sh        # builds to bin/docli
```

Move `bin/docli` somewhere on your `PATH` if you want it available everywhere.

## Setup

On first run it creates a config file and prompts for your DigitalOcean API
token. The token is stored locally (see `config.json`) and never committed.

```bash
docli list        # will ask for your token the first time
```

## Commands

| Command  | What it does |
|----------|--------------|
| `create` | Create a new (basic) droplet. |
| `list`   | List all your droplets. Press enter on one to SSH straight into it. |
| `ping`   | Run a health check against all your droplets. |
| `addssh` | Add an SSH key to your config. |
| `setkey` | Reset / replace your stored API token. |

Run `docli <command> --help` for details on any command.
