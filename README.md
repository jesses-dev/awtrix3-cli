# awtrix

CLI for AWTRIX3 smart pixel clocks (Ulanzi TC001). Send notifications, control display, manage apps — all from the command line.

Zero dependencies. Single binary. Just HTTP.

## Install

### Download

Grab the latest release for your platform from [GitHub Releases](https://github.com/jelloeater-agent/awtrix3-cli/releases).

```bash
# Linux amd64
curl -fsSL https://github.com/jelloeater-agent/awtrix3-cli/releases/latest/download/awtrix_linux_amd64.tar.gz | tar xz
chmod +x awtrix
sudo mv awtrix /usr/local/bin/
```

### Build from source

```bash
cd cli
go build -o awtrix .
```

## Usage

```bash
export AWTRIX_HOST="http://192.168.1.100"

# Send a notification
awtrix notify "Build passed!"

# Rich notification
awtrix notify "Deploy v2.1" --color "#00FF00" --icon rocket --duration 10

# Urgent alert
awtrix notify "CRITICAL" --hold --wakeup --sound alarm

# Custom app
awtrix custom status --text "CPU 42%" --repeat 3 --color "#00AAFF"

# Power, brightness, stats
awtrix power on
awtrix brightness 200
awtrix stats
```

## Commands

| Command | Description |
|---------|-------------|
| `notify "text"` | Send a notification |
| `custom <name>` | Create/update a custom app |
| `delete <name>` | Delete a custom app |
| `power <on\|off>` | Turn display on/off |
| `brightness <0-255>` | Set brightness |
| `switch <app>` | Switch to an app |
| `sleep <seconds>` | Deep sleep |
| `reboot` | Reboot clock |
| `dismiss` | Dismiss held notification |
| `indicator <1-3> <color>` | Set indicator LED |
| `moodlight` | Set mood lighting |
| `sound <name>` | Play melody |
| `stats` | Device stats (JSON) |
| `settings` | Current settings (JSON) |
| `info` | Show config |

Run `awtrix help` for full flag reference.

## Configuration

| Env Var | Description | Default |
|---------|-------------|---------|
| `AWTRIX_HOST` | Clock URL | `http://192.168.1.100` |
| `AWTRIX_USER` | HTTP basic auth user | (none) |
| `AWTRIX_PASS` | HTTP basic auth pass | (none) |

## Agent Skill

The `skill/` directory contains an agent skill for AI coding assistants (Claude Code, OpenCode, Cursor, etc.).

### Install for agent use

```bash
# Copy skill to agent skills directory
cp -r skill/ ~/.agents/skills/awtrix/
```

Or use the install script (auto-downloads binary):

```bash
bash skill/install.sh
```

### What the skill provides

- Full CLI reference with examples
- Environment configuration guide
- Common patterns (CI/CD, deployments, status dashboards)
- Trigger conditions for automatic activation
- Troubleshooting guide

See [skill/SKILL.md](skill/SKILL.md) for the full skill document.

## License

MIT
