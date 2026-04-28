package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"devops/internal/normalize"
)

func newFieldsCmd() *cobra.Command {
	var showAll bool

	c := &cobra.Command{
		Use:   "fields <subcommand|type>",
		Short: "Show fields, valid states, or rules for work item types",
		Long: `Show fields, valid states, or rules for work item types.

Subcommands:
  types              List all available work item types for this project
  states <type>      Show valid states (highlights creation-valid states)
  rules <type>       Show field rules and constraints
  <type> [--all]     Show fields (default: required only, with allowed values)

Examples:
  fields types
  fields bug
  fields feature --all
  fields states user-story
  fields rules task`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sub := args[0]
			result, err := handleFields(sub, args[1:], showAll)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}

	c.Flags().BoolVar(&showAll, "all", false, "Show all fields, not just required ones")
	c.AddCommand(newFieldsTypesCmd(), newFieldsStatesCmd(), newFieldsRulesCmd())
	return c
}

func newFieldsTypesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "types",
		Short: "List all available work item types",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := svc.GetWorkItemTypes()
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}

func newFieldsStatesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "states <type>",
		Short: "Show valid states for a work item type",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := svc.GetWorkItemTypeStates(normalize.TypeName(args[0]))
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}

func newFieldsRulesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rules <type>",
		Short: "Show field rules and constraints for a work item type",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := svc.GetWorkItemTypeRules(normalize.TypeName(args[0]))
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}

// handleFields is called from the parent RunE when args[0] is not a known subcommand.
// Cobra routes "fields types", "fields states", "fields rules" to their subcommands,
// and everything else (e.g. "fields bug") falls here.
func handleFields(typeName string, _ []string, showAll bool) (string, error) {
	switch typeName {
	case "types":
		return svc.GetWorkItemTypes()
	}
	return svc.GetWorkItemTypeFields(normalize.TypeName(typeName), !showAll)
}
