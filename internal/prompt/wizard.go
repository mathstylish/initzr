package prompt

import (
	"fmt"
	"slices"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/mathstylish/initzr/internal/model"
	"github.com/mathstylish/initzr/internal/spring"
)

const finishLabel = "✅ Finish selection"

// allowedBuildTools restricts the type list to project-only options (no raw build files).
var allowedBuildTools = []string{"maven-project", "gradle-project", "gradle-project-kotlin"}

func init() {
	// Make default/placeholder values appear in grey instead of bright white.
	survey.InputQuestionTemplate = strings.ReplaceAll(
		survey.InputQuestionTemplate,
		`{{color "white"}}({{ .Default }})`,
		`{{color "black+h"}}({{ .Default }})`,
	)
}

// Run executes the step-by-step interactive wizard and returns the filled config.
func Run(meta *spring.Metadata) (*model.ProjectConfig, error) {
	cfg := &model.ProjectConfig{}

	var err error

	buildTools := filterOptions(meta.Type.Values, allowedBuildTools)
	if cfg.Type, err = selectOne("🛠️  Build Tool", buildTools, meta.Type.Default); err != nil {
		return nil, err
	}

	if cfg.Language, err = selectOne("💻 Language", meta.Language.Values, meta.Language.Default); err != nil {
		return nil, err
	}

	if cfg.BootVersion, err = selectOne("🌱 Spring Boot Version", meta.BootVersion.Values, meta.BootVersion.Default); err != nil {
		return nil, err
	}

	if err = askMetadata(cfg, meta); err != nil {
		return nil, err
	}

	if cfg.Packaging, err = selectOne("📦 Packaging", meta.Packaging.Values, meta.Packaging.Default); err != nil {
		return nil, err
	}

	cfgOptions := []spring.Option{
		{ID: "properties", Name: "Properties"},
		{ID: "yaml", Name: "YAML"},
	}
	if cfg.ConfigurationFileFormat, err = selectOne("⚙️  Configuration", cfgOptions, "properties"); err != nil {
		return nil, err
	}

	if cfg.JavaVersion, err = selectOne("☕ Java Version", meta.JavaVersion.Values, meta.JavaVersion.Default); err != nil {
		return nil, err
	}

	allDeps := flattenDeps(meta.Dependencies.Values)
	if cfg.Dependencies, err = selectDependencies(allDeps); err != nil {
		return nil, err
	}

	return cfg, nil
}

// askMetadata collects free-text project metadata using sequential AskOne calls so that
// the package name default can be derived from the group + artifact the user just entered.
func askMetadata(cfg *model.ProjectConfig, meta *spring.Metadata) error {
	if err := survey.AskOne(
		&survey.Input{Message: "👥 Group", Default: meta.GroupID.Default},
		&cfg.GroupID,
	); err != nil {
		return err
	}

	if err := survey.AskOne(
		&survey.Input{Message: "🏺 Artifact", Default: meta.ArtifactID.Default},
		&cfg.ArtifactID,
	); err != nil {
		return err
	}

	// Name defaults to the artifact ID chosen above.
	if err := survey.AskOne(
		&survey.Input{Message: "✍️  Name", Default: cfg.ArtifactID},
		&cfg.Name,
	); err != nil {
		return err
	}

	// Description has no API default — leave placeholder empty.
	if err := survey.AskOne(
		&survey.Input{Message: "🗒️  Description"},
		&cfg.Description,
	); err != nil {
		return err
	}

	// Package name defaults to group.artifact computed from the answers above.
	defaultPkg := cfg.GroupID + "." + cfg.ArtifactID
	if err := survey.AskOne(
		&survey.Input{Message: "📦 Package name", Default: defaultPkg},
		&cfg.PackageName,
	); err != nil {
		return err
	}

	return nil
}

// selectOne renders a labelled single-select prompt and returns the chosen option ID.
func selectOne(label string, opts []spring.Option, defaultID string) (string, error) {
	names := make([]string, len(opts))
	idByName := make(map[string]string, len(opts))
	defaultName := ""

	for i, o := range opts {
		names[i] = o.Name
		idByName[o.Name] = o.ID
		if o.ID == defaultID {
			defaultName = o.Name
		}
	}

	var chosen string
	if err := survey.AskOne(&survey.Select{
		Message: label,
		Options: names,
		Default: defaultName,
	}, &chosen); err != nil {
		return "", err
	}
	return idByName[chosen], nil
}

// filterOptions returns only the options whose ID is in the allowed list,
// preserving the original order.
func filterOptions(opts []spring.Option, allowed []string) []spring.Option {
	var out []spring.Option
	for _, o := range opts {
		if slices.Contains(allowed, o.ID) {
			out = append(out, o)
		}
	}
	return out
}

// selectDependencies runs a loop that lets the user incrementally add dependencies.
// Selected items are shown at the top and removed from the available list.
func selectDependencies(all []spring.Option) ([]string, error) {
	var selectedIDs []string

	for {
		printSelected(selectedIDs, all)

		choices, idByLabel := buildChoices(all, selectedIDs)

		// Only "Finish selection" remains — nothing more to pick.
		if len(choices) == 1 {
			break
		}

		var chosen string
		if err := survey.AskOne(&survey.Select{
			Message:  "➕ Add dependency (type to filter)",
			Options:  choices,
			PageSize: 12,
		}, &chosen); err != nil {
			return nil, err
		}

		if chosen == finishLabel {
			break
		}

		selectedIDs = append(selectedIDs, idByLabel[chosen])
	}

	return selectedIDs, nil
}

// printSelected clears the terminal and re-renders the currently selected dependencies.
func printSelected(selectedIDs []string, all []spring.Option) {
	fmt.Print("\033[H\033[2J")
	fmt.Println("📦 Dependencies:")
	if len(selectedIDs) == 0 {
		fmt.Println("  (none selected)")
	} else {
		for _, id := range selectedIDs {
			if name := nameByID(all, id); name != "" {
				fmt.Printf("  ✔ %s\n", name)
			}
		}
	}
	fmt.Println()
}

// buildChoices builds the selectable list, placing "Finish selection" first and
// excluding items already chosen.
func buildChoices(all []spring.Option, selectedIDs []string) ([]string, map[string]string) {
	choices := []string{finishLabel}
	idByLabel := map[string]string{finishLabel: ""}

	for _, opt := range all {
		if !slices.Contains(selectedIDs, opt.ID) {
			choices = append(choices, opt.Name)
			idByLabel[opt.Name] = opt.ID
		}
	}
	return choices, idByLabel
}

func flattenDeps(groups []spring.OptionGroup) []spring.Option {
	var flat []spring.Option
	for _, g := range groups {
		flat = append(flat, g.Values...)
	}
	return flat
}

func nameByID(opts []spring.Option, id string) string {
	for _, o := range opts {
		if o.ID == id {
			return o.Name
		}
	}
	return ""
}
