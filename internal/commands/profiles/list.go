package profiles

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/Collinsthegreat/hng14_stage1_cli/internal/api"
	"github.com/Collinsthegreat/hng14_stage1_cli/internal/auth"
	"github.com/spf13/cobra"
)

var (
	gender    string
	country   string
	ageGroup  string
	minAge    int
	maxAge    int
	sortBy    string
	order     string
	page      int
	limit     int
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List profiles with optional filters",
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
		if gender != "" { params.Set("gender", gender) }
		if country != "" { params.Set("country_id", country) }
		if ageGroup != "" { params.Set("age_group", ageGroup) }
		if minAge != 0 { params.Set("min_age", strconv.Itoa(minAge)) }
		if maxAge != 0 { params.Set("max_age", strconv.Itoa(maxAge)) }
		if sortBy != "" { params.Set("sort_by", sortBy) }
		if order != "" { params.Set("order", order) }
		if page != 0 { params.Set("page", strconv.Itoa(page)) }
		if limit != 0 { params.Set("limit", strconv.Itoa(limit)) }

		path := "/api/profiles"
		if len(params) > 0 {
			path += "?" + params.Encode()
		}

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
	listCmd.Flags().StringVar(&gender, "gender", "", "Filter by gender (male/female)")
	listCmd.Flags().StringVar(&country, "country", "", "Filter by country ID (e.g. NG)")
	listCmd.Flags().StringVar(&ageGroup, "age-group", "", "Filter by age group (child/teenager/adult/senior)")
	listCmd.Flags().IntVar(&minAge, "min-age", 0, "Minimum age")
	listCmd.Flags().IntVar(&maxAge, "max-age", 0, "Maximum age")
	listCmd.Flags().StringVar(&sortBy, "sort-by", "", "Sort by field (age/created_at)")
	listCmd.Flags().StringVar(&order, "order", "", "Sort order (asc/desc)")
	listCmd.Flags().IntVar(&page, "page", 1, "Page number")
	listCmd.Flags().IntVar(&limit, "limit", 10, "Items per page")

	ProfilesCmd.AddCommand(listCmd)
}
