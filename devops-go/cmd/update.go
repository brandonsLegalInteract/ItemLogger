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

	c := &cobra.Command{
		Use:   "update <type> <id>",
		Short: "Update an existing work item",
		Long: `Update an existing work item.

Arguments:
  type    Work item type (e.g., feature, bug, user-story)
  id      Work item ID

Examples:
  update bug 42 --state active --severity critical
  update feature 10 --title "New title" --priority 2`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			typeName := normalize.TypeName(args[0])
			id, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("invalid ID: %s", args[1])
			}
			stateNorm := ""
			if state != "" {
				stateNorm = normalize.StateName(state)
			}

			var result string
			switch typeName {
			case "Bug":
				var sevStr string
				if severity != "" {
					sevStr, err = devops.ParseSeverity(severity)
					if err != nil {
						return err
					}
				}
				result, err = svc.UpdateBug(id, title, repro, priority, sevStr, stateNorm)
			default:
				result, err = svc.UpdateWorkItem(id, title, desc, priority, stateNorm)
			}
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
	return c
}
