package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/Sabique-Islam/void/internal/ui"
)

var (
	rootDir string
	noColor bool
)

var rootCmd = &cobra.Command{
	Use:   "void",
	Short: "Curiosity-driven offensive security toolkit",
	Long: `Void — the anti-roadmap for hackers.

Browse curated resources, check your toolchain, run CTF helpers,
and learn by building. No notion templates. Just curiosity.

Use with Cursor/Claude Code: invoke the void skill or run void skill guide`,
	Run: func(cmd *cobra.Command, args []string) {
		ui.Banner()
		ui.Info("Run void --help to explore commands")
		ui.Info("Quick start: void start")
		ui.Info("Check tools:  void tools doctor")
		ui.Info("Resources:    void resources list")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "disable colored output")
	rootCmd.PersistentPreRun = func(cmd *cobra.Command, args []string) {
		if noColor {
			ui.DisableColor()
		}
	}
}

func exitErr(msg string, err error) {
	ui.Error(fmt.Sprintf("%s: %v", msg, err))
	os.Exit(1)
}
