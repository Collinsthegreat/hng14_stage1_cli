package profiles

import (
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/Collinsthegreat/hng14_stage1_cli/internal/api"
	"github.com/Collinsthegreat/hng14_stage1_cli/internal/auth"
	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export profiles to CSV",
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
		params.Set("format", format)
		if gender != "" { params.Set("gender", gender) }
		if country != "" { params.Set("country_id", country) }
		// other filters can be added here...

		path := "/api/profiles/export?" + params.Encode()
		data, status, err := client.Get(path)
		if err != nil {
			return err
		}

		if status != 200 {
			return fmt.Errorf("API error (%d): %s", status, string(data))
		}

		filename := fmt.Sprintf("export_%d.csv", time.Now().Unix())
		if err := os.WriteFile(filename, data, 0644); err != nil {
			return err
		}

		fmt.Printf("Successfully exported to %s\n", filename)
		return nil
	},
}

var format string

func init() {
	exportCmd.Flags().StringVar(&format, "format", "csv", "Export format (csv)")
	ProfilesCmd.AddCommand(exportCmd)
}
