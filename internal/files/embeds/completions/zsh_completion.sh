#compdef paul-envs

_paulenvs() {
    local -a commands
    commands=(
        'interactive:Start interactive mode'
        'create:Create a container configuration'
        'list:List all available containers'
        'build:Build a container'
        'run:Start a container'
        'remove:Remove a container'
        'help:Show help'
        'version:Show version'
        'completion:Print shell completion scripts'
        'clean:Remove all stored paul-envs data from your computer'
        'stop:Gracefully stop project containers'
        'kill:Immediately kill project containers'
    )

    # Get list of existing containers from paul-envs ls
    local -a containers
    containers=(${(f)"$(paul-envs list --names 2>/dev/null)"})


    _arguments -C \
        '1: :->command' \
        '*: :->args' && return 0

    case $state in
        command)
            _describe 'command' commands
            ;;
        args)
            case ${words[2]} in
                interactive)
                    # No additional arguments
                    ;;
                create)
                    _arguments \
                        '2:project path:_directories' \
                        '(-h --help)'{-h,--help}'[Show help]' \
                        '--name[Specify container name]:name:' \
                        '--uid[Host UID]:uid:($(id -u))' \
                        '--gid[Host GID]:gid:($(id -g))' \
                        '--username[Container username]:username:' \
                        '--shell[User shell]:shell:(bash zsh fish)' \
                        '--nodejs[Node.js installation]:version:' \
                        '--rust[Rust installation]:version:' \
                        '--python[Python installation]:version:' \
                        '--go[Go installation]:version:' \
                        '--git-name[Git author name]:name:' \
                        '--git-email[Git author email]:email:' \
                        '--enable-ssh[Enable ssh access]' \
                        '--enable-sudo[Enable sudo access (password: \"dev\")]' \
                        '--neovim[Install latest Neovim]' \
                        '--starship[Install latest Starship]' \
                        '--oh-my-posh[Install latest Oh My Posh]' \
                        '--atuin[Install latest Atuin]' \
                        '--zellij[Install latest Zellij]' \
                        '--jujutsu[Install latest Jujutsu]' \
                        '--delta[Install latest Delta]' \
                        '--open-code[Install latest opencode]' \
                        '--claude-code[Install latest Claude Code]' \
                        '--codex[Install latest codex (from OpenAI)]' \
                        '--pi[Install latest pi]' \
                        '--firefox[Install Mozilla Firefox]' \
                        '--no-mise[Prevent Mise installation]' \
                        '*--package[Additional package from Ubuntu repo]:package:' \
                        '*--port[Expose port]:port:' \
                        '*--volume[Add volume]:volume:_files'
                    ;;
                list)
                    _arguments \
                        '(-h --help)'{-h,--help}'[Show help]' \
                        '--names[Only display names]' \
                    ;;
                build)
                    _arguments \
                        '(-h --help)'{-h,--help}'[Show help]' \
                        '--no-cache[Build without using cached layers]' \
                        "2:container name:(${containers[*]})"
                    ;;
                run)
                    # run stops parsing its own flags at the project name:
                    # everything after it is the container command.
                    shift words
                    (( CURRENT-- ))
                    _arguments -S -A '-*' \
                        '(-h --help)'{-h,--help}'[Show help]' \
                        '--engine=[Container engine]:engine:(docker podman)' \
                        "1:project name:(${containers[*]})" \
                        '*::command: '
                    ;;
                remove)
                    _arguments \
                        '(-h --help)'{-h,--help}'[Show help]' \
                        '--no-prompt[Skip confirmation and require a project name]' \
                        "2:container name:(${containers[*]})"
                    ;;
                help)
                    # No additional arguments
                    ;;
                version)
                    _arguments \
                        '(-h --help)'{-h,--help}'[Show help]' \
                        '--short[Print only the application version]'
                    ;;
                completion)
                    _arguments \
                        '(-h --help)'{-h,--help}'[Show help]' \
                        "2:shell:(bash zsh fish)"
                    ;;
                clean)
                    _arguments \
                        '(-h --help)'{-h,--help}'[Show help]' \
                        '--no-prompt[Apply default answers without prompting]' \
                        '--projects[Only remove stored project configuration files]' \
                        '--config[Only remove the global paul-envs configuration]' \
                        '--managed-resources[Only remove managed containers, images, volumes, and networks]' \
                        '--build-cache[Only prune cached build data associated with paul-envs images]' \
                        '--engine[Container engine to clean]:engine:(docker podman all)'
                    ;;
                stop)
                    _arguments \
                        '(-h --help)'{-h,--help}'[Show help]' \
                        '--engine[Container engine]:engine:(docker podman)' \
                        '--timeout[Seconds before forceful termination; -1 waits indefinitely]:seconds:' \
                        "2:project name:(${containers[*]})"
                    ;;
                kill)
                    _arguments \
                        '(-h --help)'{-h,--help}'[Show help]' \
                        '--engine[Container engine]:engine:(docker podman)' \
                        "2:project name:(${containers[*]})"
                    ;;
                interactive)
                    _arguments \
                        '(-h --help)'{-h,--help}'[Show help]'
                    ;;
            esac
            ;;
    esac
}

_paulenvs "$@"
