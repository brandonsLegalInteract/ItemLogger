package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"devops/internal/normalize"
)

func newListCmd() *cobra.Command {
	var top int
	var after, before string

	c := &cobra.Command{
		Use:   "list <type>",
		Short: "List work items by type",
		Long: `List work items by type.

Arguments:
  type    Work item type (e.g., feature, bug, user-story, "Test Case")
          Use 'fields types' to discover available types

Examples:
  list feature --top 10
  list bug --after 2024-01-01
  list bug --after 2024-01-01 --before 2024-02-01
  list user-story`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			typeName := normalize.TypeName(args[0])
			afterDate, err := parseFlagDate("--after", after)
			if err != nil {
				return err
			}
			beforeDate, err := parseFlagDate("--before", before)
			if err != nil {
				return err
			}
			result, err := svc.GetWorkItems(typeName, top, afterDate, beforeDate)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}

	c.Flags().IntVar(&top, "top", 20, "Maximum number of items to return")
	c.Flags().StringVar(&after, "after", "", "Only items created on or after this date (yyyy-MM-dd)")
	c.Flags().StringVar(&before, "before", "", "Only items created on or before this date (yyyy-MM-dd)")
	return c
}

func parseFlagDate(name, value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, fmt.Errorf("invalid date format for %s: %s (use yyyy-MM-dd)", name, value)
	}
	return &t, nil
}
