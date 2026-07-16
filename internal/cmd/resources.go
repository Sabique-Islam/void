package cmd

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"github.com/Sabique-Islam/void/internal/resources"
	"github.com/Sabique-Islam/void/internal/ui"
)

var resourcesCmd = &cobra.Command{
	Use:   "resources",
	Short: "Browse the Void resource catalog",
	Long:  "All learning resources, platforms, tools, and communities curated for Void.",
}

var resourcesListCmd = &cobra.Command{
	Use:   "list [category]",
	Short: "List resources by category",
	Run: func(cmd *cobra.Command, args []string) {
		cat, err := resources.Load()
		if err != nil {
			exitErr("load catalog", err)
		}
		starredOnly, _ := cmd.Flags().GetBool("starred")

		ui.Banner()
		if starredOnly {
			ui.Title("★ Starred Resources")
			for _, r := range cat.Starred() {
				printResource(r, cat)
			}
			return
		}

		if len(args) > 0 {
			catID := args[0]
			c := cat.CategoryByID(catID)
			if c == nil {
				exitErr("category", fmt.Errorf("unknown category %q — run void resources categories", catID))
			}
			ui.CategoryHeader(c.Emoji, c.Name, c.Description)
			for _, r := range cat.ByCategory(catID) {
				printResource(r, cat)
			}
			return
		}

		ui.Title("Void Resource Catalog")
		for _, c := range cat.Categories {
			items := cat.ByCategory(c.ID)
			if len(items) == 0 {
				continue
			}
			ui.CategoryHeader(c.Emoji, c.Name, fmt.Sprintf("%d resources", len(items)))
			for _, r := range items {
				printResourceBrief(r)
			}
		}
	},
}

var resourcesSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search resources by name, description, or type",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cat, err := resources.Load()
		if err != nil {
			exitErr("load catalog", err)
		}
		query := strings.Join(args, " ")
		results := cat.Search(query)
		ui.Title(fmt.Sprintf("Search: %q (%d results)", query, len(results)))
		if len(results) == 0 {
			ui.Warn("No matches. Try void resources list")
			return
		}
		for _, r := range results {
			printResource(r, cat)
		}
	},
}

var resourcesInfoCmd = &cobra.Command{
	Use:   "info <id>",
	Short: "Show details for a resource",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cat, err := resources.Load()
		if err != nil {
			exitErr("load catalog", err)
		}
		r := cat.ByID(args[0])
		if r == nil {
			results := cat.Search(args[0])
			if len(results) == 1 {
				r = &results[0]
			} else {
				exitErr("resource", fmt.Errorf("not found: %q", args[0]))
			}
		}
		ui.Banner()
		star := ""
		if r.Starred {
			star = ui.Star() + " "
		}
		ui.Box(star+r.Name, fmt.Sprintf(
			"Category: %s\nType:     %s\nURL:      %s\n\n%s",
			r.Category, r.Type, r.URL, r.Description,
		))
		if r.CLITool != "" {
			ui.Info(fmt.Sprintf("Linked CLI tool: void tools check %s", r.CLITool))
		}
	},
}

var resourcesOpenCmd = &cobra.Command{
	Use:   "open <id>",
	Short: "Open resource URL in browser",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cat, err := resources.Load()
		if err != nil {
			exitErr("load catalog", err)
		}
		r := cat.ByID(args[0])
		if r == nil {
			exitErr("resource", fmt.Errorf("not found: %q", args[0]))
		}
		openURL(r.URL)
		ui.Success(fmt.Sprintf("Opened %s", r.Name))
	},
}

var resourcesCategoriesCmd = &cobra.Command{
	Use:   "categories",
	Short: "List all resource categories",
	Run: func(cmd *cobra.Command, args []string) {
		cat, err := resources.Load()
		if err != nil {
			exitErr("load catalog", err)
		}
		ui.Title("Categories")
		var rows [][]string
		for _, c := range cat.Categories {
			count := len(cat.ByCategory(c.ID))
			rows = append(rows, []string{c.ID, c.Emoji + " " + c.Name, fmt.Sprintf("%d", count)})
		}
		ui.Table([]string{"ID", "Name", "Count"}, rows)
	},
}

func printResourceBrief(r resources.Resource) {
	star := "  "
	if r.Starred {
		star = ui.Star() + " "
	}
	fmt.Printf("  %s%s%s  %s\n", star, ui.Cyan, r.Name, ui.Reset)
	fmt.Printf("    %s%s\n", ui.Dim, r.Description)
}

func printResource(r resources.Resource, cat *resources.Catalog) {
	star := ""
	if r.Starred {
		star = ui.Star() + " "
	}
	c := cat.CategoryByID(r.Category)
	catName := r.Category
	if c != nil {
		catName = c.Emoji + " " + c.Name
	}
	fmt.Printf("\n%s%s%s%s\n", ui.Bold, star, r.Name, ui.Reset)
	fmt.Printf("  %s[%s] [%s]%s\n", ui.Dim, catName, r.Type, ui.Reset)
	fmt.Printf("  %s\n", r.Description)
	fmt.Printf("  %s%s%s\n", ui.Cyan, r.URL, ui.Reset)
	fmt.Printf("  %svoid resources info %s%s\n", ui.Dim, r.ID, ui.Reset)
}

func openURL(url string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	_ = c.Run()
}

func init() {
	rootCmd.AddCommand(resourcesCmd)
	resourcesCmd.AddCommand(resourcesListCmd, resourcesSearchCmd, resourcesInfoCmd, resourcesOpenCmd, resourcesCategoriesCmd)
	resourcesListCmd.Flags().BoolP("starred", "s", false, "show only starred resources")
}
