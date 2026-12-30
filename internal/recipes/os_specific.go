package recipes

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/pmqueiroz/toolbelt/internal/files"
	"github.com/pmqueiroz/toolbelt/internal/pkgmgr"
	"github.com/pmqueiroz/toolbelt/internal/plan"
)

const pwshProfileGUID = "{574e775e-4f2a-5b96-ac1e-a2962a402336}"

const bashrcSourceLine = "[ -f ~/.bashrc ] && . ~/.bashrc"

var ErrTerminalSettingsMissing = errors.New("windows terminal settings not found, open windows terminal once and rerun tb setup")

var pwshPackage = pkgmgr.Package{Name: "pwsh", Winget: "Microsoft.PowerShell", OS: []string{"windows"}, Latest: true}

var bashPackage = pkgmgr.Package{Name: "bash", Brew: "bash", OS: []string{"darwin"}, ShipsWithOS: true, Latest: true}

var defaultProfileKey = regexp.MustCompile(`("defaultProfile"\s*:\s*)"[^"]*"`)

var osSpecificWindows = Recipe{
	Name:    "os-specific",
	Default: true,
	OS:      []string{"windows"},
	Plan: func(env Env) []plan.Action {
		return append(installPackages(env, pwshPackage), plan.Action{
			Description: "make powershell 7 the default windows terminal profile",
			Run: func(context.Context) error {
				return setTerminalDefaultProfile(terminalSettingsPaths(os.Getenv("LOCALAPPDATA")), pwshProfileGUID, env.Now)
			},
		})
	},
}

var osSpecificDarwin = Recipe{
	Name:       "os-specific",
	Default:    true,
	OS:         []string{"darwin"},
	Question:   "make the latest bash your default shell?",
	LoginShell: "bash",
	Plan: func(env Env) []plan.Action {
		actions := installPackages(env, bashPackage)
		bash := brewBash(env.Pkg)
		if !env.Confirmed || bash == "" {
			return actions
		}
		return append(actions, plan.Action{
			Description: fmt.Sprintf("make %s the default shell (asks for your password)", bash),
			Interactive: true,
			Run: func(ctx context.Context) error {
				return makeDefaultShell(ctx, env, bash)
			},
		})
	},
}

func terminalSettingsPaths(localAppData string) []string {
	if localAppData == "" {
		return nil
	}
	return []string{
		filepath.Join(localAppData, "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(localAppData, "Packages", "Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(localAppData, "Microsoft", "Windows Terminal", "settings.json"),
	}
}

func setTerminalDefaultProfile(paths []string, guid string, now time.Time) error {
	found := false
	for _, p := range paths {
		if _, err := os.Stat(filepath.Dir(p)); err != nil {
			continue
		}
		found = true
		existing, err := files.ReadIfExists(p)
		if err != nil {
			return err
		}
		if err := files.WriteWithBackup(p, []byte(withDefaultProfile(existing, guid)), now); err != nil {
			return err
		}
	}
	if !found {
		return ErrTerminalSettingsMissing
	}
	return nil
}

func withDefaultProfile(settings, guid string) string {
	if loc := defaultProfileKey.FindStringSubmatchIndex(settings); loc != nil {
		return settings[:loc[3]] + `"` + guid + `"` + settings[loc[1]:]
	}
	entry := `"defaultProfile": "` + guid + `"`
	open := strings.Index(settings, "{")
	if open < 0 {
		return "{\n    " + entry + "\n}\n"
	}
	rest := settings[open+1:]
	if strings.HasPrefix(strings.TrimSpace(rest), "}") {
		return settings[:open+1] + "\n    " + entry + "\n" + strings.TrimLeft(rest, " \t\r\n")
	}
	return settings[:open+1] + "\n    " + entry + "," + rest
}

func brewBash(m pkgmgr.Manager) string {
	dirs := m.BinDirs()
	if len(dirs) == 0 {
		return ""
	}
	return path.Join(filepath.ToSlash(dirs[0]), "bash")
}

func makeDefaultShell(ctx context.Context, env Env, bash string) error {
	shells, err := os.ReadFile("/etc/shells")
	if err != nil {
		return err
	}
	if !listsShell(string(shells), bash) {
		if err := env.Run.Attached(ctx, "sudo", "sh", "-c", fmt.Sprintf("echo '%s' >> /etc/shells", bash)); err != nil {
			return err
		}
	}
	if currentLoginShell(ctx, env) != bash {
		if err := env.Run.Attached(ctx, "chsh", "-s", bash); err != nil {
			return err
		}
	}
	return sourceBashrcFromProfile(env.Home, env.Now)
}

func currentLoginShell(ctx context.Context, env Env) string {
	u, err := user.Current()
	if err != nil {
		return ""
	}
	out, err := env.Run.Output(ctx, "dscl", ".", "-read", "/Users/"+u.Username, "UserShell")
	if err != nil {
		return ""
	}
	return userShell(out)
}

func userShell(dsclOutput string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(dsclOutput), "UserShell:"))
}

func listsShell(etcShells, shell string) bool {
	for _, line := range strings.Split(etcShells, "\n") {
		if strings.TrimSpace(line) == shell {
			return true
		}
	}
	return false
}

func sourceBashrcFromProfile(home string, now time.Time) error {
	profile := filepath.Join(home, ".bash_profile")
	existing, err := files.ReadIfExists(profile)
	if err != nil {
		return err
	}
	return files.WriteWithBackup(profile, []byte(withBashrcSourced(existing)), now)
}

func withBashrcSourced(profile string) string {
	for _, line := range strings.Split(profile, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "#") && strings.Contains(trimmed, ".bashrc") {
			return profile
		}
	}
	trimmed := strings.TrimRight(profile, "\n")
	if trimmed == "" {
		return bashrcSourceLine + "\n"
	}
	return trimmed + "\n" + bashrcSourceLine + "\n"
}
