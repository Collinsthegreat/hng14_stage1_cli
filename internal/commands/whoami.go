package commands

import (
	"fmt"

	"github.com/Collinsthegreat/hng14_stage1_cli/internal/auth"
	"github.com/spf13/cobra"
)

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Show current logged in user",
	RunE: func(cmd *cobra.Command, args []string) error {
		creds, err := auth.Load()
		if err != nil {
			return err
		}
		if creds == nil {
			fmt.Println("You are not logged in.")
			return nil
		}

		fmt.Printf("Logged in as: @%s\n", creds.Username)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(whoamiCmd)
}
