package engine

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Shaped like `podman system connection list --format json` output: embedded
// `Destination` fields are flattened and `IsMachine` is omitted when false.
const connectionsMachineDefault = `[
    {
        "Name": "podman-machine-default",
        "URI": "ssh://core@127.0.0.1:53685/run/user/501/podman/podman.sock",
        "Identity": "/Users/me/.local/share/containers/podman/machine/machine",
        "IsMachine": true,
        "Default": true,
        "ReadWrite": true
    },
    {
        "Name": "podman-machine-default-root",
        "URI": "ssh://root@127.0.0.1:53685/run/podman/podman.sock",
        "Identity": "/Users/me/.local/share/containers/podman/machine/machine",
        "IsMachine": true,
        "Default": false,
        "ReadWrite": true
    }
]`

func TestDefaultMachineConnection(t *testing.T) {
	for _, tt := range []struct {
		name     string
		input    string
		wantName string
		wantOk   bool
	}{
		{name: "machine default", input: connectionsMachineDefault, wantName: "podman-machine-default", wantOk: true},
		{name: "rootful machine default", input: `[{"Name":"m","IsMachine":true},{"Name":"m-root","IsMachine":true,"Default":true}]`, wantName: "m-root", wantOk: true},
		// Podman v4.x has no `json` tag on `IsMachine`, so it is always present
		{name: "v4 non-machine default", input: `[{"Name":"server","URI":"ssh://me@server/run/podman/podman.sock","Identity":"","IsMachine":false,"Default":true}]`},
		// Before Podman v4.3, `IsMachine` does not exist at all
		{name: "pre-v4.3 default", input: `[{"Name":"m","URI":"ssh://core@localhost:53685/run/user/501/podman/podman.sock","Identity":"","Default":true}]`},
		{name: "no connection (native podman)", input: `[]`},
		{name: "null", input: `null`},
		{name: "no default", input: `[{"Name":"m","IsMachine":true}]`},
		{name: "invalid json", input: `not json`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			conn, ok := defaultMachineConnection([]byte(tt.input))
			if ok != tt.wantOk || (ok && conn.Name != tt.wantName) {
				t.Fatalf("got (%q, %v), want (%q, %v)", conn.Name, ok, tt.wantName, tt.wantOk)
			}
		})
	}
}

func TestMachineStateError(t *testing.T) {
	rootless := podmanConnection{Name: "m", URI: "ssh://core@127.0.0.1:53685/run/user/501/podman/podman.sock", IsMachine: true, Default: true}
	rootful := podmanConnection{Name: "m-root", URI: "ssh://root@127.0.0.1:53685/run/podman/podman.sock", IsMachine: true, Default: true}
	for _, tt := range []struct {
		name  string
		conn  podmanConnection
		input string
		// Substring expected in the error, empty for no error
		want string
	}{
		{name: "running", conn: rootless, input: `[{"Name":"m","Port":53685,"Running":true}]`},
		{name: "stopped", conn: rootless, input: `[{"Name":"m","Default":true,"Running":false,"Starting":false,"VMType":"applehv","Port":53685}]`, want: "podman machine start m"},
		{name: "stopped rootful", conn: rootful, input: `[{"Name":"m","Port":53685}]`, want: "podman machine start m"},
		{name: "starting", conn: rootless, input: `[{"Name":"m","Port":53685,"Starting":true}]`, want: "still starting"},
		{name: "other machine running", conn: rootless, input: `[{"Name":"other","Port":1,"Running":true},{"Name":"m","Port":53685}]`, want: "podman machine start m"},
		{name: "same name, other provider running", conn: rootless, input: `[{"Name":"m","Port":1,"Running":true},{"Name":"m","Port":53685}]`, want: "podman machine start m"},
		{name: "same name, other provider stopped", conn: rootless, input: `[{"Name":"m","Port":1},{"Name":"m","Port":53685,"Running":true}]`},
		// Before Podman v6.0, only the current provider's machines are listed
		{name: "machine of another provider", conn: rootless, input: `[]`},
		{name: "null machine list", conn: rootless, input: `null`},
		{name: "unknown machine", conn: rootless, input: `[{"Name":"other","Port":53685}]`},
		{name: "port mismatch", conn: rootless, input: `[{"Name":"m","Port":1}]`},
		{name: "connection without port", conn: podmanConnection{Name: "m", URI: "ssh://core@localhost/run/podman.sock"}, input: `[{"Name":"m"}]`},
		{name: "invalid json", conn: rootless, input: `oops`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := machineStateError(tt.conn, []byte(tt.input))
			if tt.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

// Go through a real engine method with a fake `podman` binary whose machine is
// stopped.
func TestPodmanStoppedMachineError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake engines require /bin/sh")
	}
	for _, tt := range []struct {
		name string
		env  map[string]string
		want string
	}{
		{name: "stopped machine", want: "podman machine start podman-machine-default"},
		{name: "CONTAINER_HOST set", env: map[string]string{"CONTAINER_HOST": "unix:///tmp/podman.sock"}, want: "failed to connect to Podman"},
		{name: "CONTAINER_CONNECTION set", env: map[string]string{"CONTAINER_CONNECTION": "podman-machine-default"}, want: "failed to connect to Podman"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			script := `#!/bin/sh
if [ "$1 $2 $3" = "system connection list" ]; then printf '%s\n' "$PAUL_ENVS_TEST_CONNECTIONS"; exit 0; fi
if [ "$1 $2" = "machine list" ]; then echo '[{"Name":"podman-machine-default","Default":true,"Running":false,"Port":53685}]'; exit 0; fi
echo "Cannot connect to Podman." >&2
exit 125
`
			if err := os.WriteFile(filepath.Join(dir, "podman"), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)
			t.Setenv("PAUL_ENVS_TEST_CONNECTIONS", connectionsMachineDefault)
			t.Setenv("CONTAINER_HOST", "")
			t.Setenv("CONTAINER_CONNECTION", "")
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			err := (&PodmanEngine{}).KillContainer(context.Background(), ContainerInfo{ContainerId: "id"})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}
