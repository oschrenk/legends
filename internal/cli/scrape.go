package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/oschrenk/legends/internal/scraper"
	"github.com/spf13/cobra"
)

var scrapeFlags struct {
	jsonOutput bool
	withURL    bool
}

func init() {
	scrapeCmd.Flags().BoolVar(&scrapeFlags.jsonOutput, "json", false, "Output as JSON")
	scrapeCmd.Flags().BoolVar(&scrapeFlags.withURL, "with-url", false, "Include URL column in text output")
	rootCmd.AddCommand(scrapeCmd)
}

var scrapeCmd = &cobra.Command{
	Use:   "scrape",
	Short: "Scrape new arrivals from Legends Game Store",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		products, err := scraper.FetchNewArrivals()
		if err != nil {
			return fmt.Errorf("scrape: %w", err)
		}

		if scrapeFlags.jsonOutput {
			return printJSON(products)
		}
		return printText(products, scrapeFlags.withURL)
	},
}

func printJSON(products []scraper.Product) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(products)
}

func printText(products []scraper.Product, withURL bool) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	if withURL {
		fmt.Fprintln(w, "NAME\tPRICE\tSTATUS\tURL")
	} else {
		fmt.Fprintln(w, "NAME\tPRICE\tSTATUS")
	}
	for _, p := range products {
		status := "in stock"
		if !p.InStock {
			status = "out of stock"
		}
		if withURL {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", p.Name, p.Price, status, p.URL)
		} else {
			fmt.Fprintf(w, "%s\t%s\t%s\n", p.Name, p.Price, status)
		}
	}
	return w.Flush()
}
