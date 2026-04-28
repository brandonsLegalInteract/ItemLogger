package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"devops/internal/devops"
	"devops/internal/normalize"
)

func newQueryCmd() *cobra.Command {
	var state string
	var top int

	c := &cobra.Command{
		Use:   "query <subcommand|type>",
		Short: "Run and manage WIQL queries",
		Long: `Run and manage WIQL queries.

Subcommands:
  run <name> [--top N]              Run a saved query
  save <name> --wiql "..."          Save a query locally
  list                              List saved queries
  delete <name>                     Delete a saved query
  shared [folder]                   List Azure DevOps shared queries
  shared-run <id>                   Run a shared query by ID
  wiql "..." [--top N]              Run raw WIQL

Legacy form:
  query <type> --state <state>      Query by type and state

Examples:
  query run my-bugs --top 20
  query wiql "SELECT [System.Id] FROM WorkItems WHERE [System.State] = 'Active'"
  query feature --state active --top 5
  query shared "Shared Queries"`,
		Args:               cobra.ArbitraryArgs,
		DisableFlagParsing: false,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			// Legacy: query <type> --state <state>
			if state == "" {
				return fmt.Errorf("unknown query subcommand: %s\nRun 'devops query --help' for usage", args[0])
			}
			typeName := normalize.TypeName(args[0])
			stateNorm := normalize.StateName(state)
			result, err := svc.GetWorkItemsByState(typeName, stateNorm, top)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}

	c.Flags().StringVar(&state, "state", "", "State filter (for legacy 'query <type> --state <state>')")
	c.Flags().IntVar(&top, "top", 20, "Maximum results")

	c.AddCommand(
		newQueryRunCmd(),
		newQuerySaveCmd(),
		newQueryListCmd(),
		newQueryDeleteCmd(),
		newQuerySharedCmd(),
		newQuerySharedRunCmd(),
		newQueryWiqlCmd(),
	)
	return c
}

func newQueryRunCmd() *cobra.Command {
	var top int

	c := &cobra.Command{
		Use:   "run <name>",
		Short: "Run a saved query",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store := devops.LoadQueryStore()
			q := store.Get(args[0])
			if q == nil {
				return fmt.Errorf("query '%s' not found. Use 'query list' to see saved queries", args[0])
			}
			result, err := svc.RunWiql(q.Wiql, top)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
	c.Flags().IntVar(&top, "top", 50, "Maximum results")
	return c
}

func newQuerySaveCmd() *cobra.Command {
	var wiql, desc string

	c := &cobra.Command{
		Use:   "save <name>",
		Short: "Save a WIQL query locally",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if wiql == "" {
				return fmt.Errorf("--wiql is required")
			}
			store := devops.LoadQueryStore()
			store.Add(args[0], wiql, desc)
			if err := store.Save(); err != nil {
				return err
			}
			fmt.Printf("Query '%s' saved successfully.\n", args[0])
			return nil
		},
	}
	c.Flags().StringVar(&wiql, "wiql", "", "WIQL query string (required)")
	c.Flags().StringVar(&desc, "desc", "", "Optional description")
	return c
}

func newQueryListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List saved queries",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			store := devops.LoadQueryStore()
			if len(store.Queries) == 0 {
				fmt.Println("No saved queries. Use 'query save <name> --wiql \"...\"' to create one.")
				return nil
			}
			fmt.Println("Saved queries:")
			for _, q := range store.Queries {
				line := "  " + q.Name
				if q.Description != "" {
					line += " - " + q.Description
				}
				fmt.Println(line)
			}
			return nil
		},
	}
}

func newQueryDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <name>",
		Short: "Delete a saved query",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store := devops.LoadQueryStore()
			if !store.Delete(args[0]) {
				return fmt.Errorf("query '%s' not found", args[0])
			}
			if err := store.Save(); err != nil {
				return err
			}
			fmt.Printf("Query '%s' deleted.\n", args[0])
			return nil
		},
	}
}

func newQuerySharedCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "shared [folder]",
		Short: "List Azure DevOps shared queries",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			folder := ""
			if len(args) > 0 {
				folder = args[0]
			}
			result, err := svc.GetSharedQueries(folder)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}

func newQuerySharedRunCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "shared-run <query-id>",
		Short: "Run a shared query by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := svc.RunSharedQuery(args[0])
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}

func newQueryWiqlCmd() *cobra.Command {
	var top int

	c := &cobra.Command{
		Use:   "wiql <query>",
		Short: "Run a raw WIQL query",
		Long: `Run a raw WIQL query.

Example:
  query wiql "SELECT [System.Id] FROM WorkItems WHERE [System.State] = 'Active'" --top 10`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := svc.RunWiql(args[0], top)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
	c.Flags().IntVar(&top, "top", 50, "Maximum results")
	return c
}
