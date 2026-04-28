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

	c := &cobra.Command{
		Use:   "create <type>",
		Short: "Create a new work item",
		Long: `Create a new work item.

Arguments:
  type    Work item type (e.g., feature, bug, user-story)
          Use 'fields types' to discover available types

Examples:
  create feature --title "Add login page" --desc "OAuth integration"
  create bug --title "Crash on save" --severity high --priority 1
  create user-story --title "As a user I want..." --state "Ready for Dev"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if title == "" {
				return fmt.Errorf("--title is required")
			}
			typeName := normalize.TypeName(args[0])
			stateNorm := ""
			if state != "" {
				stateNorm = normalize.StateName(state)
			}

			var result string
			var err error

			switch typeName {
			case "Bug":
				var sevStr string
				if severity != "" {
					sevStr, err = devops.ParseSeverity(severity)
					if err != nil {
						return err
					}
				}
				result, err = svc.CreateBug(title, repro, priority, sevStr, stateNorm)
			default:
				result, err = svc.CreateWorkItem(typeName, title, desc, priority, stateNorm)
			}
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
	return c
}
