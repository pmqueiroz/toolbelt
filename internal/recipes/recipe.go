package recipes

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/pmqueiroz/toolbelt/internal/pkgmgr"
	"github.com/pmqueiroz/toolbelt/internal/plan"
	"github.com/pmqueiroz/toolbelt/internal/run"
)

type Env struct {
	GOOS      string
	Home      string
	Pkg       pkgmgr.Manager
	Run       *run.Runner
	Now       time.Time
	Confirmed bool
}

type Recipe struct {
	Name       string
	Default    bool
	OS         []string
	Question   string
	LoginShell string
	Plan       func(env Env) []plan.Action
}

func All() []Recipe {
	return []Recipe{
		essentials,
		code,
		claude,
		apps,
		android,
		osSpecificWindows,
		osSpecificDarwin,
	}
}

func Languages() []Recipe {
	return []Recipe{
		node,
		rust,
		golang,
		python,
	}
}

func ForOS(goos string) []Recipe {
	return supportedOn(goos, All())
}

func LanguagesForOS(goos string) []Recipe {
	return supportedOn(goos, Languages())
}

func supportedOn(goos string, rs []Recipe) []Recipe {
	var supported []Recipe
	for _, r := range rs {
		if r.Supports(goos) {
			supported = append(supported, r)
		}
	}
	return supported
}

func (r Recipe) Supports(goos string) bool {
	return len(r.OS) == 0 || slices.Contains(r.OS, goos)
}

func installPackages(env Env, pkgs ...pkgmgr.Package) []plan.Action {
	var actions []plan.Action
	for _, p := range pkgs {
		if !pkgmgr.Supports(env.Pkg, env.GOOS, p) {
			continue
		}
		verb := "install"
		if p.Latest {
			verb = "install latest"
		}
		actions = append(actions, plan.Action{
			Description: fmt.Sprintf("%s %s (%s %s)", verb, p.Name, env.Pkg.Name(), env.Pkg.ID(p)),
			Run: func(ctx context.Context) error {
				if p.Latest && env.Pkg.Installed(ctx, p) {
					return env.Pkg.Upgrade(ctx, p)
				}
				if (!p.ShipsWithOS && run.Exists(p.Name)) || env.Pkg.Installed(ctx, p) {
					env.Run.Logf("%s already installed. skipping", p.Name)
					return nil
				}
				return env.Pkg.Install(ctx, p)
			},
		})
	}
	return actions
}
