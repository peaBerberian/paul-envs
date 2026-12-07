# Fish completion for paul-envs

# Helper function to get container names from paul-envs ls
function __paul_envs_containers
    paul-envs list --names 2>/dev/null
end

# run stops parsing its own flags at the project name: everything after it is
# the container command. Succeeds while no project name has been given yet.
function __paul_envs_run_before_project
    set -l tokens (commandline -opc)
    set -l skip_value 0
    set -l after_dashdash 0
    for token in $tokens[3..-1]
        if test $after_dashdash -eq 1
            return 1
        end
        if test $skip_value -eq 1
            set skip_value 0
            continue
        end
        switch $token
            case --engine -engine
                set skip_value 1
            case --
                set after_dashdash 1
            case '-*'
            case '*'
                return 1
        end
    end
    return 0
end

# Main commands
complete -c paul-envs -f -n __fish_use_subcommand -a interactive -d 'Start interactive mode'
complete -c paul-envs -f -n __fish_use_subcommand -a create -d 'Create a container configuration'
complete -c paul-envs -f -n __fish_use_subcommand -a list -d 'List all available containers'
complete -c paul-envs -f -n __fish_use_subcommand -a build -d 'Build a container'
complete -c paul-envs -f -n __fish_use_subcommand -a run -d 'Start a container'
complete -c paul-envs -f -n __fish_use_subcommand -a remove -d 'Remove a container'
complete -c paul-envs -f -n __fish_use_subcommand -a help -d 'Show help'
complete -c paul-envs -f -n __fish_use_subcommand -a version -d 'Show version'
complete -c paul-envs -f -n __fish_use_subcommand -a completion -d 'Print shell completion scripts'
complete -c paul-envs -f -n __fish_use_subcommand -a clean -d 'Remove all stored paul-envs data from your computer'
complete -c paul-envs -f -n __fish_use_subcommand -a stop -d 'Gracefully stop project containers'
complete -c paul-envs -f -n __fish_use_subcommand -a kill -d 'Immediately kill project containers'

# Create command options
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l name -d "Specific a container name" -x
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l uid -d 'Host UID' -x
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l gid -d 'Host GID' -x
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l username -d 'Container username' -x
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l shell -d 'User shell' -xa 'bash zsh fish'
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l nodejs -d 'Node.js installation' -x
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l rust -d 'Rust installation' -x
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l python -d 'Python installation' -x
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l go -d 'Go installation' -x
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l git-name -d 'Git author name' -x
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l git-email -d 'Git author email' -x
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l package -d 'Additional Ubuntu package' -x
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l enable-ssh -d "Enable ssh access" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l enable-sudo -d "Enable sudo access (password: \"dev\")" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l neovim -d "Install Neovim" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l starship -d "Install Starship" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l oh-my-posh -d "Install Oh My Posh" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l atuin -d "Install Atuin" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l zellij -d "Install Zellij" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l jujutsu -d "Install Jujutsu" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l delta -d "Install Delta" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l open-code -d "Install opencode" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l claude-code -d "Install Claude Code" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l codex -d "Install OpenAI codex" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l pi -d "Install pi" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l firefox -d "Install Mozilla Firefox" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l no-mise -d "Prevent Mise installation" -f
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l port -d 'Expose port' -x
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l volume -d 'Add volume' -r
complete -c paul-envs -n "__fish_seen_subcommand_from create" -l help -s h -d 'Show help' -f

complete -c paul-envs -n "__fish_seen_subcommand_from list" -l names -d "Only display names" -f
complete -c paul-envs -n "__fish_seen_subcommand_from list" -l help -s h -d 'Show help' -f

complete -c paul-envs -n "__fish_seen_subcommand_from build" -l help -s h -d 'Show help' -f
complete -c paul-envs -n "__fish_seen_subcommand_from build" -l no-cache -d 'Build without using cached layers' -f
complete -c paul-envs -n "__fish_seen_subcommand_from run; and __paul_envs_run_before_project" -l help -s h -d 'Show help' -f
complete -c paul-envs -n "__fish_seen_subcommand_from run; and __paul_envs_run_before_project" -l engine -d 'Container engine' -xa 'docker podman'
complete -c paul-envs -n "__fish_seen_subcommand_from remove" -l help -s h -d 'Show help' -f
complete -c paul-envs -n "__fish_seen_subcommand_from remove" -l no-prompt -d 'Skip confirmation and require a project name' -f
complete -c paul-envs -n "__fish_seen_subcommand_from version" -l help -s h -d 'Show help' -f
complete -c paul-envs -n "__fish_seen_subcommand_from version" -l short -d 'Print only the application version' -f
complete -c paul-envs -n "__fish_seen_subcommand_from completion" -l help -s h -d 'Show help' -f
complete -c paul-envs -f -n "__fish_seen_subcommand_from completion" -a 'bash zsh fish'
complete -c paul-envs -n "__fish_seen_subcommand_from interactive" -l help -s h -d 'Show help' -f
complete -c paul-envs -n "__fish_seen_subcommand_from clean" -l help -s h -d 'Show help' -f
complete -c paul-envs -n "__fish_seen_subcommand_from clean" -l no-prompt -d 'Apply default answers without prompting' -f
complete -c paul-envs -n "__fish_seen_subcommand_from clean" -l engine -d 'Container engine to clean' -xa 'docker podman all'
complete -c paul-envs -n "__fish_seen_subcommand_from clean" -l projects -d 'Only remove stored project configuration files' -f
complete -c paul-envs -n "__fish_seen_subcommand_from clean" -l config -d 'Only remove the global paul-envs configuration' -f
complete -c paul-envs -n "__fish_seen_subcommand_from clean" -l managed-resources -d 'Only remove managed containers, images, volumes, and networks' -f
complete -c paul-envs -n "__fish_seen_subcommand_from clean" -l build-cache -d 'Only prune cached build data associated with paul-envs images' -f
complete -c paul-envs -n "__fish_seen_subcommand_from stop kill" -l help -s h -d 'Show help' -f
complete -c paul-envs -n "__fish_seen_subcommand_from stop kill" -l engine -d 'Container engine' -xa 'docker podman'
complete -c paul-envs -n "__fish_seen_subcommand_from stop" -l timeout -d 'Seconds before forceful termination; -1 waits indefinitely' -x
complete -c paul-envs -f -n "__fish_seen_subcommand_from stop kill" -a '(__paul_envs_containers)'

# Container name completion for build, run, remove
complete -c paul-envs -f -n "__fish_seen_subcommand_from build" -a '(__paul_envs_containers)'
complete -c paul-envs -f -n "__fish_seen_subcommand_from run; and __paul_envs_run_before_project" -a '(__paul_envs_containers)'
complete -c paul-envs -f -n "__fish_seen_subcommand_from run; and not __paul_envs_run_before_project"
complete -c paul-envs -f -n "__fish_seen_subcommand_from remove" -a '(__paul_envs_containers)'
