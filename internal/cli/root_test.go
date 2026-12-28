package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	ccd "github.com/yasyf/cc-interact/daemon"

	"github.com/yasyf/cc-review/internal/testhome"
	"github.com/yasyf/cc-review/internal/version"
)

func TestLauncherCarriesExactDaemonkitIdentity(t *testing.T) {
	testhome.Temp(t) // launcher stages a stable program under <home>/.daemonkit/bin
	l, err := launcher()
	if err != nil {
		t.Fatal(err)
	}
	if l.Daemon.Label != "com.yasyf.cc-review" ||
		len(l.Daemon.Schemas) != 1 || l.Daemon.Schemas[0] != ccd.WireBuild {
		t.Fatalf("launcher identity = %+v", l.Daemon)
	}
	// Paths and RuntimeBuild are required by Launcher.validate but optional to
	// the compiler, so an omission surfaces only on the first daemon call.
	if l.Paths.App == "" || l.RuntimeBuild == "" {
		t.Fatalf("launcher paths = %q, runtime build = %q, want both set", l.Paths.App, l.RuntimeBuild)
	}
	if err := l.Daemon.ValidateForClient(); err != nil {
		t.Fatalf("ValidateForClient: %v", err)
	}
}

// TestVersionFlag pins the installer contract: `cc-review --version` prints
// exactly the stamped tag on one line, with no commit suffix —
// plugin/scripts/install-binary.sh matches it against v<plugin.json version>.
func TestVersionFlag(t *testing.T) {
	cases := []struct {
		name    string
		version string
		commit  string
		want    string
	}{
		{"release build prints the bare tag", "v0.19.2", "abc1234", "v0.19.2\n"},
		{"dev build prints dev", "dev", "abc1234", "dev\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testhome.Temp(t)
			defer func(v, c string) { version.Version, version.Commit = v, c }(version.Version, version.Commit)
			version.Version, version.Commit = tc.version, tc.commit
			root := NewRootCmd()
			var out bytes.Buffer
			root.SetOut(&out)
			root.SetArgs([]string{"--version"})
			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != tc.want {
				t.Errorf("--version output = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMCPInstructionsBound(t *testing.T) {
	testhome.Temp(t)
	cases := []struct {
		args    []string
		wantMin int
	}{
		{[]string{"mcp-channel"}, 1},
		{[]string{"tools"}, 0},
	}
	for _, tc := range cases {
		root := NewRootCmd()
		var out bytes.Buffer
		root.SetIn(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}` + "\n"))
		root.SetOut(&out)
		root.SetArgs(tc.args)
		if err := root.ExecuteContext(t.Context()); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		var resp struct {
			Result struct {
				Instructions string `json:"instructions"`
			} `json:"result"`
		}
		if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
			t.Fatalf("%v: decode initialize: %v", tc.args, err)
		}
		if n := len(resp.Result.Instructions); n < tc.wantMin || n > 600 {
			t.Errorf("%v instructions = %d UTF-8 bytes, want %d-600", tc.args, n, tc.wantMin)
		}
	}
}
