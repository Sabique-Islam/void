package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/Sabique-Islam/void/internal/tools"
	"github.com/Sabique-Islam/void/internal/ui"
)

var toolsCmd = &cobra.Command{
	Use:   "tools",
	Short: "Check and install security CLI tools",
	Long:  "Doctor your hacking toolchain with install guidance.",
}

var toolsDoctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check all registered security tools",
	Run: func(cmd *cobra.Command, args []string) {
		reg, err := tools.Load()
		if err != nil {
			exitErr("load tools", err)
		}
		category, _ := cmd.Flags().GetString("category")

		// Count tools to scan (respect category filter)
		toScan := reg.Tools
		if category != "" {
			toScan = reg.ByCategory(category)
		}

		ui.Banner()
		ui.Title("Toolchain Doctor")

		loader := ui.NewScanLoader("Scanning toolchain", len(toScan))
		loader.Start()

		var results []tools.CheckResult
		if category != "" {
			for i, t := range toScan {
				loader.Update(t.Name, i+1)
				results = append(results, reg.CheckOne(t))
			}
		} else {
			results = reg.CheckAllWithProgress(func(t tools.Tool, index, total int) {
				loader.Update(t.Name, index)
			})
		}
		loader.Finish()

		installed, missing := 0, 0
		var missingList []tools.CheckResult

		currentCat := ""
		for _, r := range results {
			if category != "" && r.Tool.Category != category {
				continue
			}
			if r.Tool.Category != currentCat {
				currentCat = r.Tool.Category
				fmt.Printf("\n%s%s%s\n", ui.Bold, strings.ToUpper(currentCat), ui.Reset)
			}
			if r.Installed {
				installed++
				fmt.Printf("  %s✓%-18s%s %s\n", ui.Green, r.Tool.Name, ui.Reset, ui.Dim+r.Version+ui.Reset)
			} else {
				missing++
				missingList = append(missingList, r)
				fmt.Printf("  %s✗%-18s%s %s\n", ui.Red, r.Tool.Name, ui.Reset, ui.Dim+"not installed"+ui.Reset)
			}
		}

		fmt.Printf("\n%sSummary:%s %d installed, %d missing (OS: %s)\n\n",
			ui.Bold, ui.Reset, installed, missing, tools.OSType())

		if missing > 0 && len(missingList) <= 5 {
			ui.Info("Install guidance for missing tools:")
			for _, r := range missingList {
				ui.MissingTool(r.Tool.Name, r.Tool.Description, r.Tool.Install)
			}
		} else if missing > 0 {
			ui.Info(fmt.Sprintf("Run void tools install <name> for any of the %d missing tools", missing))
		}
	},
}

var toolsCheckCmd = &cobra.Command{
	Use:   "check <tool>",
	Short: "Check if a specific tool is installed",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		reg, err := tools.Load()
		if err != nil {
			exitErr("load tools", err)
		}
		t := reg.ByID(args[0])
		if t == nil {
			for _, tool := range reg.Tools {
				if tool.Name == args[0] {
					t = &tool
					break
				}
			}
		}
		if t == nil {
			exitErr("tool", fmt.Errorf("unknown tool %q", args[0]))
		}
		r := reg.CheckOne(*t)
		if r.Installed {
			ui.Success(fmt.Sprintf("%s is installed — %s", t.Name, r.Version))
		} else {
			ui.MissingTool(t.Name, t.Description, t.Install)
			os.Exit(1)
		}
	},
}

var toolsInstallCmd = &cobra.Command{
	Use:   "install <tool>",
	Short: "Show install instructions for a tool",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		reg, err := tools.Load()
		if err != nil {
			exitErr("load tools", err)
		}
		t := reg.ByID(args[0])
		if t == nil {
			exitErr("tool", fmt.Errorf("unknown tool %q — run void tools list", args[0]))
		}
		ui.MissingTool(t.Name, t.Description, t.Install)
	},
}

var toolsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all registered CLI tools",
	Run: func(cmd *cobra.Command, args []string) {
		reg, err := tools.Load()
		if err != nil {
			exitErr("load tools", err)
		}
		ui.Title("Registered Tools")
		currentCat := ""
		for _, t := range reg.Tools {
			if t.Category != currentCat {
				currentCat = t.Category
				fmt.Printf("\n%s%s%s\n", ui.Bold, strings.ToUpper(currentCat), ui.Reset)
			}
			fmt.Printf("  %-18s %s\n", t.Name, ui.Dim+t.Description+ui.Reset)
		}
	},
}

var toolsRunCmd = &cobra.Command{
	Use:   "run <tool> [-- args...]",
	Short: "Run a tool after checking it's installed",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			exitErr("run", fmt.Errorf("specify a tool name"))
		}
		reg, err := tools.Load()
		if err != nil {
			exitErr("load tools", err)
		}
		t := reg.ByID(args[0])
		if t == nil {
			t = reg.ByID(args[0])
			for _, tool := range reg.Tools {
				if tool.Name == args[0] {
					t = &tool
					break
				}
			}
		}
		if t == nil {
			// Not in registry — try running directly
			runDirect(args[0], args[1:])
			return
		}
		r := reg.CheckOne(*t)
		if !r.Installed {
			ui.MissingTool(t.Name, t.Description, t.Install)
			os.Exit(1)
		}
		toolArgs := args[1:]
		if idx := indexOf(toolArgs, "--"); idx >= 0 {
			toolArgs = toolArgs[idx+1:]
		}
		runDirect(t.Name, toolArgs)
	},
}

func runDirect(name string, args []string) {
	c := exec.Command(name, args...)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		exitErr("run", err)
	}
}

func indexOf(ss []string, s string) int {
	for i, v := range ss {
		if v == s {
			return i
		}
	}
	return -1
}

var toolsSetupScriptCmd = &cobra.Command{
	Use:   "setup-script",
	Short: "Run the bash setup helper script",
	Run: func(cmd *cobra.Command, args []string) {
		script := findScript("setup-tools.sh")
		if script == "" {
			exitErr("setup", fmt.Errorf("setup-tools.sh not found"))
		}
		c := exec.Command("bash", script)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			os.Exit(1)
		}
	},
}

func findScript(name string) string {
	paths := []string{
		filepath.Join("scripts", name),
	}
	dir, _ := os.Getwd()
	for i := 0; i < 5; i++ {
		paths = append(paths, filepath.Join(dir, "scripts", name))
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func init() {
	rootCmd.AddCommand(toolsCmd)
	toolsCmd.AddCommand(toolsDoctorCmd, toolsCheckCmd, toolsInstallCmd, toolsListCmd, toolsRunCmd, toolsSetupScriptCmd)
	toolsDoctorCmd.Flags().StringP("category", "c", "", "filter by category (web, recon, pwn, etc.)")
}
