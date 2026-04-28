package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func newCommentCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "comment <subcommand> <id>",
		Short: "Get or add comments on a work item",
	}
	c.AddCommand(newCommentGetCmd(), newCommentAddCmd())
	return c
}

func newCommentGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get comments on a work item",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid ID: %s", args[0])
			}
			result, err := svc.GetComments(id)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}

func newCommentAddCmd() *cobra.Command {
	var text string

	c := &cobra.Command{
		Use:   "add <id>",
		Short: "Add a comment to a work item",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if text == "" {
				return fmt.Errorf("--text is required")
			}
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid ID: %s", args[0])
			}
			result, err := svc.AddComment(id, text)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}

	c.Flags().StringVar(&text, "text", "", "Comment text (required)")
	return c
}
