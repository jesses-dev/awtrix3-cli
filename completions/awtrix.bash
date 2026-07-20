# Bash completion for awtrix — source this or drop in /etc/bash_completion.d/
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
