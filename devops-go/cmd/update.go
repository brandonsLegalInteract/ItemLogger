package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"devops/internal/devops"
	"devops/internal/normalize"
)

func newUpdateCmd() *cobra.Command {
	var title, desc, state, repro, severity string
	var priority int
	var fieldKVs []string
	var fieldsFile string

	c := &cobra.Command{
		Use:   "update <type> <id>",
		Short: "Update an existing work item",
		Long: `Update an existing work item.

Arguments:
  type    Work item type (used for repro/severity routing on bugs)
  id      Work item ID

Custom / arbitrary fields:
  Use --field or --fields-file to set anything not covered by the typed
  flags — custom fields, area path, iteration path, acceptance criteria, etc.

Examples:
  update bug 42 --state active --severity critical
  update feature 10 --title "New title" --priority 2
  update bug 42 --field Custom.FixType=Hotfix
  update "User Story" 100 --fields-file ./updates.json`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("invalid ID: %s", args[1])
			}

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

			result, err := svc.UpdateWorkItemWithFields(id, fields)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}

	c.Flags().StringVar(&title, "title", "", "New title")
	c.Flags().StringVar(&desc, "desc", "", "New description")
	c.Flags().IntVar(&priority, "priority", 0, "New priority (1-4)")
	c.Flags().StringVar(&state, "state", "", "New state")
	c.Flags().StringVar(&repro, "repro", "", "Repro steps (bugs only)")
	c.Flags().StringVar(&severity, "severity", "", "Severity: critical, high, medium, low (bugs only)")
	c.Flags().StringSliceVar(&fieldKVs, "field", nil, "Custom field as ref.name=value (repeatable)")
	c.Flags().StringVar(&fieldsFile, "fields-file", "", "JSON file mapping field reference names → values")
	return c
}
