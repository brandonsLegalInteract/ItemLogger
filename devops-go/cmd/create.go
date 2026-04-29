package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"devops/internal/devops"
	"devops/internal/normalize"
)

func newCreateCmd() *cobra.Command {
	var title, desc, state, repro, severity string
	var priority int
	var fieldKVs []string
	var fieldsFile string

	c := &cobra.Command{
		Use:   "create <type>",
		Short: "Create a new work item",
		Long: `Create a new work item.

Arguments:
  type    Work item type (e.g., feature, bug, user-story)
          Use 'fields types' to discover available types

Custom / arbitrary fields:
  Anything beyond --title/--desc/--state/--priority/--repro/--severity goes
  through --field or --fields-file. This means custom fields like
  Custom.FixType, area paths, iteration paths, acceptance criteria, etc. can
  be set without dropping to PowerShell.

Examples:
  create feature --title "Add login page" --desc "OAuth integration"
  create bug --title "Crash on save" --severity high --priority 1
  create bug --title "..." --field Custom.FixType=Hotfix \
             --field Microsoft.VSTS.Common.AcceptanceCriteria="Given..."
  create "User Story" --title "..." --fields-file ./story-fields.json

  # ./story-fields.json:
  # {
  #   "System.AreaPath": "Project\\Team A",
  #   "System.IterationPath": "Project\\Sprint 42",
  #   "Custom.FixType": "Hotfix"
  # }`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			typeName := normalize.TypeName(args[0])

			typed := map[string]any{}
			if title != "" {
				typed["System.Title"] = title
			}
			if desc != "" {
				typed["System.Description"] = desc
			}
			if state != "" {
				typed["System.State"] = normalize.StateName(state)
			}
			if priority > 0 {
				typed["Microsoft.VSTS.Common.Priority"] = priority
			}
			if repro != "" {
				typed["Microsoft.VSTS.TCM.ReproSteps"] = repro
			}
			if severity != "" {
				sevStr, err := devops.ParseSeverity(severity)
				if err != nil {
					return err
				}
				typed["Microsoft.VSTS.Common.Severity"] = sevStr
			}

			fields, err := parseFieldFlags(typed, fieldKVs, fieldsFile)
			if err != nil {
				return err
			}
			if _, ok := fields["System.Title"]; !ok {
				return fmt.Errorf("--title is required (or include System.Title via --field / --fields-file)")
			}

			result, err := svc.CreateWorkItemWithFields(typeName, fields)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}

	c.Flags().StringVar(&title, "title", "", "Title (required)")
	c.Flags().StringVar(&desc, "desc", "", "Description")
	c.Flags().IntVar(&priority, "priority", 0, "Priority (1-4)")
	c.Flags().StringVar(&state, "state", "", "Initial state")
	c.Flags().StringVar(&repro, "repro", "", "Repro steps (bugs only)")
	c.Flags().StringVar(&severity, "severity", "", "Severity: critical, high, medium, low (bugs only)")
	c.Flags().StringSliceVar(&fieldKVs, "field", nil, "Custom field as ref.name=value (repeatable). e.g. --field Custom.FixType=Hotfix")
	c.Flags().StringVar(&fieldsFile, "fields-file", "", "JSON file mapping field reference names → values (merges with --field flags)")
	return c
}
