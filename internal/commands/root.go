package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/Collinsthegreat/hng14_stage1_cli/internal/commands/profiles"
)

var (
	backendURL string
	rootCmd    = &cobra.Command{
		Use:   "insighta",
		Short: "Insighta CLI - Profile Intelligence System",
		Long:  `A globally installable CLI tool for interacting with the Insighta Labs+ platform.`,
	}
)

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&backendURL, "url", "u", "https://hng14-stage1-backend.vercel.app", "Backend API URL")
	rootCmd.AddCommand(profiles.ProfilesCmd)
}
