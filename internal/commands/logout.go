package commands

import (
	"fmt"

	"github.com/Collinsthegreat/hng14_stage1_cli/internal/api"
	"github.com/Collinsthegreat/hng14_stage1_cli/internal/auth"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Log out and remove local credentials",
	RunE: func(cmd *cobra.Command, args []string) error {
		creds, err := auth.Load()
		if err != nil {
			return err
		}
		if creds == nil {
			fmt.Println("You are not logged in.")
			return nil
		}

		client := api.New(backendURL, creds)
		_, _, _ = client.PostPublic("/auth/logout", map[string]string{
			"refresh_token": creds.RefreshToken,
		})

		if err := auth.Clear(); err != nil {
			return err
		}

		fmt.Println("Successfully logged out.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}
