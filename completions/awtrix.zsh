#compdef awtrix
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
