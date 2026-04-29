package profiles

import (
	"encoding/json"
	"fmt"

	"github.com/Collinsthegreat/hng14_stage1_cli/internal/api"
	"github.com/Collinsthegreat/hng14_stage1_cli/internal/auth"
	"github.com/spf13/cobra"
)

var name string

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new profile",
	RunE: func(cmd *cobra.Command, args []string) error {
		if name == "" {
			return fmt.Errorf("--name is required")
		}

		creds, err := auth.Load()
		if err != nil {
			return err
		}
		if creds == nil {
			return fmt.Errorf("not logged in. Run 'insighta login' first")
		}

		backendURL, _ := cmd.Flags().GetString("url")
		client := api.New(backendURL, creds)

		body := map[string]string{"name": name}
		data, status, err := client.Post("/api/profiles", body)
		if err != nil {
			return err
		}

		if status != 201 && status != 200 {
			return fmt.Errorf("API error (%d): %s", status, string(data))
		}

		var result map[string]interface{}
		if err := json.Unmarshal(data, &result); err != nil {
			return err
		}

		formatted, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(formatted))
		return nil
	},
}

func init() {
	createCmd.Flags().StringVar(&name, "name", "", "Name for the new profile")
	ProfilesCmd.AddCommand(createCmd)
}
