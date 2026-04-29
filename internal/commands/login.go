package commands

import (
	"fmt"

	"github.com/Collinsthegreat/hng14_stage1_cli/internal/auth"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with GitHub",
	RunE: func(cmd *cobra.Command, args []string) error {
		creds, err := auth.Login(backendURL)
		if err != nil {
			return err
		}
		fmt.Printf("\nSuccessfully logged in as @%s!\n", creds.Username)
		fmt.Printf("Credentials saved to: %s\n", auth.Path())
		return nil
	},
}

func init() {
	rootCmd.AddCommand(loginCmd)
}
