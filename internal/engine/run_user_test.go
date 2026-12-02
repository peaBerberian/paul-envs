package engine

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/peaberberian/paul-envs/internal/files"
)

func TestRunContainerEntrypointUser(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake container engine requires /bin/sh")
	}

	tests := []struct {
		name   string
		binary string
		engine ContainerEngine
		ci     string
		keepID bool
		uid    string
		gid    string
	}{
		{name: "podman keep-id", binary: "podman", engine: &PodmanEngine{}, keepID: true},
		{name: "podman explicit IDs", binary: "podman", engine: &PodmanEngine{}, keepID: true, uid: "2000", gid: "3000"},
		{name: "podman CI fallback", binary: "podman", engine: &PodmanEngine{}, ci: "true"},
		{name: "docker image default", binary: "docker", engine: &DockerEngine{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.keepID && !supportsKeepID() {
				t.Skip("user namespaces are disabled")
			}
			dir := t.TempDir()
			argsPath := filepath.Join(dir, "args")
			project := files.ProjectEntry{
				ProjectName:       "demo",
				BuildConfigPath:   filepath.Join(dir, "build.conf"),
				RuntimeConfigPath: filepath.Join(dir, "run.conf"),
			}
			uid, gid := tt.uid, tt.gid
			if uid == "" {
				uid, gid = "1000", "1000"
			}
			for path, content := range map[string]string{
				project.BuildConfigPath:   "VERSION 1.0.0\nHOST_UID " + uid + "\nHOST_GID " + gid + "\nUSERNAME dev\nUSER_SHELL bash\n",
				project.RuntimeConfigPath: "VERSION 1.0.0\nPATH /host/project\n",
			} {
				if err := os.WriteFile(path, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}
			script := `#!/bin/sh
case "$1" in
    volume)
        [ "$2" = ls ] || exit 1
        printf '%s\n' paulenv-shared-cache paulenv-demo-local
        ;;
    run) printf '%s\n' "$@" > "$PAUL_ENVS_TEST_ARGS" ;;
    *) exit 1 ;;
esac
`
			if err := os.WriteFile(filepath.Join(dir, tt.binary), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("PAUL_ENVS_TEST_ARGS", argsPath)
			t.Setenv("CI", tt.ci)

			command := []string{"id", "--user"}
			if err := tt.engine.RunContainer(context.Background(), project, command); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(argsPath)
			if err != nil {
				t.Fatal(err)
			}
			args := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
			imageIndex := slices.Index(args, "paulenv:demo")
			if imageIndex < 0 || !slices.Equal(args[imageIndex+1:], command) {
				t.Fatalf("image or command changed: %q", args)
			}
			options := args[:imageIndex]
			cacheMount := "paulenv-shared-cache:/home/dev/.container-cache"
			if tt.binary == "podman" {
				cacheMount += ":z"
			}
			wantMounts := []string{
				"/host/project:/home/dev/projects/demo",
				cacheMount,
				"paulenv-demo-local:/home/dev/.container-local",
			}
			gotMounts := []string{}
			for i, option := range options {
				if option == "--volume" {
					if i+1 >= len(options) {
						t.Fatalf("missing volume argument: %q", options)
					}
					gotMounts = append(gotMounts, options[i+1])
				}
			}
			if !slices.Equal(gotMounts, wantMounts) {
				t.Fatalf("volume mounts = %q, want %q", gotMounts, wantMounts)
			}
			wantNamespaces := []string{}
			if tt.keepID {
				mode := "--userns=keep-id"
				if runtime.GOOS == "darwin" {
					mode += ":uid=" + uid + ",gid=" + gid
				}
				wantNamespaces = append(wantNamespaces, mode)
			}
			gotNamespaces := []string{}
			for _, option := range options {
				if strings.HasPrefix(option, "--userns=") {
					gotNamespaces = append(gotNamespaces, option)
				}
			}
			if !slices.Equal(gotNamespaces, wantNamespaces) {
				t.Fatalf("namespace options = %q, want %q", gotNamespaces, wantNamespaces)
			}
			userIndex := slices.Index(options, "--user")
			if tt.keepID {
				if userIndex < 0 || userIndex+1 >= len(options) || options[userIndex+1] != "0:0" {
					t.Fatalf("entrypoint must run as container root with keep-id: %q", options)
				}
			} else if userIndex >= 0 {
				t.Fatalf("must preserve the image's default user without keep-id: %q", options)
			}
		})
	}
}
