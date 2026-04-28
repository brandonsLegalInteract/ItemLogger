package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func newWikiCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "wiki <subcommand>",
		Short: "Manage and search wiki pages",
		Long: `Manage and search wiki pages.

Subcommands:
  list                                        List all wikis in project
  pages [path] [--depth N]                    List wiki pages
  get <path>                                  Get page content
  search "term" [--top N]                     Search via Azure DevOps Search API
  tree [path] [--refresh]                     Show full wiki tree (cached 12h)
  grep "term" [path] [--max N] [--refresh]    Search within page content
  create <path> (--content "..." | --file)    Create or update a page
  delete <path> [--comment]                   Delete a page`,
	}
	c.AddCommand(
		newWikiListCmd(),
		newWikiPagesCmd(),
		newWikiGetCmd(),
		newWikiSearchCmd(),
		newWikiTreeCmd(),
		newWikiGrepCmd(),
		newWikiCreateCmd(),
		newWikiDeleteCmd(),
	)
	return c
}

func newWikiListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all wikis in the project",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := svc.GetWikis()
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}

func newWikiPagesCmd() *cobra.Command {
	var depth int

	c := &cobra.Command{
		Use:   "pages [path]",
		Short: "List wiki pages (use --depth 100 for full tree)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := ""
			if len(args) > 0 {
				path = args[0]
			}
			result, err := svc.GetWikiPages(path, depth)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
	c.Flags().IntVar(&depth, "depth", 1, "Recursion depth (1=one level, 100=full tree)")
	return c
}

func newWikiGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <path>",
		Short: "Get wiki page content",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := svc.GetWikiPageContent(args[0])
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
}

func newWikiSearchCmd() *cobra.Command {
	var top int

	c := &cobra.Command{
		Use:   "search <term>",
		Short: "Search wiki pages using Azure DevOps Search API",
		Long: `Search wiki pages using Azure DevOps Search API.
Requires the Azure DevOps Search extension to be enabled.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := svc.SearchWikiPages(args[0], top)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
	c.Flags().IntVar(&top, "top", 20, "Maximum results")
	return c
}

func newWikiTreeCmd() *cobra.Command {
	var refresh bool

	c := &cobra.Command{
		Use:   "tree [path]",
		Short: "Show full wiki tree structure (cached 12h)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := ""
			if len(args) > 0 {
				path = args[0]
			}
			result, err := svc.GetAllWikiPages(path, true, refresh)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
	c.Flags().BoolVar(&refresh, "refresh", false, "Force refresh cache")
	return c
}

func newWikiGrepCmd() *cobra.Command {
	var maxPages int
	var refresh bool

	c := &cobra.Command{
		Use:   "grep <term> [path]",
		Short: "Search within wiki page content",
		Long: `Search within wiki page content.
Downloads pages and searches locally. Results include matching line numbers and previews.`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			term := args[0]
			path := ""
			if len(args) > 1 {
				path = args[1]
			}
			result, err := svc.SearchWikiContent(term, path, maxPages, true, refresh)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
	c.Flags().IntVar(&maxPages, "max", 50, "Maximum pages to search")
	c.Flags().BoolVar(&refresh, "refresh", false, "Force refresh cache")
	return c
}

func newWikiCreateCmd() *cobra.Command {
	var content, filePath, comment string

	c := &cobra.Command{
		Use:   "create <path>",
		Short: "Create or update a wiki page",
		Long: `Create or update a wiki page. Use 'update' as an alias.

One of --content or --file is required.

Examples:
  wiki create /Wiki/NewPage --content "# My Page"
  wiki create /Wiki/NewPage --file content.md --comment "Initial version"`,
		Aliases: []string{"update"},
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if content == "" && filePath == "" {
				return fmt.Errorf("either --content or --file is required")
			}
			if content != "" && filePath != "" {
				return fmt.Errorf("cannot specify both --content and --file")
			}
			if filePath != "" {
				data, err := os.ReadFile(filePath)
				if err != nil {
					return fmt.Errorf("file not found: %s", filePath)
				}
				content = string(data)
			}
			result, err := svc.CreateOrUpdateWikiPage(args[0], content, comment)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
	c.Flags().StringVar(&content, "content", "", "Page content in markdown (inline)")
	c.Flags().StringVar(&filePath, "file", "", "Path to markdown file containing page content")
	c.Flags().StringVar(&comment, "comment", "", "Commit comment")
	return c
}

func newWikiDeleteCmd() *cobra.Command {
	var comment string

	c := &cobra.Command{
		Use:   "delete <path>",
		Short: "Delete a wiki page",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := svc.DeleteWikiPage(args[0], comment)
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
	c.Flags().StringVar(&comment, "comment", "", "Commit comment")
	return c
}
