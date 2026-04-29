package profiles

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/Collinsthegreat/hng14_stage1_cli/internal/api"
	"github.com/Collinsthegreat/hng14_stage1_cli/internal/auth"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search profiles using natural language",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		creds, err := auth.Load()
		if err != nil {
			return err
		}
		if creds == nil {
			return fmt.Errorf("not logged in. Run 'insighta login' first")
		}

		backendURL, _ := cmd.Flags().GetString("url")
		client := api.New(backendURL, creds)

		params := url.Values{}
		params.Set("q", args[0])

		path := "/api/profiles/search?" + params.Encode()
		data, status, err := client.Get(path)
		if err != nil {
			return err
		}

		if status != 200 {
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
	ProfilesCmd.AddCommand(searchCmd)
}
