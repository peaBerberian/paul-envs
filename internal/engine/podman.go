package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/peaberberian/paul-envs/internal/files"
	"golang.org/x/term"
)

// Implements `ContainerEngine` for Podman.
type PodmanEngine struct{}

func newPodman(ctx context.Context) (*PodmanEngine, error) {
	if _, err := exec.LookPath("podman"); err != nil {
		return nil, fmt.Errorf("podman command not found: %w", err)
	}
	return &PodmanEngine{}, nil
}

func (c *PodmanEngine) BuildImage(ctx context.Context, project files.ProjectEntry, options BuildOptions) error {
	buildCfg, err := loadBuildConfig(project)
	if err != nil {
		return err
	}

	cmdArgs := podmanBuildArgs(project, buildCfg.Args, options)
	cmd := exec.CommandContext(ctx, "podman", cmdArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return pErr
		}
		return fmt.Errorf("build failed: %w", err)
	}
	return nil
}

func podmanBuildArgs(project files.ProjectEntry, buildArgs map[string]string, options BuildOptions) []string {
	cmdArgs := []string{"build"}
	if options.NoCache {
		cmdArgs = append(cmdArgs, "--no-cache")
	}
	cmdArgs = append(cmdArgs,
		"--file", projectDockerfilePath(project),
		"--tag", projectImageName(project.ProjectName),
	)

	keys := make([]string, 0, len(buildArgs))
	for key := range buildArgs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		// Safe without extra escaping: exec.Command passes this as a single argv
		// element, and directive names are validated earlier at parsing time
		cmdArgs = append(cmdArgs, "--build-arg", fmt.Sprintf("%s=%s", key, buildArgs[key]))
	}
	cmdArgs = append(cmdArgs, projectBaseDataDir(project))
	return cmdArgs
}

func (c *PodmanEngine) RunContainer(ctx context.Context, project files.ProjectEntry, args []string) error {
	buildCfg, err := loadBuildConfig(project)
	if err != nil {
		return err
	}
	runtimeCfg, err := loadRuntimeConfig(project)
	if err != nil {
		return err
	}

	username := buildCfg.Args["USERNAME"]
	projectMount := projectMountTarget(username, project.ProjectName)
	workDir := runtimeCfg.WorkDir
	if workDir == "" {
		workDir = projectMount
	}

	if err := c.ensureVolumesExist(ctx, sharedCacheVolumeName, projectLocalVolumeName(project.ProjectName)); err != nil {
		return err
	}

	cmdArgs := []string{"run"}
	if shouldUsePodmanKeepID() {
		// Podman 6.2+ overrides the image USER with keep-id; the entrypoint needs
		// container root before switching to the development user.
		userNamespace := "keep-id"
		if runtime.GOOS == "darwin" {
			// Map the VM user to the image's development user. Neither identity
			// needs to have the same IDs as the user on the Mac.
			userNamespace += ":uid=" + buildCfg.Args["HOST_UID"] + ",gid=" + buildCfg.Args["HOST_GID"]
		}
		cmdArgs = append(cmdArgs, "--userns="+userNamespace, "--user", "0:0")
	}
	cmdArgs = append(cmdArgs,
		"--rm",
		"--init",
		"--name", projectContainerName(project.ProjectName),
		"--workdir", workDir,
		"--volume", runtimeCfg.ProjectPath+":"+projectMount,
		"--volume", sharedCacheVolumeName+":/home/"+username+"/.container-cache:z",
		"--volume", projectLocalVolumeName(project.ProjectName)+":/home/"+username+"/.container-local",
	)
	if runtimeCfg.DotfilesPath != "" {
		dotfilesPath, err := resolveRuntimePath(project.RuntimeConfigPath, runtimeCfg.DotfilesPath)
		if err != nil {
			return fmt.Errorf("resolve DOTFILES_PATH: %w", err)
		}
		cmdArgs = append(cmdArgs, "--volume", dotfilesPath+":/paul-env/dotfiles:ro")
	}
	if runtimeCfg.GitName != "" {
		cmdArgs = append(cmdArgs, "--env", "GIT_AUTHOR_NAME="+runtimeCfg.GitName)
	}
	if runtimeCfg.GitEmail != "" {
		cmdArgs = append(cmdArgs, "--env", "GIT_AUTHOR_EMAIL="+runtimeCfg.GitEmail)
	}

	for _, volume := range runtimeCfg.Volumes {
		cmdArgs = append(cmdArgs, "--volume", volume)
	}
	for _, port := range runtimeCfg.Ports {
		cmdArgs = append(cmdArgs, "--publish", port)
	}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		cmdArgs = append(cmdArgs, "--tty", "--interactive")
		cmdArgs = append(cmdArgs, containerTerminalEnvArgs(os.Getenv("TERM"), os.Getenv("COLORTERM"))...)
	}

	cmdArgs = append(cmdArgs, projectImageName(project.ProjectName))
	cmdArgs = append(cmdArgs, args...)

	cmd := exec.CommandContext(ctx, "podman", cmdArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err = cmd.Run(); err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return pErr
		}
		return fmt.Errorf("run failed: %w", err)
	}
	return nil
}

func (c *PodmanEngine) JoinContainer(ctx context.Context, containerInfo ContainerInfo, args []string) error {
	cmdArgs := []string{"exec"}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		cmdArgs = append(cmdArgs, "-it")
		cmdArgs = append(cmdArgs, containerTerminalEnvArgs(os.Getenv("TERM"), os.Getenv("COLORTERM"))...)
	}
	cmdArgs = append(cmdArgs, containerInfo.ContainerId, "/usr/local/bin/entrypoint.sh")
	cmdArgs = append(cmdArgs, args...)
	cmd := exec.CommandContext(ctx, "podman", cmdArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return pErr
		}
		return fmt.Errorf("join exited: %w", err)
	}
	return nil
}

func (c *PodmanEngine) StopContainer(ctx context.Context, containerInfo ContainerInfo, options StopOptions) error {
	args := []string{"stop"}
	if options.Timeout != nil {
		args = append(args, "--time", strconv.Itoa(*options.Timeout))
	}
	args = append(args, containerInfo.ContainerId)
	cmd := exec.CommandContext(ctx, "podman", args...)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return pErr
		}
		return fmt.Errorf("stop failed: %w", err)
	}
	return nil
}

func (c *PodmanEngine) KillContainer(ctx context.Context, containerInfo ContainerInfo) error {
	cmd := exec.CommandContext(ctx, "podman", "kill", containerInfo.ContainerId)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return pErr
		}
		return fmt.Errorf("kill failed: %w", err)
	}
	return nil
}

func (c *PodmanEngine) HasBeenBuilt(ctx context.Context, projectName string) (bool, error) {
	imageName := projectImageName(projectName)
	cmd := exec.CommandContext(ctx, "podman", "image", "inspect", imageName)
	err := cmd.Run()

	if err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return false, pErr
		}
		if exitErr, ok := err.(*exec.ExitError); ok && (exitErr.ExitCode() == 125 || exitErr.ExitCode() == 1) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (c *PodmanEngine) Info(ctx context.Context) (EngineInfo, error) {
	cmd := exec.CommandContext(ctx, "podman", "--version")
	output, err := cmd.Output()
	if err != nil {
		return EngineInfo{}, fmt.Errorf("failed to obtain podman version: %w", err)
	}
	parsed := strings.TrimSpace(string(output))
	re := regexp.MustCompile(`podman version ([0-9]+\.[0-9]+\.[0-9]+)`)
	matches := re.FindStringSubmatch(parsed)
	if len(matches) > 1 {
		return EngineInfo{Version: matches[1], Name: "podman"}, nil
	}
	return EngineInfo{}, fmt.Errorf("failed to obtain podman version, unknown version format: %s", parsed)
}

func (c *PodmanEngine) CreateVolume(ctx context.Context, name string) error {
	cmd := exec.CommandContext(ctx, "podman", "volume", "create", name)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return pErr
		}
		return fmt.Errorf("failed to create volume %s: %w", name, err)
	}
	return nil
}

func (c *PodmanEngine) GetImageInfo(ctx context.Context, projectName string) (*ImageInfo, error) {
	imageName := "localhost/" + projectImageName(projectName)
	info := &ImageInfo{ImageName: imageName, ProjectName: &projectName}
	cmd := exec.CommandContext(ctx, "podman", "image", "inspect", imageName, "--format", imageInfoFormat)
	output, err := cmd.Output()
	if err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return nil, pErr
		} else if exitErr, ok := err.(*exec.ExitError); ok && (exitErr.ExitCode() == 125 || exitErr.ExitCode() == 1) {
			return info, nil
		}
		return nil, err
	}
	if err := parseImageInfo(output, info); err != nil {
		return info, err
	}
	return info, nil
}

func (c *PodmanEngine) GetStorageUsage(ctx context.Context, projectNames []string) (StorageUsage, error) {
	// Podman's JSON output only contains category totals, and --format cannot
	// be combined with --verbose. Per-volume sizes require the verbose table.
	output, err := storageOutput(ctx, "podman", "system", "df", "--verbose")
	var volumes map[string]*int64
	if err == nil {
		volumes, err = parsePodmanVolumeSizes(string(output))
	}
	return collectStorageUsage(ctx, "podman", projectNames, volumes, err, c.ListContainers)
}

func parsePodmanVolumeSizes(output string) (map[string]*int64, error) {
	sizes := map[string]*int64{}
	inVolumes, sawHeader := false, false
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "Local Volumes space usage:" {
			inVolumes = true
			continue
		}
		if !inVolumes || line == "" {
			continue
		}
		fields := strings.Fields(line)
		if strings.Join(fields, " ") == "VOLUME NAME LINKS SIZE" {
			sawHeader = true
			continue
		}
		if strings.HasPrefix(line, "Build cache usage:") {
			break
		}
		if !sawHeader || len(fields) < 3 {
			return nil, fmt.Errorf("unrecognized volume report")
		}
		sizes[fields[0]] = parseReportedSize(strings.Join(fields[2:], ""))
	}
	if !sawHeader {
		return nil, fmt.Errorf("volume report is missing its table")
	}
	return sizes, nil
}

func (c *PodmanEngine) ListContainers(ctx context.Context) ([]ContainerInfo, error) {
	cmd := exec.CommandContext(ctx, "podman", "ps", "-a", "--format", "{{.ID}}\t{{.Image}}\t{{.Names}}\t{{.State}}")
	output, err := cmd.Output()
	if err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return []ContainerInfo{}, pErr
		}
		return []ContainerInfo{}, fmt.Errorf("failed to list containers: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	result := make([]ContainerInfo, 0, len(lines))
	for _, s := range lines {
		if s == "" {
			continue
		}
		parts := strings.SplitN(s, "\t", 4)
		id := parts[0]
		var image *string
		var name *string
		var projectName *string
		var state string

		if len(parts) > 1 && parts[1] != "" {
			image = &parts[1]
		}
		if len(parts) > 2 && parts[2] != "" {
			name = &parts[2]
		}
		if len(parts) > 3 {
			state = parts[3]
		}

		if image != nil {
			projectName = projectNameFromImage(*image)
		}
		if projectName == nil && name != nil {
			projectName = projectNameFromContainerName(*name)
		}
		if projectName == nil {
			continue
		}

		result = append(result, ContainerInfo{
			ProjectName:   projectName,
			ContainerName: name,
			ContainerId:   id,
			ImageName:     image,
			State:         state,
		})
	}
	return result, nil
}

func (c *PodmanEngine) RemoveContainer(ctx context.Context, container ContainerInfo) error {
	cmd := exec.CommandContext(ctx, "podman", "rm", "-f", container.ContainerId)
	if err := cmd.Run(); err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return pErr
		}
		return err
	}
	return nil
}

func (c *PodmanEngine) checkPermissions(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "podman", "ps")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if mErr := c.diagnoseMachine(ctx); mErr != nil {
			return mErr
		}
		stderrStr := stderr.String()
		if strings.Contains(stderrStr, "permission denied") ||
			strings.Contains(stderrStr, "access denied") {
			return errors.New("permission denied. Please check Podman permissions")
		}
		return fmt.Errorf("failed to connect to Podman: %w\n%s", err, stderrStr)
	}
	return nil
}

func (c *PodmanEngine) ListVolumes(ctx context.Context) ([]VolumeInfo, error) {
	cmd := exec.CommandContext(ctx, "podman", "volume", "ls", "--format", "{{.Name}}")
	output, err := cmd.Output()
	if err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return []VolumeInfo{}, pErr
		}
		return []VolumeInfo{}, fmt.Errorf("failed to list volumes: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	result := make([]VolumeInfo, 0, len(lines))
	for _, volumeName := range lines {
		if volumeName == "" || !isPaulEnvVolume(volumeName) {
			continue
		}
		result = append(result, VolumeInfo{
			VolumeId:   volumeName,
			VolumeName: volumeName,
		})
	}
	return result, nil
}

func (c *PodmanEngine) RemoveVolume(ctx context.Context, volume VolumeInfo) error {
	cmd := exec.CommandContext(ctx, "podman", "volume", "rm", volume.VolumeName)
	if err := cmd.Run(); err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return pErr
		}
		return fmt.Errorf("failed to remove volume %s: %w", volume.VolumeName, err)
	}
	return nil
}

func (c *PodmanEngine) ListNetworks(ctx context.Context) ([]NetworkInfo, error) {
	cmd := exec.CommandContext(ctx, "podman", "network", "ls", "--format", "{{.ID}}\t{{.Name}}")
	output, err := cmd.Output()
	if err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return []NetworkInfo{}, pErr
		}
		return []NetworkInfo{}, fmt.Errorf("failed to list networks: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	result := make([]NetworkInfo, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) < 2 {
			continue
		}
		projectName := projectNameFromContainerName(parts[1])
		if projectName == nil {
			continue
		}
		result = append(result, NetworkInfo{
			NetworkId:   parts[0],
			NetworkName: parts[1],
			ProjectName: projectName,
		})
	}
	return result, nil
}

func (c *PodmanEngine) RemoveNetwork(ctx context.Context, network NetworkInfo) error {
	cmd := exec.CommandContext(ctx, "podman", "network", "rm", network.NetworkId)
	if err := cmd.Run(); err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return pErr
		}
		return fmt.Errorf("failed to remove network %s: %w", network.NetworkName, err)
	}
	return nil
}

func (c *PodmanEngine) PruneBuildCache(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "podman", "image", "prune", "-f", "--filter", "label=paulenv=true")
	if err := cmd.Run(); err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return pErr
		}
		return fmt.Errorf("failed to prune build cache: %w", err)
	}
	return nil
}

func (c *PodmanEngine) SupportsBuildCachePrune() bool {
	return false
}

func (c *PodmanEngine) ListImages(ctx context.Context) ([]ImageInfo, error) {
	cmd := exec.CommandContext(ctx, "podman", "images", "--format", "{{.Repository}}:{{.Tag}}\t{{.CreatedAt}}")
	output, err := cmd.Output()
	if err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return []ImageInfo{}, pErr
		}
		return []ImageInfo{}, fmt.Errorf("failed to list images: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	result := make([]ImageInfo, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		imageName := parts[0]
		projectName := projectNameFromImage(imageName)
		if projectName == nil {
			continue
		}

		var builtAt *time.Time
		if len(parts) > 1 {
			builtAt = parseCreatedAt(parts[1])
		}

		result = append(result, ImageInfo{
			ImageName:   imageName,
			ProjectName: projectName,
			BuiltAt:     builtAt,
		})
	}
	return result, nil
}

func (c *PodmanEngine) RemoveImage(ctx context.Context, image ImageInfo) error {
	cmd := exec.CommandContext(ctx, "podman", "rmi", "-f", image.ImageName)
	if err := cmd.Run(); err != nil {
		if pErr := c.checkPermissions(ctx); pErr != nil {
			return pErr
		}
		return fmt.Errorf("failed to remove image %s: %w", image.ImageName, err)
	}
	return nil
}

func (c *PodmanEngine) ensureVolumesExist(ctx context.Context, names ...string) error {
	volumes, err := c.ListVolumes(ctx)
	if err != nil {
		return fmt.Errorf("failed to list created volumes: %w", err)
	}

	existing := make([]string, 0, len(volumes))
	for _, volume := range volumes {
		existing = append(existing, volume.VolumeName)
	}

	for _, name := range names {
		if slices.Contains(existing, name) {
			continue
		}
		if err := c.CreateVolume(ctx, name); err != nil {
			return err
		}
	}
	return nil
}

func projectNameFromImage(imageName string) *string {
	for _, prefix := range []string{"paulenv:", "localhost/paulenv:"} {
		if strings.HasPrefix(imageName, prefix) && len(imageName) > len(prefix) {
			projectName := imageName[len(prefix):]
			return &projectName
		}
	}
	return nil
}

func isPaulEnvVolume(volumeName string) bool {
	return volumeName == sharedCacheVolumeName ||
		(strings.HasPrefix(volumeName, "paulenv-") && strings.HasSuffix(volumeName, "-local"))
}

func parseCreatedAt(timeStr string) *time.Time {
	formats := []string{
		"2006-01-02 15:04:05 -0700 MST",
		time.RFC3339,
		time.RFC3339Nano,
	}
	timeStr = strings.TrimSpace(timeStr)
	for _, format := range formats {
		if parsedTime, err := time.Parse(format, timeStr); err == nil {
			return &parsedTime
		}
	}
	fmt.Fprintf(os.Stderr, "Debug: could not parse image creation time %q; rebuild detection may be affected\n", timeStr)
	return nil
}

func shouldUsePodmanKeepID() bool {
	return os.Getenv("CI") != "true" && supportsKeepID()
}

func supportsKeepID() bool {
	if runtime.GOOS != "linux" {
		return true
	}
	data, err := os.ReadFile("/proc/sys/user/max_user_namespaces")
	if err != nil {
		return true
	}
	return strings.TrimSpace(string(data)) != "0"
}

// On macOS and Windows, Podman is a remote client talking to a Linux VM (a
// "Podman machine"). When that VM is not running, every Podman command fails.
//
// To explain that failure we rely on Podman's structured JSON output rather
// than on its error messages:
//   - `podman system connection list --format json` tells us whether the
//     default connection points to a Podman machine (`IsMachine`).
//   - `podman machine list --format json` tells us whether that machine is
//     running (`Running`, `Starting`).
//
// Both commands only read local configuration/state, so they work while the
// machine is stopped. Any unexpected output or failure makes the diagnosis
// stay silent so that the caller falls back to its generic error.
//
// Compatibility (checked against Podman's sources from v4.3 to v6.2):
//   - `IsMachine` is only present in the connection list since Podman v4.3.
//     Before that, it decodes as false and the diagnosis stays silent.
//   - `Name`, `Running`, `Starting` and `Port` are in `podman machine list`
//     since v4.2.
//   - Every machine provider (qemu, applehv, libkrun, hyperv, wsl) names its
//     connections `<name>` and `<name>-root`, with an URI targeting the
//     machine's SSH port.
//   - Before v6.0, `podman machine list` only lists the current provider's
//     machines, so the default connection's machine may be absent from it:
//     we stay silent in that case.
//   - Since v6.0, machines of all providers are listed and may share a name,
//     so, like Podman itself, we also compare the machine's port.

// Subset of a `podman system connection list --format json` entry.
type podmanConnection struct {
	Name      string
	URI       string
	IsMachine bool
	Default   bool
}

// Subset of a `podman machine list --format json` entry.
type podmanMachine struct {
	Name     string
	Port     int
	Running  bool
	Starting bool
}

// Check whether a Podman failure is caused by the Podman machine not running.
// Returns an actionable error if so, `nil` if no such diagnosis can be made.
//
// Only meant to be called after a Podman command already failed.
func (c *PodmanEngine) diagnoseMachine(ctx context.Context) error {
	// These variables make Podman use another connection than the default one,
	// which is the only one we inspect here.
	if os.Getenv("CONTAINER_HOST") != "" || os.Getenv("CONTAINER_CONNECTION") != "" {
		return nil
	}

	connectionsJSON, err := exec.CommandContext(ctx, "podman", "system", "connection", "list", "--format", "json").Output()
	if err != nil {
		return nil
	}
	conn, ok := defaultMachineConnection(connectionsJSON)
	if !ok {
		// Native Podman (e.g. on Linux) or a remote non-machine connection
		return nil
	}

	machinesJSON, err := exec.CommandContext(ctx, "podman", "machine", "list", "--format", "json").Output()
	if err != nil {
		return nil
	}
	return machineStateError(conn, machinesJSON)
}

// Returns the default Podman connection if it targets a Podman machine.
func defaultMachineConnection(connectionsJSON []byte) (podmanConnection, bool) {
	var connections []podmanConnection
	if err := json.Unmarshal(connectionsJSON, &connections); err != nil {
		return podmanConnection{}, false
	}
	for _, conn := range connections {
		if conn.Default {
			return conn, conn.IsMachine
		}
	}
	return podmanConnection{}, false
}

// Returns an actionable error if the machine behind the given connection is
// known not to be running, `nil` otherwise or if it cannot be determined.
func machineStateError(conn podmanConnection, machinesJSON []byte) error {
	uri, err := url.Parse(conn.URI)
	if err != nil || uri.Port() == "" {
		return nil
	}
	var machines []podmanMachine
	if err := json.Unmarshal(machinesJSON, &machines); err != nil {
		return nil
	}
	for _, m := range machines {
		// Podman names a machine's connections `<name>` (rootless) and
		// `<name>-root` (rootful).
		if conn.Name != m.Name && conn.Name != m.Name+"-root" {
			continue
		}
		if uri.Port() != strconv.Itoa(m.Port) {
			// Same name, but another provider's machine
			continue
		}
		switch {
		case m.Running:
			return nil
		case m.Starting:
			return fmt.Errorf("the Podman machine %q is still starting, please retry once it is running", m.Name)
		default:
			return fmt.Errorf("the Podman machine %q is not running.\nStart it with:\n  podman machine start %s", m.Name, m.Name)
		}
	}
	return nil
}
