package args

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/peaberberian/paul-envs/internal/clihelp"
	"github.com/peaberberian/paul-envs/internal/config"
	"github.com/peaberberian/paul-envs/internal/console"
	"github.com/peaberberian/paul-envs/internal/files"
	"github.com/peaberberian/paul-envs/internal/utils"
)

type stringSliceFlag []string

func (s *stringSliceFlag) String() string {
	return strings.Join(*s, ",")
}

func (s *stringSliceFlag) Set(value string) error {
	*s = append(*s, value)
	return nil
}

// ParseAndPrompt parses command-line arguments and prompts for missing configuration
func ParseAndPrompt(args []string, cons *console.Console, filestor *files.FileStore) (config.Config, error) {
	if len(args) == 0 {
		// TODO: Here prompt path to project dir?
		return config.Config{}, errors.New("no project path provided. Use --help for more info")
	}

	projectPath, err := filepath.Abs(args[0])
	if err != nil {
		return config.Config{}, fmt.Errorf("invalid project path: %w", err)
	}

	parsed, noPrompt, err := parseFlags(args[1:], cons)
	if err != nil {
		return config.Config{}, err
	}

	if err := ensureProjectPath(projectPath, noPrompt, cons); err != nil {
		return config.Config{}, err
	}

	// Build initial config
	cfg, err := buildConfig(projectPath, parsed)
	if err != nil {
		return config.Config{}, err
	}

	// Validate project name
	if err := validateProjectName(cfg.ProjectDestPath, filestor, cons); err != nil {
		return config.Config{}, err
	}

	if parsed.seedDotfiles {
		hasTemplate, err := filestor.HasGlobalDotfilesTemplate()
		if err != nil {
			return config.Config{}, err
		}
		if !hasTemplate {
			return config.Config{}, fmt.Errorf("cannot seed dotfiles: global template not found or empty at %s", filestor.GetGlobalDotfilesPath())
		}
		cfg.SeedDotfiles = true
	}

	// Prompt for missing values if interactive
	if !noPrompt {
		if err := promptMissing(cons, &cfg); err != nil {
			return config.Config{}, err
		}
		if !cfg.SeedDotfiles {
			if err := promptDotfilesSeed(cons, filestor, &cfg); err != nil {
				return config.Config{}, err
			}
		}
	} else {
		if err := validateNoPromptConfig(&cfg); err != nil {
			return config.Config{}, err
		}
		enableNodeForPi(cons, &cfg)
	}

	// Final validation for mise requirement
	if !cfg.InstallMise && !noPrompt {
		checkMiseRequirement(cons, &cfg)
	}

	return cfg, nil
}

// parsedFlags holds raw flag values
type parsedFlags struct {
	noPrompt          bool
	seedDotfiles      bool
	name              string
	uid               string
	gid               string
	username          string
	shell             string
	nodeVersion       string
	rustVersion       string
	pythonVersion     string
	goVersion         string
	enableWasm        bool
	enableSsh         bool
	enableSudo        bool
	gitName           string
	gitEmail          string
	noMise            bool
	installNeovim     bool
	installStarship   bool
	installOhMyPosh   bool
	installAtuin      bool
	installZellij     bool
	installJujutsu    bool
	installDelta      bool
	installOpenCode   bool
	installClaudeCode bool
	installCodex      bool
	installPi         bool
	installFirefox    bool
	packages          []string
	ports             []string
	volumes           []string
}

func WriteCreateUsage(cons *console.Console) {
	flagset := newCreateFlagSet(&parsedFlags{}, new(bool), cons)
	flagset.Usage()
}

func parseFlags(args []string, cons *console.Console) (*parsedFlags, bool, error) {
	var noPrompt bool
	p := &parsedFlags{}
	flagset := newCreateFlagSet(p, &noPrompt, cons)

	if err := flagset.Parse(args); err != nil {
		return nil, false, err
	}

	return p, noPrompt, nil
}

func newCreateFlagSet(p *parsedFlags, noPrompt *bool, cons *console.Console) *flag.FlagSet {
	flagset := flag.NewFlagSet("create", flag.ContinueOnError)
	if cons != nil {
		flagset.SetOutput(cons.Writer())
	}

	flagset.BoolVar(noPrompt, "no-prompt", false, "Non-interactive mode")
	flagset.BoolVar(&p.seedDotfiles, "seed-dotfiles", false, "Seed the project dotfiles directory from the global template")
	flagset.StringVar(&p.name, "name", "", "How to name that project. If not specified, the project's directory name will be used instead.")
	flagset.StringVar(&p.uid, "uid", "", "UID to use in the container. Defaults to your host UID on Linux, or \"1000\" on macOS and Windows.")
	flagset.StringVar(&p.gid, "gid", "", "GID to use in the container. Defaults to your host GID on Linux, or \"1000\" on macOS and Windows.")
	flagset.StringVar(&p.username, "username", "", "Username that will be used in the container. \"dev\" when not specified.")
	flagset.StringVar(&p.shell, "shell", "", "Default shell when running the container. Can be \"bash\", \"zsh\" or \"fish\". \"bash\" by default.")
	flagset.StringVar(&p.nodeVersion, "nodejs", "", "Add Node.js and npm to the container.\n\nAccepted values: \"none\" (not installed), \"latest\", or an explicit X.Y.Z version.\n\nDefault: \"none\".")
	flagset.StringVar(&p.rustVersion, "rust", "", "Add Rust and cargo to the container.\n\nAccepted values: \"none\" (not installed), \"latest\", or an explicit X.Y.Z version.\n\nDefault: \"none\".")
	flagset.StringVar(&p.pythonVersion, "python", "", "Add Python to the container.\n\nAccepted values: \"none\" (not installed), \"latest\", or an explicit X.Y.Z version.\n\nDefault: \"none\".")
	flagset.StringVar(&p.goVersion, "go", "", "Add Go to the container.\n\nAccepted values: \"none\" (not installed), \"latest\", or an explicit X.Y.Z version.\n\nDefault: \"none\".")
	flagset.BoolVar(&p.enableWasm, "enable-wasm", false, "Add WASM tools in the container: binaryen, Rust WASM target if Rust is enabled.")
	flagset.BoolVar(&p.enableSsh, "enable-ssh", false, "Enable SSH access to the container, to e.g. allow your host to easily access its files.")
	flagset.BoolVar(&p.enableSudo, "enable-sudo", false, "Install sudo in the container with root password:\"dev\"")
	flagset.StringVar(&p.gitName, "git-name", "", "The git user name to use in the container. Not overwritten by default")
	flagset.StringVar(&p.gitEmail, "git-email", "", "The git e-mail address to use in the container. Not overwritten by default")
	flagset.BoolVar(&p.installNeovim, "neovim", false, "Add the Neovim editor to the container")
	flagset.BoolVar(&p.installStarship, "starship", false, "Add Starship (prompt) to the container")
	flagset.BoolVar(&p.installOhMyPosh, "oh-my-posh", false, "Add Oh My Posh (prompt) to the container")
	flagset.BoolVar(&p.noMise, "no-mise", false, "Prevent installation of \"mise\", which is used to install languages in specific versions")
	flagset.BoolVar(&p.installAtuin, "atuin", false, "Add Atuin (shell history tool) to the container")
	flagset.BoolVar(&p.installZellij, "zellij", false, "Add Zellij (terminal multiplexer) to the container")
	flagset.BoolVar(&p.installJujutsu, "jujutsu", false, "Add Jujutsu (VCS) to the container")
	flagset.BoolVar(&p.installDelta, "delta", false, "Add Delta (diff tool and pager) to the container")
	flagset.BoolVar(&p.installOpenCode, "open-code", false, "Add OpenCode (LLM agentic tool) to the container")
	flagset.BoolVar(&p.installClaudeCode, "claude-code", false, "Add Claude Code (LLM agentic tool) to the container")
	flagset.BoolVar(&p.installCodex, "codex", false, "Add Codex (LLM agentic tool) to the container")
	flagset.BoolVar(&p.installPi, "pi", false, "Add pi (LLM agentic tool) to the container")
	flagset.BoolVar(&p.installFirefox, "firefox", false, "Add Mozilla Firefox (Web browser) to the container")
	flagset.Var((*stringSliceFlag)(&p.packages), "package", "Additional Ubuntu package to install in the container. This option can be repeated for multiple packages")
	flagset.Var((*stringSliceFlag)(&p.ports), "port", "Expose container port. This option can be repeated for exposing multiple ports")
	flagset.Var((*stringSliceFlag)(&p.volumes), "volume", "Mount volume in the container, as HOST:CONT[:ro]. This option can be repeated for mounting multiple volumes")

	flagset.Usage = func() {
		if cons == nil {
			flagset.PrintDefaults()
			return
		}
		cons.WriteLn("Usage: paul-envs create <path> [flags]")
		cons.WriteLn("")
		cons.WriteLn("Create a project configuration for a development container.")
		cons.WriteLn("")
		cons.WriteLn("Just call it with a path and no flag to be guided into its configuration.")
		cons.WriteLn("Alternatively, you can directly configure one without being prompted by setting the right flags directly.")
		cons.WriteLn("")
		cons.WriteLn("Examples:")
		cons.WriteLn("  paul-envs create ~/projects/myapp")
		cons.WriteLn("  paul-envs create ~/projects/myapp --no-prompt --shell bash --nodejs latest --neovim")
		cons.WriteLn("")
		cons.WriteLn("Flags (only if you already know what you want):")
		clihelp.PrintDefaults(cons, flagset)
	}
	return flagset
}

func buildConfig(projectPath string, p *parsedFlags) (config.Config, error) {
	cfg := config.New("dev", config.ShellBash)
	cfg.ProjectHostPath = projectPath

	// Set values from flags with validation
	if p.uid != "" {
		if err := utils.ValidateUIDGID(p.uid); err != nil {
			return config.Config{}, fmt.Errorf("invalid UID '%s': %w", p.uid, err)
		}
		cfg.UID = p.uid
	}
	if p.gid != "" {
		if err := utils.ValidateUIDGID(p.gid); err != nil {
			return config.Config{}, fmt.Errorf("invalid GID '%s': %w", p.gid, err)
		}
		cfg.GID = p.gid
	}
	if p.username != "" {
		if err := utils.ValidateUsername(p.username); err != nil {
			return config.Config{}, fmt.Errorf("invalid username '%s': %w", p.gid, err)
		}
		cfg.Username = p.username
	}
	if p.shell != "" {
		shell, err := parseShell(p.shell)
		if err != nil {
			return config.Config{}, fmt.Errorf("invalid shell '%s': %w", p.gid, err)
		}
		cfg.Shell = shell
	}

	// Language versions
	if p.nodeVersion != "" {
		if err := utils.ValidateVersionArg(p.nodeVersion); err != nil {
			return config.Config{}, fmt.Errorf("invalid node version '%s': %w", p.nodeVersion, err)
		}
		cfg.InstallNode = p.nodeVersion
	}
	if p.rustVersion != "" {
		if err := utils.ValidateVersionArg(p.rustVersion); err != nil {
			return config.Config{}, fmt.Errorf("invalid rust version '%s': %w", p.rustVersion, err)
		}
		cfg.InstallRust = p.rustVersion
	}
	if p.pythonVersion != "" {
		if err := utils.ValidateVersionArg(p.pythonVersion); err != nil {
			return config.Config{}, fmt.Errorf("invalid python version '%s': %w", p.pythonVersion, err)
		}
		cfg.InstallPython = p.pythonVersion
	}
	if p.goVersion != "" {
		if err := utils.ValidateVersionArg(p.goVersion); err != nil {
			return config.Config{}, fmt.Errorf("invalid go version '%s': %w", p.goVersion, err)
		}
		cfg.InstallGo = p.goVersion
	}

	cfg.EnableWasm = p.enableWasm
	cfg.EnableSsh = p.enableSsh
	cfg.EnableSudo = p.enableSudo

	// Git config
	if p.gitName != "" {
		if err := utils.ValidateGitName(p.gitName); err != nil {
			return config.Config{}, fmt.Errorf("invalid git name '%s': %w", p.gitName, err)
		}
		cfg.GitName = p.gitName
	}
	if p.gitEmail != "" {
		if err := utils.ValidateGitEmail(p.gitEmail); err != nil {
			return config.Config{}, fmt.Errorf("invalid git e-mail '%s': %w", p.gitEmail, err)
		}
		cfg.GitEmail = p.gitEmail
	}

	// Packages
	validPackages, invalidPackages := filterValidPackages(p.packages)
	if len(invalidPackages) > 0 {
		return config.Config{}, fmt.Errorf("invalid package list: %s", strings.Join(invalidPackages, " "))
	}
	cfg.Packages = validPackages

	// Tools
	cfg.InstallNeovim = p.installNeovim
	cfg.InstallStarship = p.installStarship
	cfg.InstallOhMyPosh = p.installOhMyPosh
	cfg.InstallAtuin = p.installAtuin
	cfg.InstallMise = !p.noMise
	cfg.InstallZellij = p.installZellij
	cfg.InstallJujutsu = p.installJujutsu
	cfg.InstallDelta = p.installDelta
	cfg.InstallOpenCode = p.installOpenCode
	cfg.InstallClaudeCode = p.installClaudeCode
	cfg.InstallCodex = p.installCodex
	cfg.InstallPi = p.installPi
	cfg.InstallFirefox = p.installFirefox

	// Project name
	if p.name == "" {
		p.name = filepath.Base(projectPath)
	} else {
		err := utils.ValidateProjectName(p.name)
		if err != nil {
			return config.Config{}, fmt.Errorf("invalid set project name '%s': %w", p.name, err)
		}
	}
	projectName, err := utils.SanitizeProjectName(p.name)
	if err != nil {
		return config.Config{}, fmt.Errorf("did not succeed to sanitize project name '%s': %w", p.name, err)
	}
	cfg.ProjectName = projectName
	cfg.ProjectDestPath = projectName

	// Ports and volumes
	validPorts, invalidPorts := filterValidPorts(p.ports)
	if len(invalidPorts) > 0 {
		return config.Config{}, fmt.Errorf("invalid port list: %s", strings.Join(invalidPorts, " "))
	}
	cfg.Ports = validPorts

	// TODO: sanitization?
	cfg.Volumes = p.volumes

	return cfg, nil
}

func validateProjectName(name string, filestor *files.FileStore, cons *console.Console) error {
	if err := utils.ValidateProjectName(name); err != nil {
		return fmt.Errorf("invalid project name: %w", err)
	}
	if filestor.DoesProjectExist(name) {
		cons.Warn("Project '%s' already exists. You can have multiple configurations for the same project by calling 'create' with the '--name' flag. Hint: Use 'paul-envs list' to see all projects or 'paul-envs remove %s' to delete it", name, name)
		return fmt.Errorf("project %s already exists", name)
	}
	return nil
}

func promptMissing(cons *console.Console, cfg *config.Config) error {
	// Shell
	if cfg.Shell == config.ShellBash {
		cons.WriteLn("")
		if err := promptShell(cons, cfg); err != nil {
			return err
		}
	}

	// Mise (enabled by default)
	if cfg.InstallMise {
		cons.WriteLn("")
		if err := promptMise(cons, cfg); err != nil {
			return err
		}
	}

	// Languages
	cons.WriteLn("")
	if hasAnyLanguage(cfg) {
		if err := confirmLanguageSelection(cons, cfg); err != nil {
			return err
		}
	} else {
		if err := promptLanguages(cons, cfg, cfg.InstallMise); err != nil {
			return err
		}
	}

	// Set more explicit default values for disabled languages
	if cfg.InstallNode == "" {
		cfg.InstallNode = "none"
	}
	if cfg.InstallRust == "" {
		cfg.InstallRust = "none"
	}
	if cfg.InstallPython == "" {
		cfg.InstallPython = "none"
	}
	if cfg.InstallGo == "" {
		cfg.InstallGo = "none"
	}

	// Tools
	cons.WriteLn("")
	if hasAnyDevTool(cfg) {
		if err := confirmDevToolSelection(cons, cfg); err != nil {
			return err
		}
	} else {
		if err := promptTools(cons, cfg); err != nil {
			return err
		}
	}
	if cfg.InstallStarship && cfg.InstallOhMyPosh {
		return fmt.Errorf("Starship and Oh My Posh cannot both be enabled — choose at most one prompt")
	}
	cons.WriteLn("")
	if hasAnyAgenticTool(cfg) {
		if err := confirmAgenticToolSelection(cons, cfg); err != nil {
			return err
		}
	} else {
		if err := promptAgenticTool(cons, cfg); err != nil {
			return err
		}
	}
	enableNodeForPi(cons, cfg)

	// Sudo
	if !cfg.EnableSudo {
		cons.WriteLn("")
		if err := promptSudo(cons, cfg); err != nil {
			return err
		}
	}

	// SSH
	if !cfg.EnableSsh {
		cons.WriteLn("")
		if err := promptSSH(cons, cfg); err != nil {
			return err
		}
	}

	// Packages
	if len(cfg.Packages) == 0 {
		cons.WriteLn("")
		packages, err := promptPackages(cons)
		if err != nil {
			return err
		}
		cfg.Packages = packages
	}

	// Ports
	if len(cfg.Ports) == 0 {
		cons.WriteLn("")
		ports, err := promptPorts(cons)
		if err != nil {
			return err
		}
		cfg.Ports = ports
	}

	// Volumes
	if len(cfg.Volumes) == 0 {
		cons.WriteLn("")
		volumes, err := promptVolumes(cons)
		if err != nil {
			return err
		}
		cfg.Volumes = volumes
	}

	return nil
}

func checkMiseRequirement(cons *console.Console, cfg *config.Config) {
	needsMise := needsExactVersion(cfg.InstallNode) ||
		needsExactVersion(cfg.InstallRust) ||
		needsExactVersion(cfg.InstallPython) ||
		needsExactVersion(cfg.InstallGo)

	if !needsMise {
		return
	}

	cons.WriteLn("")
	cons.Warn("WARNING: You specified exact version(s) for language runtimes, but Mise is not enabled.")
	cons.Warn("Exact versions require Mise to be installed. Without Mise, Ubuntu's default packages will be used instead.")

	choice, err := cons.AskYesNo("Would you like to enable Mise now?", true)
	if err != nil {
		cons.Warn("Error: %v", err)
		return
	}
	if choice {
		cfg.InstallMise = true
		cons.Success("Mise enabled")
	}
}

// Helper functions

func parseShell(s string) (config.Shell, error) {
	switch s {
	case "bash":
		return config.ShellBash, nil
	case "zsh":
		return config.ShellZsh, nil
	case "fish":
		return config.ShellFish, nil
	default:
		return config.ShellBash, fmt.Errorf("invalid shell '%s'. Must be one of: bash, zsh, fish", s)
	}
}

func filterValidPorts(ports []string) ([]uint16, []string) {
	valid := make([]uint16, 0, len(ports))
	invalid := make([]string, 0)
	for _, port := range ports {
		p, err := strconv.Atoi(port)
		if err == nil && utils.ValidatePort(p) == nil {
			valid = append(valid, uint16(p))
		} else {
			invalid = append(invalid, port)
		}
	}
	return valid, invalid
}

func filterValidPackages(packages []string) ([]string, []string) {
	valid := make([]string, 0, len(packages))
	invalid := make([]string, 0)
	for _, p := range packages {
		if utils.IsValidUbuntuPackageName(p) {
			valid = append(valid, p)
		} else {
			invalid = append(invalid, p)
		}
	}
	return valid, invalid
}

func hasAnyLanguage(cfg *config.Config) bool {
	return cfg.InstallNode != "" || cfg.InstallRust != "" ||
		cfg.InstallPython != "" || cfg.InstallGo != "" || cfg.EnableWasm
}

func hasAnyDevTool(cfg *config.Config) bool {
	return cfg.InstallNeovim || cfg.InstallStarship ||
		cfg.InstallOhMyPosh || cfg.InstallAtuin ||
		cfg.InstallZellij || cfg.InstallJujutsu ||
		cfg.InstallDelta || cfg.InstallFirefox
}

func hasAnyAgenticTool(cfg *config.Config) bool {
	return cfg.InstallOpenCode || cfg.InstallClaudeCode || cfg.InstallCodex || cfg.InstallPi
}

func needsExactVersion(version string) bool {
	return version != "" && version != config.VersionNone && version != config.VersionLatest
}

// pi is installed with npm
func enableNodeForPi(cons *console.Console, cfg *config.Config) {
	if !cfg.InstallPi || (cfg.InstallNode != "" && cfg.InstallNode != config.VersionNone) {
		return
	}
	cfg.InstallNode = config.VersionLatest
	cons.WriteLn("")
	cons.Warn("Node.js set to \"latest\" for pi.")
}

func validateNoPromptConfig(cfg *config.Config) error {
	if cfg.InstallNode == "" {
		cfg.InstallNode = config.VersionNone
	}
	if cfg.InstallRust == "" {
		cfg.InstallRust = config.VersionNone
	}
	if cfg.InstallPython == "" {
		cfg.InstallPython = config.VersionNone
	}
	if cfg.InstallGo == "" {
		cfg.InstallGo = config.VersionNone
	}
	if cfg.InstallMise {
		return nil
	}
	if needsExactVersion(cfg.InstallNode) ||
		needsExactVersion(cfg.InstallRust) ||
		needsExactVersion(cfg.InstallPython) ||
		needsExactVersion(cfg.InstallGo) {
		return errors.New("exact language versions require Mise; remove --no-mise or use 'latest'/'none'")
	}
	return nil
}

func promptDotfilesSeed(cons *console.Console, filestor *files.FileStore, cfg *config.Config) error {
	hasTemplate, err := filestor.HasGlobalDotfilesTemplate()
	if err != nil {
		return err
	}
	if !hasTemplate {
		return nil
	}

	cons.WriteLn("")
	choice, err := cons.AskYesNo(
		fmt.Sprintf("A global dotfiles template was found at %s.\nSeed this project's dotfiles/ directory from it?", filestor.GetGlobalDotfilesPath()),
		true,
	)
	if err != nil {
		return fmt.Errorf("unable to prompt for dotfiles template seeding: %w", err)
	}
	cfg.SeedDotfiles = choice
	return nil
}

func confirmLanguageSelection(cons *console.Console, cfg *config.Config) error {
	cons.Info("=== Language Runtimes ===")
	cons.WriteLn("Preselected language runtimes from CLI/config: %s", strings.Join(selectedLanguages(cfg), ", "))
	keep, err := cons.AskYesNo("Keep this language selection and skip the full language chooser?", true)
	if err != nil {
		return fmt.Errorf("unable to confirm language choice: %w", err)
	}
	if keep {
		return nil
	}
	resetLanguages(cfg)
	return promptLanguages(cons, cfg, cfg.InstallMise)
}

func confirmDevToolSelection(cons *console.Console, cfg *config.Config) error {
	cons.Info("=== Development Tools ===")
	cons.WriteLn("Preselected development tools from CLI/config: %s", strings.Join(selectedDevTools(cfg), ", "))
	keep, err := cons.AskYesNo("Keep this tool selection and skip the full tool chooser?", true)
	if err != nil {
		return fmt.Errorf("unable to confirm tool choice: %w", err)
	}
	if keep {
		return nil
	}
	resetDevTools(cfg)
	return promptTools(cons, cfg)
}

func confirmAgenticToolSelection(cons *console.Console, cfg *config.Config) error {
	cons.Info("=== LLM Agent ===")
	cons.WriteLn("Preselected agentic tools from CLI/config: %s", strings.Join(selectedAgenticTools(cfg), ", "))
	keep, err := cons.AskYesNo("Keep this agentic tool selection and skip the full agent chooser?", true)
	if err != nil {
		return fmt.Errorf("unable to confirm agentic tool choice: %w", err)
	}
	if keep {
		return nil
	}
	resetAgenticTools(cfg)
	return promptAgenticTool(cons, cfg)
}

func selectedLanguages(cfg *config.Config) []string {
	selected := make([]string, 0, 5)
	if cfg.InstallNode != "" && cfg.InstallNode != config.VersionNone {
		selected = append(selected, fmt.Sprintf("Node.js (%s)", cfg.InstallNode))
	}
	if cfg.InstallRust != "" && cfg.InstallRust != config.VersionNone {
		selected = append(selected, fmt.Sprintf("Rust (%s)", cfg.InstallRust))
	}
	if cfg.InstallPython != "" && cfg.InstallPython != config.VersionNone {
		selected = append(selected, fmt.Sprintf("Python (%s)", cfg.InstallPython))
	}
	if cfg.InstallGo != "" && cfg.InstallGo != config.VersionNone {
		selected = append(selected, fmt.Sprintf("Go (%s)", cfg.InstallGo))
	}
	if cfg.EnableWasm {
		selected = append(selected, "WebAssembly tools")
	}
	return selected
}

func selectedDevTools(cfg *config.Config) []string {
	selected := make([]string, 0, 8)
	if cfg.InstallNeovim {
		selected = append(selected, "Neovim")
	}
	if cfg.InstallStarship {
		selected = append(selected, "Starship")
	}
	if cfg.InstallOhMyPosh {
		selected = append(selected, "Oh My Posh")
	}
	if cfg.InstallAtuin {
		selected = append(selected, "Atuin")
	}
	if cfg.InstallZellij {
		selected = append(selected, "Zellij")
	}
	if cfg.InstallJujutsu {
		selected = append(selected, "Jujutsu")
	}
	if cfg.InstallDelta {
		selected = append(selected, "Delta")
	}
	if cfg.InstallFirefox {
		selected = append(selected, "Firefox")
	}
	return selected
}

func selectedAgenticTools(cfg *config.Config) []string {
	selected := make([]string, 0, 3)
	if cfg.InstallOpenCode {
		selected = append(selected, "opencode")
	}
	if cfg.InstallClaudeCode {
		selected = append(selected, "Claude Code")
	}
	if cfg.InstallCodex {
		selected = append(selected, "codex")
	}
	if cfg.InstallPi {
		selected = append(selected, "pi")
	}
	return selected
}

func resetLanguages(cfg *config.Config) {
	cfg.InstallNode = ""
	cfg.InstallRust = ""
	cfg.InstallPython = ""
	cfg.InstallGo = ""
	cfg.EnableWasm = false
}

func resetDevTools(cfg *config.Config) {
	cfg.InstallNeovim = false
	cfg.InstallStarship = false
	cfg.InstallOhMyPosh = false
	cfg.InstallAtuin = false
	cfg.InstallZellij = false
	cfg.InstallJujutsu = false
	cfg.InstallDelta = false
	cfg.InstallFirefox = false
}

func resetAgenticTools(cfg *config.Config) {
	cfg.InstallOpenCode = false
	cfg.InstallClaudeCode = false
	cfg.InstallCodex = false
	cfg.InstallPi = false
}

// Prompt functions

// TODO: Return Shell instead of filling Config itself?
func promptShell(cons *console.Console, cfg *config.Config) error {
	for {
		cons.Info("=== Shell Selection ===")
		cons.WriteLn("Select shell:")
		cons.WriteLn("  1) bash (default)")
		cons.WriteLn("  2) zsh")
		cons.WriteLn("  3) fish")

		choice, err := cons.AskString("Choice", "1")
		if err != nil {
			return fmt.Errorf("unable to prompt for shell choice: %w", err)
		}

		switch choice {
		case "1", "bash":
			cfg.Shell = config.ShellBash
			return nil
		case "2", "zsh":
			cfg.Shell = config.ShellZsh
			return nil
		case "3", "fish":
			cfg.Shell = config.ShellFish
			return nil
		default:
			cons.Warn("Unrecognized choice: \"%s\"", choice)
			cons.Warn("Please select an element from the list, or leave empty for the default.")
			cons.WriteLn("")
		}
	}
}

// TODO: Return languages instead through a new type?
func promptLanguages(cons *console.Console, cfg *config.Config, askVersion bool) error {
	for {
		cons.Info("=== Language Runtimes ===")
		cons.WriteLn("Which language runtimes do you need? (space-separated numbers, or Enter to skip)")
		cons.WriteLn("  1) Node.js")
		cons.WriteLn("  2) Rust")
		cons.WriteLn("  3) Python")
		cons.WriteLn("  4) Go")
		cons.WriteLn("  5) WebAssembly tools (Binaryen, Rust WASM target if Rust is enabled)")

		choices, err := cons.AskString("Choice", "none")
		if err != nil {
			return fmt.Errorf("unable to prompt for language choice: %w", err)
		}

		// Track if we successfully processed all choices
		allValid := true
		selectedChoices := strings.FieldsSeq(choices)

		for choice := range selectedChoices {
			switch choice {
			case "1":
				if !askVersion {
					cfg.InstallNode = config.VersionLatest
					break
				}
				ver, err := cons.AskString("Node.js version (latest/none/X.Y.Z)", config.VersionLatest)
				if err != nil {
					return fmt.Errorf("unable to prompt for Node.js version: %w", err)
				}
				if err := utils.ValidateVersionArg(ver); err != nil {
					// TODO: just reask version, not the whole thing
					cons.Warn("Invalid version format: %v", err)
					allValid = false
					break
				}
				cfg.InstallNode = ver
			case "2":
				if !askVersion {
					cfg.InstallRust = config.VersionLatest
					break
				}
				ver, err := cons.AskString("Rust version (latest/none/X.Y.Z)", config.VersionLatest)
				if err != nil {
					return fmt.Errorf("unable to prompt for Rust version: %w", err)
				}
				if err := utils.ValidateVersionArg(ver); err != nil {
					// TODO: just reask version, not the whole thing
					cons.Warn("Invalid version format: %v", err)
					allValid = false
					break
				}
				cfg.InstallRust = ver
			case "3":
				if !askVersion {
					cfg.InstallPython = config.VersionLatest
					break
				}
				ver, err := cons.AskString("Python version (latest/none/X.Y.Z)", config.VersionLatest)
				if err != nil {
					return fmt.Errorf("unable to prompt for Python version: %w", err)
				}
				if err := utils.ValidateVersionArg(ver); err != nil {
					// TODO: just reask version, not the whole thing
					cons.Warn("Invalid version format: %v", err)
					allValid = false
					break
				}
				cfg.InstallPython = ver
			case "4":
				if !askVersion {
					cfg.InstallGo = config.VersionLatest
					break
				}
				ver, err := cons.AskString("Go version (latest/none/X.Y.Z)", config.VersionLatest)
				if err != nil {
					return fmt.Errorf("unable to prompt for Go version: %w", err)
				}
				if err := utils.ValidateVersionArg(ver); err != nil {
					// TODO: just reask version, not the whole thing
					cons.Warn("Invalid version format: %v", err)
					allValid = false
					break
				}
				cfg.InstallGo = ver
			case "5":
				cfg.EnableWasm = true
			case "none":
				return nil
			default:
				cons.Warn("Unrecognized choice: \"%s\"", choice)
				allValid = false
			}
		}

		if !allValid {
			cons.Warn("Please select valid elements from the list, or leave empty no language.")
			cons.WriteLn("")
			// Reset any partial changes
			cfg.InstallNode = ""
			cfg.InstallRust = ""
			cfg.InstallPython = ""
			cfg.InstallGo = ""
			cfg.EnableWasm = false
			continue
		}

		return nil
	}
}

// TODO: Return tools instead through a new type?
func promptTools(cons *console.Console, cfg *config.Config) error {
	for {
		cons.Info("=== Development Tools ===")
		cons.WriteLn("Some dev tools are not pulled from Ubuntu's repositories to get their latest version instead.")
		cons.WriteLn("Which of those tools do you want to install? (space-separated numbers, or Enter to skip all)")
		cons.WriteLn("  1) Neovim (text editor)")
		cons.WriteLn("  2) Starship (prompt)")
		cons.WriteLn("  3) Oh My Posh (prompt)")
		cons.WriteLn("  4) Atuin (shell history)")
		cons.WriteLn("  5) Zellij (terminal multiplexer)")
		cons.WriteLn("  6) Jujutsu (Git-compatible VCS)")
		cons.WriteLn("  7) Delta (Colored pager for Git and other tools)")
		cons.WriteLn("  8) Firefox (web browser)")

		choices, err := cons.AskString("Choice", "none")
		if err != nil {
			return fmt.Errorf("unable to prompt for tools choice: %w", err)
		}

		allValid := true
		selectedChoices := strings.FieldsSeq(choices)

		for choice := range selectedChoices {
			switch choice {
			case "1":
				cfg.InstallNeovim = true
			case "2":
				cfg.InstallStarship = true
			case "3":
				cfg.InstallOhMyPosh = true
			case "4":
				cfg.InstallAtuin = true
			case "5":
				cfg.InstallZellij = true
			case "6":
				cfg.InstallJujutsu = true
			case "7":
				cfg.InstallDelta = true
			case "8":
				cfg.InstallFirefox = true
			case "none":
				return nil
			default:
				cons.Warn("Unrecognized choice: \"%s\"", choice)
				allValid = false
			}
		}

		if cfg.InstallStarship && cfg.InstallOhMyPosh {
			cons.Warn("You selected both starship and Oh My Posh prompts, choose at most only one between the two.")
			allValid = false
		}

		if !allValid {
			cons.Warn("Please select valid elements from the list, or leave empty for no tool.")
			cons.WriteLn("")
			// Reset any partial changes
			cfg.InstallNeovim = false
			cfg.InstallStarship = false
			cfg.InstallOhMyPosh = false
			cfg.InstallAtuin = false
			cfg.InstallZellij = false
			cfg.InstallJujutsu = false
			cfg.InstallDelta = false
			cfg.InstallFirefox = false
			continue
		}

		return nil
	}
}

func promptAgenticTool(cons *console.Console, cfg *config.Config) error {
	for {
		cons.Info("=== LLM Agent ===")
		cons.WriteLn("Which of those LLM agentic TUI do you want to install? (space-separated numbers, or Enter to skip all)")
		cons.WriteLn("  1) opencode")
		cons.WriteLn("  2) Claude Code")
		cons.WriteLn("  3) OpenAI's codex")
		cons.WriteLn("  4) pi")

		choices, err := cons.AskString("Choice", "none")
		if err != nil {
			return fmt.Errorf("unable to prompt for LLM choice: %w", err)
		}

		allValid := true
		selectedChoices := strings.FieldsSeq(choices)

		for choice := range selectedChoices {
			switch choice {
			case "1":
				cfg.InstallOpenCode = true
			case "2":
				cfg.InstallClaudeCode = true
			case "3":
				cfg.InstallCodex = true
			case "4":
				cfg.InstallPi = true
			case "none":
				return nil
			default:
				cons.Warn("Unrecognized choice: \"%s\"", choice)
				allValid = false
			}
		}

		if !allValid {
			cons.Warn("Please select valid elements from the list, or leave empty for no agent.")
			cons.WriteLn("")
			// Reset any partial changes
			cfg.InstallOpenCode = false
			cfg.InstallClaudeCode = false
			cfg.InstallCodex = false
			cfg.InstallPi = false
			continue
		}

		return nil
	}
}

// TODO: Return bool instead of filling Config itself?
func promptMise(cons *console.Console, cfg *config.Config) error {
	cons.Info("=== Installing mise ===")
	val, err := cons.AskYesNo("The containers have `mise` installed by default to obtain the latest language tools.\nIs it OK with you?", true)
	if err != nil {
		return fmt.Errorf("unable to prompt for mise choice: %w", err)
	}
	cfg.InstallMise = val
	if !val {
		cons.WriteLn("")
		cons.Warn("`mise` disabled.\nFalling back to Ubuntu repositories: you won't be able to configure a specific language version.")
	}
	return nil
}

// TODO: Return bool instead of filling Config itself?
func promptSudo(cons *console.Console, cfg *config.Config) error {
	cons.Info("=== Sudo Access ===")
	val, err := cons.AskYesNo("Enable sudo access in container (password:\"dev\")?", false)
	if err != nil {
		return fmt.Errorf("unable to prompt for sudo choice: %w", err)
	}
	cfg.EnableSudo = val
	return nil
}

// TODO: Return string instead of filling Config itself?
func promptSSH(cons *console.Console, cfg *config.Config) error {
	cons.Info("=== SSH Access ===")
	val, err := cons.AskYesNo("Enable ssh access to container?", false)
	if err != nil {
		return fmt.Errorf("unable to prompt for SSH choice: %w", err)
	}
	cfg.EnableSsh = val
	if val {
		sshKeyPath, err := promptSSHKeys(cons)
		if err != nil {
			cons.Warn("Failed to configure SSH key: %v", err)
		} else if sshKeyPath != "" {
			cfg.SshKeyPath = sshKeyPath
		}
	}
	return nil
}

func promptSSHKeys(cons *console.Console) (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("unable to obtain home dir: %w", err)
	}

	pubKeys, err := filepath.Glob(filepath.Join(homeDir, ".ssh", "*.pub"))
	if err != nil || len(pubKeys) == 0 {
		cons.Warn("No SSH public keys found in ~/.ssh/")
		return "", errors.New("no ssh public key found")
	}

	for {
		cons.WriteLn("")
		cons.WriteLn("Select SSH public key to mount:")
		for i, key := range pubKeys {
			cons.WriteLn("  %d) %s", i+1, filepath.Base(key))
		}
		cons.WriteLn("  %d) Custom path", len(pubKeys)+1)
		cons.WriteLn("  %d) Skip (add manually later)", len(pubKeys)+2)

		choice, err := cons.AskString("Choice", "")
		if err != nil {
			return "", fmt.Errorf("unable to prompt for SSH key choice: %w", err)
		}

		choiceNum, err := strconv.Atoi(choice)
		if err != nil {
			cons.Warn("Invalid choice: \"%s\"", choice)
			cons.Warn("Please Enter a valid number.")
			continue
		}

		if choiceNum >= 1 && choiceNum <= len(pubKeys) {
			return pubKeys[choiceNum-1], nil
		} else if choiceNum == len(pubKeys)+1 {
			customKey, err := cons.AskString("Enter path to public key", "")
			if err != nil {
				return "", fmt.Errorf("failed to ask for public key input: %w", err)
			}
			if _, err := os.Stat(customKey); err == nil {
				return customKey, nil
			}
			cons.Warn("File not found: %s", customKey)
		} else if choiceNum == len(pubKeys)+2 {
			return "", nil
		} else {
			cons.Warn("Invalid choice number: \"%s\"", choice)
			cons.Warn("Please Enter a listed number.")
		}
	}
}

func promptPackages(cons *console.Console) ([]string, error) {
	for {
		cons.Info("=== Additional Packages ===")
		cons.WriteLn("The following packages are already installed on top of an Ubuntu:24.04 image:")
		cons.WriteLn("curl git build-essential unzip ripgrep")
		cons.WriteLn("")
		cons.WriteLn("Enter additional Ubuntu packages (space-separated, or Enter to skip):")
		cons.WriteLn("Examples: fzf htop")

		input, err := cons.AskString("Packages", "")
		if err != nil {
			return nil, fmt.Errorf("unable to prompt for packages: %w", err)
		}

		packages := strings.Fields(input)
		validPackages, invalidPackages := filterValidPackages(packages)
		if len(invalidPackages) > 0 {
			cons.Warn("Invalid package names: \"%s\"", strings.Join(invalidPackages, " "))
			cons.Warn("Please input a valid list of space-separated Ubuntu packages.")
			cons.WriteLn("")
			continue
		}
		return validPackages, nil
	}
}

func promptPorts(cons *console.Console) ([]uint16, error) {
	for {
		cons.Info("=== Port Forwarding ===")
		cons.WriteLn("Enter supplementary container ports to expose (space-separated, or Enter to skip):")
		cons.WriteLn("Examples: 3000 5432 8080")

		input, err := cons.AskString("Ports", "")
		if err != nil {
			return nil, fmt.Errorf("unable to prompt for ports: %w", err)
		}

		ports := strings.Fields(input)
		validPorts, invalidPorts := filterValidPorts(ports)
		if len(invalidPorts) > 0 {
			cons.Warn("Invalid port numbers: \"%s\"", strings.Join(invalidPorts, " "))
			cons.Warn("Please input a valid list of space-separated ports (1-65535).")
			cons.WriteLn("")
			continue
		}
		return validPorts, nil
	}
}

func promptVolumes(cons *console.Console) ([]string, error) {
	cons.Info("=== Credentials & Volumes ===")
	cons.WriteLn("Mount common credentials/configs? (space-separated numbers, or Enter to skip)")
	cons.WriteLn("  1) SSH keys (~/.ssh)")
	cons.WriteLn("  2) Git credentials (~/.git-credentials)")
	cons.WriteLn("  3) AWS credentials (~/.aws)")
	cons.WriteLn("  4) Custom CA certificates (/etc/ssl/certs/custom-ca.crt)")

	choices, err := cons.AskString("Choice", "none")
	if err != nil {
		return nil, fmt.Errorf("unable to prompt for volume choice: %w", err)
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("unable to obtain home dir: %w", err)
	}

	var volumes []string
	for choice := range strings.FieldsSeq(choices) {
		switch choice {
		case "1":
			volumes = append(volumes, fmt.Sprintf("%s/.ssh:/home/${USERNAME}/.ssh:ro", homeDir))
		case "2":
			volumes = append(volumes, fmt.Sprintf("%s/.git-credentials:/home/${USERNAME}/.git-credentials:ro", homeDir))
		case "3":
			volumes = append(volumes, fmt.Sprintf("%s/.aws:/home/${USERNAME}/.aws:ro", homeDir))
		case "4":
			volumes = append(volumes, "/etc/ssl/certs/custom-ca.crt:/usr/local/share/ca-certificates/custom-ca.crt:ro")
		case "none":
			// Skip
		default:
			cons.Warn("Ignoring unrecognized choice: \"%s\"", choice)
		}
	}

	// Custom volumes
	cons.WriteLn("")
	cons.WriteLn("Add custom volumes? (one per line, Enter on empty line to finish)")
	cons.WriteLn("Format: /host/path:/container/path[:ro]")
	for {
		vol, err := cons.AskString("Volume", "")
		if err != nil {
			return nil, fmt.Errorf("failed to ask for volume input: %w", err)
		}
		if vol == "" {
			break
		}
		volumes = append(volumes, vol)
	}

	return volumes, nil
}

func ensureProjectPath(path string, noPrompt bool, console *console.Console) error {
	if _, err := os.Stat(path); os.IsNotExist(err) && !noPrompt {
		console.Warn("Warning: Path %s does not exist", path)
		confirm, err := console.AskYesNo("Create config anyway?", false)
		if err != nil {
			return fmt.Errorf("asking user confirmation failed: %w", err)
		}
		if !confirm {
			return errors.New("project creation aborted by user")
		}
	}
	return nil
}
