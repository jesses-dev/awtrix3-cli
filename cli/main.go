// awtrix — CLI for AWTRIX3 smart pixel clocks (Ulanzi TC001).
// Talks plain HTTP to the clock's /api/* endpoints. No deps.
//
// Config: AWTRIX_HOST env var (default http://192.168.1.100)
//         AWTRIX_USER / AWTRIX_PASS for optional HTTP basic auth.
//
// ponytail: single file, net/http only, no flag library, no color.
//           If you need rich output or shell completions, upgrade then.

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
