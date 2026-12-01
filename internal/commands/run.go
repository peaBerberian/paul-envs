package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"github.com/peaberberian/paul-envs/internal/console"
	"github.com/peaberberian/paul-envs/internal/engine"
	"github.com/peaberberian/paul-envs/internal/files"
	"github.com/peaberberian/paul-envs/internal/utils"
)

// Stop at the project name so the container command's flags pass through.
func parseRunFlags(flagset *flag.FlagSet, args []string) error {
	return flagset.Parse(args)
}

func Run(ctx context.Context, args []string, filestore *files.FileStore, console *console.Console) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	flagset := newCommandFlagSet("run", console)
	var engineSelection string
	flagset.StringVar(&engineSelection, "engine", "", "Container engine to use: docker or podman. Default: the last build engine for the project, otherwise auto-select.")
	flagset.Usage = func() {
		writeCommandUsage(
			console,
			flagset,
			"paul-envs run [flags] [project-name] [command...]",
			"Run a project container or join the already running one. If no project name is provided, paul-envs asks you to choose one.\nFlags must come before the project name: everything after it is passed to the container command.",
		)
	}
	if err := parseRunFlags(flagset, args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	args = flagset.Args()

	var name string
	var cmdArgs []string

	if len(args) == 0 {
		console.WriteLn("No project name given, listing projects...")
		entries, err := filestore.GetAllProjects()
		if err != nil {
			return fmt.Errorf("could not list all projects: %w", err)
		}
		if len(entries) == 0 {
			console.WriteLn("  (no project found)")
			console.WriteLn("Hint: Create one with 'paul-envs create <path>'")
			return errors.New("no existing project")
		}
		for _, entry := range entries {
			console.WriteLn("")
			console.WriteLn(entry.ProjectName)
			console.WriteLn("  Project path: %s", entry.ProjectPath)
		}
		console.WriteLn("")
		name, err = console.AskString("Enter project name to run", "")
		if err != nil {
			return err
		}
		if name == "" {
			return fmt.Errorf("No project name provided")
		}
	} else {
		name = args[0]
		if len(args) > 1 {
			cmdArgs = args[1:]
		}
	}

	if err := utils.ValidateProjectName(name); err != nil {
		return err
	}
	if !filestore.DoesProjectExist(name) {
		return fmt.Errorf("project '%s' not found\nHint: Use 'paul-envs list' to see available projects", name)
	}
	if err := ensureProjectCompatible(name, filestore, console); err != nil {
		return fmt.Errorf("cannot run project '%s': %w", name, err)
	}

	requestedEngine, err := parseCommandEngineSelection(engineSelection)
	if err != nil {
		return err
	}
	containerEngine, selectedEngine, err := newProjectEngine(ctx, name, requestedEngine, filestore, console)
	if err != nil {
		return err
	}

	project, err := filestore.GetProject(name)
	if err != nil {
		return fmt.Errorf("failed to obtain information on project '%s': %w", name, err)
	}

	builtForRun := false
	needsRebuild, reason, err := runRebuildDecision(ctx, project.ProjectName, filestore, containerEngine)
	if err != nil {
		console.Warn("Cannot check previous build metadata: %s", err)
	} else if needsRebuild {
		console.WriteLn("The '%s' project needs to be re-built: %s", project.ProjectName, reason)
		choice, err := console.AskYesNo("Do you want to build it first?", true)
		if err != nil {
			return err
		}
		if choice {
			if err = Build(ctx, buildArgsForEngine(project.ProjectName, selectedEngine), filestore, console); err != nil {
				return fmt.Errorf("did not succeed to build project: %w", err)
			}
			builtForRun = true
		}
	}

	if !builtForRun {
		hasBeenBuilt, err := containerEngine.HasBeenBuilt(ctx, project.ProjectName)
		if err != nil {
			return fmt.Errorf("failed to get the status of the '%s' project: %w", project.ProjectName, err)
		}
		if !hasBeenBuilt {
			console.WriteLn("The '%s' project has not been built yet", project.ProjectName)
			choice, err := console.AskYesNo("Do you want to build it first?", true)
			if err != nil || !choice {
				return fmt.Errorf("please run 'paul-envs build %s' first", project.ProjectName)
			}
			if err = Build(ctx, buildArgsForEngine(project.ProjectName, selectedEngine), filestore, console); err != nil {
				return fmt.Errorf("did not succeed to build project: %w", err)
			}
		}
	}

	containerList, err := containerEngine.ListContainers(ctx)
	if err != nil {
		console.Warn("Could not list already launched containers: %s", err)
	} else {
		for _, container := range containerList {
			if *container.ProjectName == name {
				console.Info("Container already created, joining it.")
				return containerEngine.JoinContainer(ctx, container, cmdArgs)
			}
		}
	}

	console.Info("Creating \"leader\" container for the project '%s', other 'run' calls will join it.", name)
	err = containerEngine.RunContainer(ctx, project, cmdArgs)
	if err != nil {
		return err
	}
	console.Info("Exiting leader container for that project, those that have joined it will also exit.")
	return nil
}

func runRebuildDecision(
	ctx context.Context,
	projectName string,
	filestore *files.FileStore,
	containerEngine engine.ContainerEngine,
) (bool, files.RebuildReason, error) {
	buildInfo, err := filestore.ReadBuildInfo(projectName)
	if err != nil {
		return false, files.RebuildNotNeeded, err
	}
	if buildInfo == nil {
		return false, files.RebuildNotNeeded, nil
	}

	engineInfo, err := containerEngine.Info(ctx)
	if err != nil {
		return false, files.RebuildNotNeeded, err
	}

	return filestore.NeedsRebuild(projectName, engineInfo.Name, buildInfo)
}
