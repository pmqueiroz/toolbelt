package recipes

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

var testNow = time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)

func TestOSSpecificWindowsInstallsPwshAndMakesItTheTerminalDefault(t *testing.T) {
	env, _ := fakeEnv("windows")

	got := descriptions(osSpecificWindows.Plan(env))

	want := []string{
		"install latest pwsh (winget Microsoft.PowerShell)",
		"make powershell 7 the default windows terminal profile",
	}
	if !slices.Equal(got, want) {
		t.Errorf("descriptions = %v, want %v", got, want)
	}
}

func TestOSSpecificDarwinSwitchesShellOnlyWhenConfirmed(t *testing.T) {
	env, _ := fakeEnv("darwin")

	if got := descriptions(osSpecificDarwin.Plan(env)); !slices.Equal(got, []string{"install latest bash (brew bash)"}) {
		t.Errorf("unconfirmed descriptions = %v", got)
	}

	env.Confirmed = true
	actions := osSpecificDarwin.Plan(env)
	want := []string{"install latest bash (brew bash)", "make /opt/homebrew/bin/bash the default shell (asks for your password)"}
	if got := descriptions(actions); !slices.Equal(got, want) {
		t.Errorf("confirmed descriptions = %v, want %v", got, want)
	}
	if !actions[1].Interactive {
		t.Error("default shell action must run outside the spinner")
	}
}

func TestWithDefaultProfile(t *testing.T) {
	guid := "{pwsh}"
	cases := map[string]struct{ in, want string }{
		"replaces existing": {
			in:   "{\n    // keep me\n    \"defaultProfile\": \"{old}\",\n    \"profiles\": {}\n}\n",
			want: "{\n    // keep me\n    \"defaultProfile\": \"{pwsh}\",\n    \"profiles\": {}\n}\n",
		},
		"inserts before other keys": {
			in:   "{\n    \"profiles\": {}\n}\n",
			want: "{\n    \"defaultProfile\": \"{pwsh}\",\n    \"profiles\": {}\n}\n",
		},
		"fills an empty object": {
			in:   "{}\n",
			want: "{\n    \"defaultProfile\": \"{pwsh}\"\n}\n",
		},
		"creates a missing file": {
			in:   "",
			want: "{\n    \"defaultProfile\": \"{pwsh}\"\n}\n",
		},
	}
	for name, c := range cases {
		if got := withDefaultProfile(c.in, guid); got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestSetTerminalDefaultProfileWritesOnlyInstalledTerminals(t *testing.T) {
	local := t.TempDir()
	paths := terminalSettingsPaths(local)
	stable := paths[0]
	os.MkdirAll(filepath.Dir(stable), 0o755)
	os.WriteFile(stable, []byte("{\"defaultProfile\": \"{old}\"}"), 0o644)

	if err := setTerminalDefaultProfile(paths, "{pwsh}", testNow); err != nil {
		t.Fatal(err)
	}

	got, _ := os.ReadFile(stable)
	if string(got) != "{\"defaultProfile\": \"{pwsh}\"}" {
		t.Errorf("settings = %s", got)
	}
	if _, err := os.Stat(stable + ".20261030_120000.bak"); err != nil {
		t.Errorf("backup missing: %v", err)
	}
	for _, p := range paths[1:] {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s should not be created", p)
		}
	}
}

func TestSetTerminalDefaultProfileFailsWithoutWindowsTerminal(t *testing.T) {
	err := setTerminalDefaultProfile(terminalSettingsPaths(t.TempDir()), "{pwsh}", testNow)
	if !errors.Is(err, ErrTerminalSettingsMissing) {
		t.Errorf("err = %v", err)
	}
}

func TestListsShellMatchesWholeLines(t *testing.T) {
	shells := "# List of acceptable shells\n/bin/bash\n/bin/zsh\n"
	if !listsShell(shells, "/bin/zsh") {
		t.Error("/bin/zsh should be listed")
	}
	if listsShell(shells, "/opt/homebrew/bin/bash") {
		t.Error("/opt/homebrew/bin/bash should not be listed")
	}
}

func TestUserShellParsesDsclOutput(t *testing.T) {
	if got := userShell("UserShell: /opt/homebrew/bin/bash\n"); got != "/opt/homebrew/bin/bash" {
		t.Errorf("userShell = %q", got)
	}
}

func TestWithBashrcSourced(t *testing.T) {
	cases := map[string]struct{ in, want string }{
		"empty":             {"", bashrcSourceLine + "\n"},
		"appends":           {"export A=1", "export A=1\n" + bashrcSourceLine + "\n"},
		"already sources":   {"source ~/.bashrc\n", "source ~/.bashrc\n"},
		"ignores a comment": {"# .bashrc\n", "# .bashrc\n" + bashrcSourceLine + "\n"},
	}
	for name, c := range cases {
		if got := withBashrcSourced(c.in); got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestSourceBashrcFromProfileCreatesBashProfile(t *testing.T) {
	home := t.TempDir()

	if err := sourceBashrcFromProfile(home, testNow); err != nil {
		t.Fatal(err)
	}

	got, _ := os.ReadFile(filepath.Join(home, ".bash_profile"))
	if string(got) != bashrcSourceLine+"\n" {
		t.Errorf(".bash_profile = %q", got)
	}
}
