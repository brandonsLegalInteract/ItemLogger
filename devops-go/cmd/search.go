package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newSearchCmd() *cobra.Command {
	var top int
	var tag string

	c := &cobra.Command{
		Use:   "search [keyword]",
		Short: "Search work items by title keyword and/or tag",
		Long: `Search work items by title keyword and/or tag.

At least one of <keyword> or --tag must be provided. When both are given,
they're combined with AND.

Examples:
  search "login"
  search "login" --top 50
  search --tag triage
  search "crash" --tag regression`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			keyword := ""
			if len(args) > 0 {
				keyword = args[0]
			}
			if keyword == "" && tag == "" {
				return fmt.Errorf("provide a keyword argument and/or --tag")
			}
			result, err := svc.SearchWorkItems(keyword, tag, top)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}

	c.Flags().IntVar(&top, "top", 20, "Maximum results")
	c.Flags().StringVar(&tag, "tag", "", "Filter by tag (whole-word match)")
	return c
}
