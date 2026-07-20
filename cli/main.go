// awtrix — CLI for AWTRIX3 smart pixel clocks (Ulanzi TC001).
// Talks plain HTTP to the clock's /api/* endpoints. No deps.
//
// Config: AWTRIX_HOST env var (default http://192.168.1.100)
//         AWTRIX_USER / AWTRIX_PASS for optional HTTP basic auth.
//
// ponytail: single file, net/http only, no flag library, no color.
//           Completions shipped as embedded static strings.

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// ── config ────────────────────────────────────────────────────────────

func host() string {
	h := os.Getenv("AWTRIX_HOST")
	if h == "" {
		h = "http://192.168.1.100"
	}
	return strings.TrimRight(h, "/")
}

func auth() (string, string) {
	return os.Getenv("AWTRIX_USER"), os.Getenv("AWTRIX_PASS")
}

// ── HTTP helpers ──────────────────────────────────────────────────────

func api(method, path string, body any) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(b)
	}

	url := host() + "/api" + path
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if u, p := auth(); u != "" {
		req.SetBasicAuth(u, p)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, url, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return data, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(data))
	}
	return data, nil
}

func post(path string, body any) ([]byte, error) { return api("POST", path, body) }
func get(path string) ([]byte, error)            { return api("GET", path, nil) }

func postJSON(path string, body any) {
	data, err := post(path, body)
	if err != nil {
		die(err)
	}
	printJSON(data)
}

func getJSON(path string) {
	data, err := get(path)
	if err != nil {
		die(err)
	}
	printJSON(data)
}

func printJSON(data []byte) {
	s := string(data)
	if s == "" || s == "null" {
		fmt.Println(`{"ok":true}`)
		return
	}
	// pretty-print if valid JSON
	var out bytes.Buffer
	if json.Compact(&out, data) == nil {
		json.Indent(&out, data, "", "  ")
		fmt.Println(out.String())
	} else {
		fmt.Println(s)
	}
}

func die(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}

func strFlag(name, def string) string {
	for i := 2; i < len(os.Args)-1; i++ {
		if os.Args[i] == "--"+name || os.Args[i] == "-"+name {
			return os.Args[i+1]
		}
	}
	return def
}

func boolFlag(name string) bool {
	for _, a := range os.Args[2:] {
		if a == "--"+name || a == "-"+name {
			return true
		}
	}
	return false
}

func positional(after int) string {
	var parts []string
	for i := after; i < len(os.Args); i++ {
		if strings.HasPrefix(os.Args[i], "-") {
			break
		}
		parts = append(parts, os.Args[i])
	}
	return strings.Join(parts, " ")
}

func requireArgs(n int, msg string) {
	if len(os.Args) < n {
		die(fmt.Errorf("usage: awtrix %s", msg))
	}
}

// ── commands ──────────────────────────────────────────────────────────

func cmdNotify(args []string) {
	requireArgs(3, `notify "message" [--duration 5] [--color "#FF0000"] [--icon icon] [--sound name] [--hold] [--wakeup] [--nostack]`)
	text := args[0]
	if text == "" {
		die(fmt.Errorf("message cannot be empty"))
	}
	body := map[string]any{"text": text}

	if s := strFlag("duration", ""); s != "" {
		body["duration"] = atoi(s)
	}
	if s := strFlag("color", ""); s != "" {
		body["color"] = s
	}
	if s := strFlag("icon", ""); s != "" {
		body["icon"] = s
	}
	if s := strFlag("sound", ""); s != "" {
		body["sound"] = s
	}
	if boolFlag("hold") {
		body["hold"] = true
	}
	if boolFlag("wakeup") {
		body["wakeup"] = true
	}
	if boolFlag("nostack") {
		body["stack"] = false
	}

	postJSON("/notify", body)
}

func cmdCustom(args []string) {
	requireArgs(3, `custom <name> [--text "..."] [--duration 5] [--repeat -1] [--color "#FFF"] [--icon icon] [--rainbow] [--effect name] [--save]`)
	name := args[0]
	if name == "" {
		die(fmt.Errorf("app name cannot be empty"))
	}
	body := map[string]any{"name": name}

	if s := strFlag("text", ""); s != "" {
		body["text"] = s
	}
	if s := strFlag("duration", ""); s != "" {
		body["duration"] = atoi(s)
	}
	if s := strFlag("repeat", ""); s != "" {
		body["repeat"] = atoi(s)
	}
	if s := strFlag("color", ""); s != "" {
		body["color"] = s
	}
	if s := strFlag("background", ""); s != "" {
		body["background"] = s
	}
	if s := strFlag("icon", ""); s != "" {
		body["icon"] = s
	}
	if boolFlag("rainbow") {
		body["rainbow"] = true
	}
	if s := strFlag("effect", ""); s != "" {
		body["effect"] = s
	}
	if boolFlag("save") {
		body["save"] = true
	}

	postJSON("/custom", body)
}

func cmdPower(args []string) {
	requireArgs(2, `power <on|off>`)
	state := strings.ToLower(args[0])
	if state != "on" && state != "off" {
		die(fmt.Errorf("expected 'on' or 'off', got %q", state))
	}
	postJSON("/power", map[string]any{"power": state == "on"})
}

func cmdBrightness(args []string) {
	requireArgs(2, `brightness <0-255>`)
	v := atoi(args[0])
	if v < 0 || v > 255 {
		die(fmt.Errorf("brightness must be 0-255"))
	}
	postJSON("/settings", map[string]any{"BRI": v})
}

func cmdSleep(args []string) {
	requireArgs(2, `sleep <seconds>`)
	postJSON("/sleep", map[string]any{"sleep": atoi(args[0])})
}

func cmdReboot() {
	postJSON("/reboot", nil)
}

func cmdSwitch(args []string) {
	requireArgs(2, `switch <app-name>`)
	postJSON("/switch", map[string]any{"name": args[0]})
}

func cmdDismiss() {
	postJSON("/notify/dismiss", nil)
}

func cmdDelete(args []string) {
	requireArgs(2, `delete <app-name>`)
	postJSON("/custom/"+args[0], nil)
}

func cmdIndicator(args []string) {
	requireArgs(3, `indicator <1-3> <color> [--blink ms] [--fade ms]`)
	id := atoi(args[0])
	if id < 1 || id > 3 {
		die(fmt.Errorf("indicator must be 1, 2, or 3"))
	}
	body := map[string]any{"color": args[1]}
	if s := strFlag("blink", ""); s != "" {
		body["blink"] = atoi(s)
	}
	if s := strFlag("fade", ""); s != "" {
		body["fade"] = atoi(s)
	}
	postJSON(fmt.Sprintf("/indicator%d", id), body)
}

func cmdClearIndicators() {
	for i := 1; i <= 3; i++ {
		post(fmt.Sprintf("/indicator%d", i), map[string]any{"color": "0"})
	}
	fmt.Println(`{"ok":true}`)
}

func cmdMoodlight(args []string) {
	requireArgs(1, `moodlight [--brightness 170] [--color "#FFF"] [--kelvin 4000]`)
	body := map[string]any{}
	if s := strFlag("brightness", ""); s != "" {
		body["brightness"] = atoi(s)
	}
	if s := strFlag("color", ""); s != "" {
		body["color"] = s
	}
	if s := strFlag("kelvin", ""); s != "" {
		body["kelvin"] = atoi(s)
	}
	postJSON("/moodlight", body)
}

func cmdSound(args []string) {
	requireArgs(2, `sound <name>`)
	postJSON("/sound", map[string]any{"sound": args[0]})
}

func cmdRtttl(args []string) {
	requireArgs(2, `rtttl "d=4,o=5,b=180:..."`)
	postJSON("/rtttl", map[string]any{"rtttl": args[0]})
}

func cmdStats()    { getJSON("/stats") }
func cmdSettings() { getJSON("/settings") }
func cmdLoop()     { getJSON("/loop") }
func cmdEffects()  { getJSON("/effects") }

func cmdInfo() {
	fmt.Printf("host:  %s\n", host())
	if u, _ := auth(); u != "" {
		fmt.Printf("auth:  %s\n", u)
	} else {
		fmt.Println("auth:  (none)")
	}
}

func cmdCompletion(args []string) {
	requireArgs(2, `completion <bash|zsh|fish>`)
	shell := strings.ToLower(args[0])

	var script string
	switch shell {
	case "bash":
		script = completionBash
	case "zsh":
		script = completionZsh
	case "fish":
		script = completionFish
	default:
		die(fmt.Errorf("unsupported shell %q — use bash, zsh, or fish", shell))
	}
	fmt.Print(script)
}

// ponytail: static completions embedded in binary, not filesystem reads.
// Upgrade path: cobra.GenBashCompletion() if you ever add cobra.

const completionBash = `# Bash completion for awtrix — source this or drop in /etc/bash_completion.d/
_awtrix() {
    local cur prev commands
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"
    commands="notify custom delete power brightness switch sleep reboot dismiss indicator clear-indicators moodlight sound rtttl stats settings loop effects info help completion"

    if [[ ${cur} == -* ]]; then
        case ${COMP_WORDS[1]} in
            notify)
                COMPREPLY=($(compgen -W "--duration --color --icon --sound --hold --wakeup --nostack" -- "${cur}"))
                ;;
            custom)
                COMPREPLY=($(compgen -W "--text --duration --repeat --color --background --icon --rainbow --effect --save" -- "${cur}"))
                ;;
            indicator)
                COMPREPLY=($(compgen -W "--blink --fade" -- "${cur}"))
                ;;
            moodlight)
                COMPREPLY=($(compgen -W "--brightness --color --kelvin" -- "${cur}"))
                ;;
        esac
    elif [[ ${COMP_CWORD} -eq 1 ]]; then
        COMPREPLY=($(compgen -W "${commands}" -- "${cur}"))
    fi
}
complete -F _awtrix awtrix
`

const completionZsh = `#compdef awtrix
# ZSH completion for awtrix — source this or drop in a dir on $fpath

_awtrix() {
    local -a commands
    commands=(
        'notify:Send a notification'
        'custom:Create/update a custom app'
        'delete:Delete a custom app'
        'power:Turn display on/off'
        'brightness:Set brightness 0-255'
        'switch:Switch to an app'
        'sleep:Deep sleep for N seconds'
        'reboot:Reboot clock'
        'dismiss:Dismiss held notification'
        'indicator:Set indicator LED color'
        'clear-indicators:Clear all indicators'
        'moodlight:Set mood lighting'
        'sound:Play melody from MELODIES/'
        'rtttl:Play RTTTL melody string'
        'stats:Device stats (JSON)'
        'settings:Current settings (JSON)'
        'loop:Apps in rotation (JSON)'
        'effects:Available effects (JSON)'
        'info:Show config'
        'completion:Output shell completion script'
        'help:Show help'
    )

    _arguments -C \
        '1:command:->cmd' \
        '*::arg:->args'

    case $state in
        cmd)
            _describe 'command' commands
            ;;
        args)
            case ${words[1]} in
                notify)
                    _arguments \
                        '--duration[Display time]:seconds' \
                        '--color[Text color]:color' \
                        '--icon[Icon to show]:icon' \
                        '--sound[Play sound]:sound' \
                        '--hold[Hold until dismissed]' \
                        '--wakeup[Wake display if off]' \
                        '--nostack[Don'\''t stack notifications]'
                    ;;
                custom)
                    _arguments \
                        '--text[Display text]:text' \
                        '--duration[Display time]:seconds' \
                        '--repeat[Scroll repeats]:count' \
                        '--color[Text color]:color' \
                        '--background[Background color]:color' \
                        '--icon[Icon to show]:icon' \
                        '--rainbow[Rainbow text]' \
                        '--effect[Background effect]:effect' \
                        '--save[Save to flash]'
                    ;;
                indicator)
                    _arguments \
                        '--blink[Blink interval]:ms' \
                        '--fade[Fade interval]:ms'
                    ;;
                moodlight)
                    _arguments \
                        '--brightness[Brightness]:0-255' \
                        '--color[Color]:color' \
                        '--kelvin[Color temperature]:temp'
                    ;;
            esac
            ;;
    esac
}

_awtrix "$@"
`

const completionFish = `# Fish completion for awtrix — place in ~/.config/fish/completions/
complete -c awtrix -f

# ── commands ──────────────────────────────────────────────────────
complete -c awtrix -n __fish_use_subcommand -a notify     -d 'Send a notification'
complete -c awtrix -n __fish_use_subcommand -a custom     -d 'Create/update a custom app'
complete -c awtrix -n __fish_use_subcommand -a delete     -d 'Delete a custom app'
complete -c awtrix -n __fish_use_subcommand -a power      -d 'Turn display on/off'
complete -c awtrix -n __fish_use_subcommand -a brightness -d 'Set brightness 0-255'
complete -c awtrix -n __fish_use_subcommand -a switch     -d 'Switch to an app'
complete -c awtrix -n __fish_use_subcommand -a sleep      -d 'Deep sleep for N seconds'
complete -c awtrix -n __fish_use_subcommand -a reboot     -d 'Reboot clock'
complete -c awtrix -n __fish_use_subcommand -a dismiss    -d 'Dismiss held notification'
complete -c awtrix -n __fish_use_subcommand -a indicator  -d 'Set indicator LED color'
complete -c awtrix -n __fish_use_subcommand -a clear-indicators -d 'Clear all indicators'
complete -c awtrix -n __fish_use_subcommand -a moodlight  -d 'Set mood lighting'
complete -c awtrix -n __fish_use_subcommand -a sound      -d 'Play melody from MELODIES/'
complete -c awtrix -n __fish_use_subcommand -a rtttl      -d 'Play RTTTL melody string'
complete -c awtrix -n __fish_use_subcommand -a stats      -d 'Device stats (JSON)'
complete -c awtrix -n __fish_use_subcommand -a settings   -d 'Current settings (JSON)'
complete -c awtrix -n __fish_use_subcommand -a loop       -d 'Apps in rotation (JSON)'
complete -c awtrix -n __fish_use_subcommand -a effects    -d 'Available effects (JSON)'
complete -c awtrix -n __fish_use_subcommand -a info       -d 'Show config'
complete -c awtrix -n __fish_use_subcommand -a completion -d 'Output shell completion script'
complete -c awtrix -n __fish_use_subcommand -a help       -d 'Show help'

# ── power values ──────────────────────────────────────────────────
complete -c awtrix -n '__fish_seen_subcommand_from power' -a 'on off'

# ── notify flags ──────────────────────────────────────────────────
complete -c awtrix -n '__fish_seen_subcommand_from notify' -l duration -d 'Display time'
complete -c awtrix -n '__fish_seen_subcommand_from notify' -l color    -d 'Text color'
complete -c awtrix -n '__fish_seen_subcommand_from notify' -l icon     -d 'Icon to show'
complete -c awtrix -n '__fish_seen_subcommand_from notify' -l sound    -d 'Play sound'
complete -c awtrix -n '__fish_seen_subcommand_from notify' -l hold     -d 'Hold until dismissed'
complete -c awtrix -n '__fish_seen_subcommand_from notify' -l wakeup   -d 'Wake display if off'
complete -c awtrix -n '__fish_seen_subcommand_from notify' -l nostack  -d "Don't stack notifications"

# ── custom flags ──────────────────────────────────────────────────
complete -c awtrix -n '__fish_seen_subcommand_from custom' -l text       -d 'Display text'
complete -c awtrix -n '__fish_seen_subcommand_from custom' -l duration   -d 'Display time'
complete -c awtrix -n '__fish_seen_subcommand_from custom' -l repeat     -d 'Scroll repeats'
complete -c awtrix -n '__fish_seen_subcommand_from custom' -l color      -d 'Text color'
complete -c awtrix -n '__fish_seen_subcommand_from custom' -l background -d 'Background color'
complete -c awtrix -n '__fish_seen_subcommand_from custom' -l icon       -d 'Icon to show'
complete -c awtrix -n '__fish_seen_subcommand_from custom' -l rainbow    -d 'Rainbow text'
complete -c awtrix -n '__fish_seen_subcommand_from custom' -l effect     -d 'Background effect'
complete -c awtrix -n '__fish_seen_subcommand_from custom' -l save       -d 'Save to flash'

# ── indicator flags ───────────────────────────────────────────────
complete -c awtrix -n '__fish_seen_subcommand_from indicator' -l blink -d 'Blink interval'
complete -c awtrix -n '__fish_seen_subcommand_from indicator' -l fade  -d 'Fade interval'

# ── moodlight flags ───────────────────────────────────────────────
complete -c awtrix -n '__fish_seen_subcommand_from moodlight' -l brightness -d 'Brightness 0-255'
complete -c awtrix -n '__fish_seen_subcommand_from moodlight' -l color      -d 'Color'
complete -c awtrix -n '__fish_seen_subcommand_from moodlight' -l kelvin     -d 'Color temperature'
`

// ── help ──────────────────────────────────────────────────────────────

func usage() {
	fmt.Print(`awtrix — AWTRIX3 pixel clock CLI

ENVIRONMENT
  AWTRIX_HOST   Clock URL        (default http://192.168.1.100)
  AWTRIX_USER   HTTP basic user  (optional)
  AWTRIX_PASS   HTTP basic pass  (optional)

COMMANDS
  notify   "text" [flags]           Send a notification
  custom   <name> [flags]           Create/update a custom app
  delete   <name>                   Delete a custom app
  power    <on|off>                 Turn display on/off
  brightness <0-255>                Set brightness
  switch   <app>                    Switch to an app
  sleep    <seconds>                Deep sleep
  reboot                             Reboot clock
  dismiss                            Dismiss held notification
  indicator <1-3> <color> [flags]   Set indicator LED
  clear-indicators                   Clear all indicators
  moodlight [flags]                 Set mood lighting
  sound    <name>                   Play melody from MELODIES/
  rtttl    "rtttl string"           Play RTTTL melody
  stats                              Device stats (JSON)
  settings                           Current settings (JSON)
  loop                               Apps in rotation (JSON)
  effects                            Available effects (JSON)
  info                               Show config
  completion <bash|zsh|fish>         Output shell completion script

FLAGS (notify)
  --duration  secs     Display time (default 5)
  --color     #RRGGBB  Text color
  --icon      name     Icon to show
  --sound     name     Play sound
  --hold               Hold until dismissed
  --wakeup             Wake display if off
  --nostack            Don't stack notifications

FLAGS (custom)
  --text      "text"   Display text
  --duration  secs     Display time (default 5)
  --repeat    count    Scroll repeats (-1=infinite)
  --color     #RRGGBB  Text color
  --background color   Background color
  --icon      name     Icon to show
  --rainbow            Rainbow text
  --effect     name    Background effect
  --save               Save to flash

FLAGS (indicator)
  --blink  ms          Blink interval
  --fade   ms          Fade interval

FLAGS (moodlight)
  --brightness 0-255   Brightness
  --color      #RGB    Color
  --kelvin     temp    Color temperature

EXAMPLES
  awtrix notify "Build passed!" --color "#00FF00" --sound success
  awtrix notify "Deploy v2.1" --icon rocket --duration 10
  awtrix custom status --text "CPU 42%" --repeat 3 --color "#00AAFF"
  awtrix power off
  awtrix brightness 100
  awtrix stats
`)
}

// ── main ──────────────────────────────────────────────────────────────

func main() {
	// suppress default HTTP client timeout warnings on slow networks
	http.DefaultClient.Timeout = 10 * time.Second

	if len(os.Args) < 2 {
		usage()
		return
	}

	cmd := strings.ToLower(os.Args[1])
	rest := os.Args[2:]

	switch cmd {
	case "notify":
		cmdNotify(rest)
	case "custom":
		cmdCustom(rest)
	case "delete":
		cmdDelete(rest)
	case "power":
		cmdPower(rest)
	case "brightness":
		cmdBrightness(rest)
	case "switch":
		cmdSwitch(rest)
	case "sleep":
		cmdSleep(rest)
	case "reboot":
		cmdReboot()
	case "dismiss":
		cmdDismiss()
	case "indicator":
		cmdIndicator(rest)
	case "clear-indicators":
		cmdClearIndicators()
	case "moodlight":
		cmdMoodlight(rest)
	case "sound":
		cmdSound(rest)
	case "rtttl":
		cmdRtttl(rest)
	case "stats":
		cmdStats()
	case "settings":
		cmdSettings()
	case "loop":
		cmdLoop()
	case "effects":
		cmdEffects()
	case "info":
		cmdInfo()
	case "completion":
		cmdCompletion(rest)
	case "help", "--help", "-h":
		usage()
	default:
		die(fmt.Errorf("unknown command %q — run 'awtrix help'", cmd))
	}
}

// ── util ──────────────────────────────────────────────────────────────

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
