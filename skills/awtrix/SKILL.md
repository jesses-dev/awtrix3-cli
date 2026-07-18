---
name: awtrix
description: Send notifications to AWTRIX3 smart pixel clocks (Ulanzi TC001) via HTTP. Control display, manage custom apps, play sounds, set indicators, and query device stats — all from the command line. Use when the user mentions "awtrix", "pixel clock", "ulanzi", "send to clock", "notify clock", or "display on clock".
license: MIT
metadata:
  author: jelloeater-agent
  version: "1.0.0"
  homepage: https://github.com/jelloeater-agent/awtrix3-cli
  repository: https://github.com/jelloeater-agent/awtrix3-cli
---

# AWTRIX Skill

Send notifications and control AWTRIX3 smart pixel clocks (Ulanzi TC001) via a lightweight Go CLI. Zero dependencies — just HTTP POST to the clock's API.

**Version:** 1.0.0  
**Last Updated:** 2026-07-16

---

## Prerequisites

### Auto-Install (recommended)

```bash
bash /root/.agents/skills/awtrix/install.sh
```

Downloads the latest release binary from GitHub. Falls back to source build if GitHub is unavailable.

### Manual Install from Release

Download from [GitHub Releases](https://github.com/Blueforcer/awtrix3/releases) — pick your OS/arch tarball, extract, put `awtrix` in your `$PATH`.

### Build from Source

```bash
git clone https://github.com/Blueforcer/awtrix3.git
cd awtrix3/cli
go build -o ~/bin/awtrix .
```

### Verify

```bash
awtrix help
awtrix info
```

---

## Environment Configuration

### Required

| Variable | Description | Example |
|----------|-------------|---------|
| `AWTRIX_HOST` | Clock IP/URL | `http://192.168.1.100` |

### Optional

| Variable | Description | Default |
|----------|-------------|---------|
| `AWTRIX_USER` | HTTP basic auth user | (none) |
| `AWTRIX_PASS` | HTTP basic auth pass | (none) |

### Setup

```bash
export AWTRIX_HOST="http://192.168.1.100"
# Optional auth:
export AWTRIX_USER="admin"
export AWTRIX_PASS="secret"
```

### AGENT BEST PRACTICE: Always Use $AWTRIX_HOST

**Always** reference `$AWTRIX_HOST` instead of hardcoding IPs:

```bash
# ✅ Correct
awtrix notify "Build passed"

# ❌ Wrong — hardcoded
awtrix --host 192.168.1.100 notify "Build passed"
```

---

## Core Commands

### Send a Notification

```bash
awtrix notify "Message text"
```

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `--duration` | 5 | Display time in seconds |
| `--color` | (white) | Text color as `#RRGGBB` |
| `--icon` | (none) | Icon name to display |
| `--sound` | (none) | Sound file from MELODIES/ folder |
| `--hold` | false | Hold until dismissed |
| `--wakeup` | false | Wake display if off |
| `--nostack` | false | Don't stack with other notifications |

**Examples:**

```bash
# Simple notification
awtrix notify "Task complete"

# Rich notification
awtrix notify "Deploy v2.1" --color "#00FF00" --icon rocket --duration 10

# Urgent alert with sound
awtrix notify "CRITICAL: Server down" --color "#FF0000" --sound alarm --hold --wakeup

# Low-priority info
awtrix notify "Backup in progress" --duration 3
```

### Custom App

Create or update a persistent custom app on the display:

```bash
awtrix custom <name> --text "Content" [flags]
```

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `--text` | (none) | Display text |
| `--duration` | 5 | Display time in seconds |
| `--repeat` | -1 | Scroll repeats (-1=infinite) |
| `--color` | (white) | Text color `#RRGGBB` |
| `--background` | (none) | Background color |
| `--icon` | (none) | Icon name |
| `--rainbow` | false | Rainbow text effect |
| `--effect` | (none) | Background effect name |
| `--save` | false | Save to flash memory |

**Examples:**

```bash
# Status display
awtrix custom status --text "CPU 42% | RAM 8GB" --repeat 3 --color "#00AAFF"

# Weather widget
awtrix custom weather --text "Sunny 22C" --icon sun --effect sunrise

# Save app to flash (persists reboot)
awtrix custom greeting --text "Hello!" --save
```

### Power Control

```bash
awtrix power on
awtrix power off
```

### Brightness

```bash
awtrix brightness 200    # 0-255
```

### Navigation

```bash
awtrix switch Time       # Switch to app
awtrix next              # Next app (if multiple in loop)
awtrix prev              # Previous app
```

### Sleep & Reboot

```bash
awtrix sleep 3600        # Sleep 1 hour
awtrix reboot
```

### Indicators

Small colored dots on the display edge:

```bash
awtrix indicator 1 "#FF0000"              # Red dot, upper right
awtrix indicator 2 "#00FF00" --blink 500  # Blinking green
awtrix clear-indicators
```

Indicator positions: 1=upper right, 2=right side, 3=lower right.

### Mood Lighting

```bash
awtrix moodlight --brightness 170 --color "#4488FF" --kelvin 4000
```

### Sound

```bash
awtrix sound alarm                   # Play file from MELODIES/
awtrix rtttl ":d=4,o=5,b=180:..."   # Play RTTTL string
```

### Status Queries

```bash
awtrix stats       # Battery, RAM, uptime (JSON)
awtrix settings    # Current settings (JSON)
awtrix loop        # Apps in rotation (JSON)
awtrix effects     # Available effects (JSON)
awtrix info        # Show config
```

---

## Common Patterns

### CI/CD Notification

```bash
#!/bin/bash
if npm test; then
  awtrix notify "Tests passed" --color "#00FF00" --icon checkmark --duration 5
else
  awtrix notify "Tests FAILED" --color "#FF0000" --sound alarm --hold --wakeup
fi
```

### Agent Task Completion

```bash
# Long-running task finishes
awtrix notify "Agent task done" --color "#00AAFF" --icon robot --duration 8
```

### Status Dashboard

```bash
# Show persistent status (saves to flash)
awtrix custom status \
  --text "API: OK | DB: OK | CPU: 42%" \
  --color "#00FF00" \
  --repeat -1 \
  --save
```

### Deployment Alert

```bash
VERSION=$(git describe --tags --abbrev=0)
awtrix notify "Deployed $VERSION" \
  --color "#FFD700" \
  --icon rocket \
  --sound success \
  --duration 10
```

---

## Troubleshooting

| Issue | Solution |
|-------|----------|
| Connection refused | Check `AWTRIX_HOST` — ensure clock is on and reachable |
| 401 Unauthorized | Set `AWTRIX_USER` and `AWTRIX_PASS` |
| Command not found | Run install script or add `~/bin` to `$PATH` |
| No visible output | Clock display may be off — try `awtrix power on` first |

### Debug

```bash
# Check config
awtrix info

# Test connectivity
awtrix stats

# Verbose HTTP (if needed)
AWTRIX_HOST=http://192.168.1.100 awtrix stats
```

---

## API Reference

All commands map to AWTRIX3 HTTP API endpoints:

| Command | HTTP Method | Endpoint |
|---------|-------------|----------|
| `notify` | POST | `/api/notify` |
| `custom` | POST | `/api/custom` |
| `delete` | POST | `/api/custom/<name>` |
| `power` | POST | `/api/power` |
| `brightness` | POST | `/api/settings` |
| `switch` | POST | `/api/switch` |
| `sleep` | POST | `/api/sleep` |
| `reboot` | POST | `/api/reboot` |
| `dismiss` | POST | `/api/notify/dismiss` |
| `indicator` | POST | `/api/indicator<1-3>` |
| `moodlight` | POST | `/api/moodlight` |
| `sound` | POST | `/api/sound` |
| `rtttl` | POST | `/api/rtttl` |
| `stats` | GET | `/api/stats` |
| `settings` | GET | `/api/settings` |
| `loop` | GET | `/api/loop` |
| `effects` | GET | `/api/effects` |

---

## Integration with Agent Ecosystem

### Trigger Conditions

Use this skill when:
- User says "send a notification to the clock", "notify me on awtrix"
- User mentions "pixel clock", "ulanzi", "awtrix"
- Long-running tasks need visual notification on desk clock
- Deployment/CI events should show on physical display
- User wants to display status info on their pixel clock

### Quick Reference

```bash
# The 3 commands you'll use 90% of the time:
awtrix notify "message"                  # Simple notification
awtrix notify "urgent" --hold --wakeup   # Urgent, stays on screen
awtrix custom name --text "content"      # Persistent display
```

---

## References

- AWTRIX3 API: https://blueforcer.github.io/awtrix3/#/api
- GitHub: https://github.com/Jelloeater/awtrix3-cli
- Original MCP attempt: https://github.com/Jelloeater/ulanzi-mcp

---

**Last Updated:** 2026-07-16  
**License:** MIT
