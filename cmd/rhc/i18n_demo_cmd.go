package main

import (
	"fmt"

	"github.com/redhatinsights/rhc/internal/i18n"
    "github.com/redhatinsights/rhc/internal/localization"
	"github.com/redhatinsights/rhc/internal/ui"
	"github.com/urfave/cli/v2"
)

// i18nDemoCmd demonstrates the i18n functionality
// This is a POC command to test translation features
var i18nDemoCmd = &cli.Command{
	Name:  "i18n-demo",
	Usage: "Demonstrate internationalization features (POC)",
	Description: `This command demonstrates the i18n functionality for the POC.
It shows various translation patterns including:
  - Simple translations (T)
  - Formatted translations (TF)
  - Plural forms (TN, TNF)
  - Context-aware translations (TC)

Set LANG environment variable to test different locales:
  LANG=es_ES.UTF-8 rhc i18n-demo
  LANG=ja_JP.UTF-8 rhc i18n-demo
`,
	Action: func(c *cli.Context) error {
		fmt.Println("=== i18n POC Demo ===\n")

		// Show current locale
		locale := localization.GetLocale()
		fmt.Printf("Current locale: %s\n\n", locale)

		// Demo 1: Simple translation
		fmt.Println("--- Demo 1: Simple Translation (T) ---")
		fmt.Println(i18n.T("Welcome to Red Hat Connector"))
		fmt.Println(i18n.T("Connected to Red Hat Subscription Management"))
		fmt.Println()

		// Demo 2: Formatted translation
		fmt.Println("--- Demo 2: Formatted Translation (TF) ---")
		hostname := "server01.example.com"
		provider := "Red Hat"
		fmt.Println(i18n.TF("Connecting %v to %v", hostname, provider))
		fmt.Println(i18n.TF("Registration completed for system: %s", hostname))
		fmt.Println()

		// Demo 3: Plural forms
		fmt.Println("--- Demo 3: Plural Forms (TN) ---")
		for _, count := range []int{0, 1, 2, 5} {
			fmt.Printf("%s\n", i18n.TNF("Found %d error", "Found %d errors", count, count))
		}
		fmt.Println()

		// Demo 4: Context-aware translations
		fmt.Println("--- Demo 4: Context-Aware Translation (TC) ---")
		fmt.Printf("Menu item: %s\n", i18n.TC("menu", "File"))
		fmt.Printf("Document type: %s\n", i18n.TC("document", "File"))
		fmt.Println()

		// Demo 5: Using with ui.Printf (rhc style)
		fmt.Println("--- Demo 5: Integration with rhc UI ---")
		ui.Printf("%s[%v] %s\n", ui.Indent.Small, ui.Icons.Ok, i18n.T("System registered successfully"))
		ui.Printf("%s[%v] %s\n", ui.Indent.Small, ui.Icons.Info, i18n.T("Configuring insights-client"))
		ui.Printf("%s[%v] %s\n", ui.Indent.Small, ui.Icons.Error, i18n.T("Cannot connect to remote server"))
		fmt.Println()

		// Demo 6: Error messages
		fmt.Println("--- Demo 6: Error Messages ---")
		errMsg := i18n.TF("cannot connect to Red Hat Subscription Management: %s", "timeout")
		fmt.Printf("Error: %s\n", errMsg)
		fmt.Println()

		// Demo 7: Status messages (real rhc patterns)
		fmt.Println("--- Demo 7: Real rhc Usage Patterns ---")
		features := []string{"content", "analytics", "remote-management"}
		for _, feature := range features {
			fmt.Printf("  %s\n", i18n.TF("Feature '%s' marked enabled", feature))
		}
		fmt.Println()

		fmt.Println(i18n.T("Demo completed successfully"))

		return nil
	},
}
