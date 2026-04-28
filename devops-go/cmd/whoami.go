package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

func newWhoamiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show authenticated identity and auth mode (pat or oauth)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := svc.GetConnectionData()
			if err != nil {
				return err
			}
			var resp struct {
				AuthenticatedUser struct {
					ProviderDisplayName string `json:"providerDisplayName"`
					CustomDisplayName   string `json:"customDisplayName"`
					Properties          struct {
						Account struct {
							Value string `json:"$value"`
						} `json:"Account"`
					} `json:"properties"`
				} `json:"authenticatedUser"`
			}
			if err := json.Unmarshal([]byte(data), &resp); err != nil {
				return err
			}
			name := resp.AuthenticatedUser.CustomDisplayName
			if name == "" {
				name = resp.AuthenticatedUser.ProviderDisplayName
			}
			fmt.Printf("auth mode: %s\n", svc.AuthMode())
			fmt.Printf("user:      %s\n", name)
			if account := resp.AuthenticatedUser.Properties.Account.Value; account != "" {
				fmt.Printf("account:   %s\n", account)
			}
			return nil
		},
	}
}
