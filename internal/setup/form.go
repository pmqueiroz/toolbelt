package setup

import (
	"errors"
	"slices"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/pmqueiroz/toolbelt/internal/auth"
	"github.com/pmqueiroz/toolbelt/internal/recipes"
)

var ErrAborted = huh.ErrUserAborted

func Ask(defaults Answers, available, languages []recipes.Recipe) (Answers, error) {
	a := defaults
	a.Steps = allSteps()
	a.Recipes = defaultRecipes(available)
	a.Languages = defaultRecipes(languages)

	stepOptions := make([]huh.Option[Step], 0, len(Steps))
	for _, s := range Steps {
		stepOptions = append(stepOptions, huh.NewOption(s.Label, s.Step).Selected(true))
	}

	recipeChoices := recipeOptions(available)
	languageChoices := recipeOptions(languages)
	confirmed := map[string]*bool{}

	groups := []*huh.Group{
		huh.NewGroup(
			huh.NewInput().Title("username").Value(&a.Username).Validate(required("username")),
			huh.NewInput().Title("email").Placeholder("email@mail.com").Value(&a.Email).Validate(validEmail),
		),
		huh.NewGroup(
			huh.NewMultiSelect[Step]().
				Title("what should setup do?").
				Options(stepOptions...).
				Value(&a.Steps).
				Validate(func(s []Step) error {
					if len(s) == 0 {
						return errors.New("select at least one step")
					}
					return nil
				}),
		),
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("recipes to install").
				Options(recipeChoices...).
				Value(&a.Recipes),
		).WithHideFunc(func() bool { return !a.Has(StepDependencies) }),
	}
	for _, r := range available {
		if r.Question == "" {
			continue
		}
		name := r.Name
		confirmed[name] = new(bool)
		groups = append(groups, huh.NewGroup(
			huh.NewConfirm().Title(r.Question).Value(confirmed[name]),
		).WithHideFunc(func() bool { return !a.Has(StepDependencies) || !slices.Contains(a.Recipes, name) }))
	}
	groups = append(groups,
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("language tool chains to install").
				Options(languageChoices...).
				Value(&a.Languages),
		).WithHideFunc(func() bool { return !a.Has(StepLanguages) }),
		huh.NewGroup(
			huh.NewNote().Title("github packages token").Description("generate a classic token with read:packages at\n"+auth.TokenSettingsURL),
			huh.NewInput().Title("token").Placeholder("ghp_...").EchoMode(huh.EchoModePassword).Value(&a.NPMToken).Validate(required("token")),
		).WithHideFunc(func() bool { return !a.Has(StepNPM) }),
		huh.NewGroup(
			huh.NewInput().Title("gpg key passphrase").EchoMode(huh.EchoModePassword).Value(&a.GPGPassphrase).Validate(required("passphrase")),
		).WithHideFunc(func() bool { return !a.Has(StepGPG) }),
	)

	if err := huh.NewForm(groups...).Run(); err != nil {
		return Answers{}, err
	}
	a.Confirmed = confirmedRecipes(confirmed, a.Recipes)
	a.Username = strings.TrimSpace(a.Username)
	a.Email = strings.TrimSpace(a.Email)
	return a, nil
}

func allSteps() []Step {
	steps := make([]Step, 0, len(Steps))
	for _, s := range Steps {
		steps = append(steps, s.Step)
	}
	return steps
}

func recipeOptions(rs []recipes.Recipe) []huh.Option[string] {
	options := make([]huh.Option[string], 0, len(rs))
	for _, r := range rs {
		options = append(options, huh.NewOption(r.Name, r.Name).Selected(r.Default))
	}
	return options
}

func defaultRecipes(available []recipes.Recipe) []string {
	var names []string
	for _, r := range available {
		if r.Default {
			names = append(names, r.Name)
		}
	}
	return names
}

func confirmedRecipes(answers map[string]*bool, chosen []string) []string {
	var names []string
	for _, name := range chosen {
		if yes, ok := answers[name]; ok && *yes {
			names = append(names, name)
		}
	}
	return names
}

func required(name string) func(string) error {
	return func(v string) error {
		if strings.TrimSpace(v) == "" {
			return errors.New(name + " is required")
		}
		return nil
	}
}

func validEmail(v string) error {
	v = strings.TrimSpace(v)
	at := strings.Index(v, "@")
	if at < 1 || at == len(v)-1 {
		return errors.New("enter a valid email")
	}
	return nil
}
