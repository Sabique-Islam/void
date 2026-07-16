package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
	"github.com/Sabique-Islam/void/internal/ui"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Interactive learning path — where to begin",
	Run: func(cmd *cobra.Command, args []string) {
		ui.Banner()
		ui.Box("Welcome to the Void", `There is no roadmap. There is only curiosity.

Phase 1 — Get comfy with computers:
  • void resources open overthewire-bandit
  • void tools doctor
  • Build something dumb (discord bot, scraper, shell script)

Phase 2 — Start breaking things:
  • void resources open portswigger-academy
  • Build a web app with login (feel the insecure shortcuts)
  • void ctf web decode --help

Pick ONE thing. Go deep. Ignore the rest until it taps you on the shoulder.`)
		fmt.Println()
		ui.Info("Starred essentials: void resources list --starred")
		ui.Info("First wargame:     void resources open overthewire-bandit")
		ui.Info("Web security:      void resources open portswigger-academy")
	},
}

var skillCmd = &cobra.Command{
	Use:   "skill",
	Short: "Agent/skill integration guide for Cursor, Claude Code, Copilot",
}

var skillGuideCmd = &cobra.Command{
	Use:   "guide",
	Short: "Print skill invocation guide for AI agents",
	Run: func(cmd *cobra.Command, args []string) {
		ui.Banner()
		fmt.Print(skillGuideText)
	},
}

var skillDoctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Verify Void skill plugin is installed for Cursor",
	Run: func(cmd *cobra.Command, args []string) {
		ui.Banner()
		paths := []string{
			".cursor/skills/void/SKILL.md",
		}
		found := false
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				ui.Success(fmt.Sprintf("Skill found: %s", p))
				found = true
			}
		}
		if !found {
			ui.Error("Void skill not found in .cursor/skills/void/")
			ui.Info("Clone or init the Void repo in your project root")
			os.Exit(1)
		}
		ui.Success("void CLI available for agents")
		ui.Info("Agents should read .cursor/skills/void/SKILL.md")
	},
}

const skillGuideText = `
VOID SKILL — Agent Integration
══════════════════════════════

Cursor / Claude Code / Copilot:
  Invoke: "use the void skill" or "/void"
  Skill path: .cursor/skills/void/SKILL.md

CLI commands agents should use:
  void start                          Learning path overview
  void resources search <query>       Find resources
  void resources info <id>              Resource details
  void tools doctor                     Check toolchain
  void tools check <tool>               Verify single tool
  void ctf decode <string>            Decode CTF strings
  void ctf hash <file>                Identify hash types
  void ctf web headers <url>          Fetch/analyze HTTP headers
  void ctf forensics file <path>      File type + strings + exiftool
  void ctf crypto rsa --help          RSA helper commands
  void ctf osint username <name>      Username enumeration

Workflow for CTF challenges:
  1. void ctf forensics file challenge.bin
  2. void ctf decode "<encoded_string>"
  3. void tools check <needed_tool>
  4. void resources search <category>

Workflow for web vulns:
  1. void ctf web headers https://target
  2. void tools check ffuf sqlmap nuclei
  3. void resources info portswigger-academy

Remember: understand WHY, not just the flag.
`

func init() {
	rootCmd.AddCommand(startCmd, skillCmd)
	skillCmd.AddCommand(skillGuideCmd, skillDoctorCmd)
}

// Ensure exec import used
var _ = exec.Command
