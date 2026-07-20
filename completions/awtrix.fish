# Fish completion for awtrix — place in ~/.config/fish/completions/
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
