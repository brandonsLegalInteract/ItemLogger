package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"devops/internal/auth"
	"devops/internal/config"
	"devops/internal/devops"
)

var (
	svc     *devops.Service
	cfgFile string
)

var rootCmd = &cobra.Command{
	Use:   "devops",
	Short: "Azure DevOps CLI — programmatic interface for agents and scripts",
	Long: `DevOps Manager CLI
==================

A command-line interface for Azure DevOps work items, wikis, attachments, and queries.
Designed for use by AI agents and scripts.

Config file: ` + config.DefaultPath() + `
PAT override: DEVOPS_PAT environment variable`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: "+config.DefaultPath()+")")

	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(cfgFile)
		if err != nil {
			return err
		}
		authProvider, err := auth.NewProvider(cfg)
		if err != nil {
			return err
		}
		svc = devops.NewService(cfg, authProvider)
		return nil
	}

	rootCmd.AddCommand(
		newListCmd(),
		newGetCmd(),
		newCreateCmd(),
		newUpdateCmd(),
		newStateCmd(),
		newLinkCmd(),
		newChildrenCmd(),
		newQueryCmd(),
		newSearchCmd(),
		newCommentCmd(),
		newAssignCmd(),
		newUnassignCmd(),
		newAttachmentCmd(),
		newFieldsCmd(),
		newWikiCmd(),
		newUsersCmd(),
		newTeamCmd(),
		newWhoamiCmd(),
	)
}
