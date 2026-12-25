package cmd

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/reference"
	"github.com/CalcMark/go-calcmark/v2/impl/interpreter"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
	"github.com/spf13/cobra"
)

var (
	helpShowFunctions   bool
	helpShowConstants   bool
	helpShowFrontmatter bool
	helpShowAll         bool
	helpFormat          string
)

var helpCmd = &cobra.Command{
	Use:   "help [topic]",
	Short: "Show CalcMark reference information",
	Long: `Display CalcMark functions, constants, and frontmatter directives.

Topics:
  functions    All built-in functions with descriptions and usage patterns
  constants    All unit constants grouped by quantity type
  frontmatter  All frontmatter directives with valid options and examples

Use a topic or flag to select what to show. Use --all to show everything.
Add --format json to read any of them from a script or an agent.`,
	// Accept arbitrary args so Cobra doesn't error on unknown subcommand names.
	// This lets `cm help eval` still work via Cobra's default help routing.
	Args:               cobra.ArbitraryArgs,
	DisableFlagParsing: false,
	RunE: func(cmd *cobra.Command, args []string) error {
		// If args provided but not a known topic, delegate to Cobra's
		// default help behavior (show help for that subcommand).
		if len(args) > 0 {
			// Check if arg is a known root subcommand
			sub, _, err := rootCmd.Find(args)
			if err == nil && sub != rootCmd {
				return sub.Help()
			}
		}

		showFuncs := helpShowFunctions || helpShowAll
		showConsts := helpShowConstants || helpShowAll
		showFM := helpShowFrontmatter || helpShowAll

		// If no flags set, show usage
		if !showFuncs && !showConsts && !showFM {
			return cmd.Help()
		}
		return printReference(showFuncs, showConsts, showFM)
	},
}

// printReference prints the chosen topics, as text or as one JSON object.
func printReference(functions, constants, frontmatter bool) error {
	asJSON, err := wantsJSON(helpFormat)
	if err != nil {
		return err
	}
	if asJSON {
		return printJSON(os.Stdout, reference.Of(functions, constants, frontmatter))
	}
	var topics []func()
	if functions {
		topics = append(topics, printFunctions)
	}
	if constants {
		topics = append(topics, printConstants)
	}
	if frontmatter {
		topics = append(topics, printFrontmatter)
	}
	for i, show := range topics {
		if i > 0 {
			fmt.Println()
		}
		show()
	}
	return nil
}

var helpFunctionsCmd = &cobra.Command{
	Use:   "functions",
	Short: "List all CalcMark functions",
	Long:  `List all CalcMark functions with descriptions, synonyms, and usage patterns.`,
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return printReference(true, false, false)
	},
}

var helpConstantsCmd = &cobra.Command{
	Use:   "constants",
	Short: "List all built-in constants",
	Long:  `List all built-in unit constants with descriptions and aliases.`,
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return printReference(false, true, false)
	},
}

var helpFrontmatterCmd = &cobra.Command{
	Use:   "frontmatter",
	Short: "List all frontmatter directives",
	Long:  `List all frontmatter directives with valid options, sub-keys, defaults, and YAML examples.`,
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return printReference(false, false, true)
	},
}

func init() {
	helpCmd.Flags().BoolVar(&helpShowFunctions, "functions", false, "Show functions only")
	helpCmd.Flags().BoolVar(&helpShowConstants, "constants", false, "Show constants only")
	helpCmd.Flags().BoolVar(&helpShowFrontmatter, "frontmatter", false, "Show frontmatter directives only")
	helpCmd.Flags().BoolVar(&helpShowAll, "all", false, "Show all sections")

	helpCmd.PersistentFlags().StringVar(&helpFormat, "format", "text", "Output format: text, json")

	helpCmd.AddCommand(helpFunctionsCmd)
	helpCmd.AddCommand(helpConstantsCmd)
	helpCmd.AddCommand(helpFrontmatterCmd)

	rootCmd.SetHelpCommand(helpCmd)
}

// printFunctions prints all functions grouped by category.
func printFunctions() {
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	defer w.Flush()

	fmt.Fprintln(w, "CalcMark Functions")
	fmt.Fprintln(w)

	// Build NL alias lookup from the spec/features registry
	nlAliases := reference.NaturalForms()

	// Get functions by category
	byCategory := interpreter.GetFunctionsByCategory()

	// Derive category order from registered functions (no hardcoded list to drift)
	categoryOrder := interpreter.GetCategoryOrder()

	for _, category := range categoryOrder {
		functions, ok := byCategory[category]
		if !ok || len(functions) == 0 {
			continue
		}

		fmt.Fprintf(w, "%s\n", category)
		fmt.Fprintln(w, strings.Repeat("-", len(category)))

		for _, fn := range functions {
			// Print function name with synonyms
			name := fn.Name
			if len(fn.Synonyms) > 0 {
				name = fmt.Sprintf("%s (%s)", fn.Name, strings.Join(fn.Synonyms, ", "))
			}
			fmt.Fprintf(w, "  %s\n", name)
			fmt.Fprintf(w, "    %s\n", fn.Description)
			fmt.Fprintf(w, "    Usage: %s\n", fn.Signature)

			// Print NL syntax if available
			if aliases, ok := nlAliases[fn.Name]; ok {
				for _, nl := range aliases {
					fmt.Fprintf(w, "    NL:    %s\n", nl)
				}
			}
			fmt.Fprintln(w)
		}
	}
}

// printConstants prints all unit constants grouped by quantity type.
func printConstants() {
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	defer w.Flush()

	fmt.Fprintln(w, "CalcMark Unit Constants")
	fmt.Fprintln(w)

	unitList := reference.Units()

	// Group by Quantity
	byQuantity := make(map[string][]units.UnitMapping)
	for _, u := range unitList {
		byQuantity[u.Quantity] = append(byQuantity[u.Quantity], u)
	}

	// Get sorted quantity names
	quantities := make([]string, 0, len(byQuantity))
	for q := range byQuantity {
		quantities = append(quantities, q)
	}
	sort.Strings(quantities)

	for _, quantity := range quantities {
		unitGroup := byQuantity[quantity]

		fmt.Fprintf(w, "%s\n", quantity)
		fmt.Fprintln(w, strings.Repeat("-", len(quantity)))

		for _, u := range unitGroup {
			// Print canonical name with symbol
			name := fmt.Sprintf("%s (%s)", u.Canonical, u.Symbol)
			fmt.Fprintf(w, "  %s\n", name)
			fmt.Fprintf(w, "    %s\n", u.Description)

			// Print aliases (excluding canonical and symbol which are already shown)
			aliases := reference.OtherNames(u)
			if len(aliases) > 0 {
				fmt.Fprintf(w, "    Aliases: %s\n", strings.Join(aliases, ", "))
			}
			fmt.Fprintln(w)
		}
	}
}

// printFrontmatter prints all frontmatter directives with verbose YAML examples.
func printFrontmatter() {
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	defer w.Flush()

	fmt.Fprintln(w, "CalcMark Frontmatter Directives")
	fmt.Fprintln(w)

	categories := units.Categories()

	// exchange
	fmt.Fprintln(w, "exchange")
	fmt.Fprintln(w, "--------")
	fmt.Fprintln(w, "  Define currency conversion rates.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "    exchange:")
	fmt.Fprintln(w, "      USD_EUR: 0.92")
	fmt.Fprintln(w, "      EUR_GBP: 0.86")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  Keys: FROM_TO format, 3-letter ISO 4217 codes")
	fmt.Fprintln(w, "  Values: positive numbers (exchange rate)")
	fmt.Fprintln(w)

	// globals
	fmt.Fprintln(w, "globals")
	fmt.Fprintln(w, "-------")
	fmt.Fprintln(w, "  Define document-wide variables.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "    globals:")
	fmt.Fprintln(w, "      tax_rate: 0.32")
	fmt.Fprintln(w, "      base_price: $100")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  Values are CalcMark expressions evaluated before the document body.")
	fmt.Fprintln(w, "  Reference in expressions with @name (e.g., @tax_rate), short for @globals.name.")
	fmt.Fprintln(w)

	// scale
	fmt.Fprintln(w, "scale")
	fmt.Fprintln(w, "-----")
	fmt.Fprintln(w, "  Multiply quantity results by a factor. Requires unit_categories.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  Simple form:")
	fmt.Fprintln(w, "    scale: 2")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  Map form (filter by category):")
	fmt.Fprintln(w, "    scale:")
	fmt.Fprintln(w, "      factor: 4")
	fmt.Fprintln(w, "      unit_categories: [Length, Mass]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  Options:")
	fmt.Fprintln(w, "    factor           Number (required). Multiplier for quantities.")
	fmt.Fprintln(w, "    unit_categories  List. Categories to scale (required for scaling to occur).")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  Valid categories:")
	for _, cat := range categories {
		fmt.Fprintf(w, "    - %s\n", cat)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  Scaling is explicit: nothing scales without unit_categories.")
	fmt.Fprintln(w, "  Use [All] to scale every category.")
	fmt.Fprintln(w, "  Custom scales units not in the standard library (e.g., bananas, eggs).")
	fmt.Fprintln(w, "  Each category only scales when explicitly listed in unit_categories.")
	fmt.Fprintln(w, "  Reference the scale factor in expressions with @scale.")
	fmt.Fprintln(w)

	// convert_to
	fmt.Fprintln(w, "convert_to")
	fmt.Fprintln(w, "----------")
	fmt.Fprintln(w, "  Convert quantity results to a measurement system.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  Simple form:")
	fmt.Fprintln(w, "    convert_to: si")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  Map form (filter by category):")
	fmt.Fprintln(w, "    convert_to:")
	fmt.Fprintln(w, "      system: imperial")
	fmt.Fprintln(w, "      unit_categories: [Length]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  Options:")
	fmt.Fprintln(w, "    system           si or imperial (required).")
	fmt.Fprintln(w, "    unit_categories  List (optional). Limit conversion to these categories.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  Valid categories:")
	for _, cat := range categories {
		fmt.Fprintf(w, "    - %s\n", cat)
	}
	fmt.Fprintln(w)

	for _, key := range document.Registry {
		if !describedAbove[key.Name] {
			printFrontmatterKey(w, key)
		}
	}
}

// describedAbove lists the keys printFrontmatter writes out by hand, with
// examples. Every other key is described from the registry.
var describedAbove = map[string]bool{"exchange": true, "globals": true, "scale": true, "convert_to": true}

func printFrontmatterKey(w io.Writer, key document.RegisteredKey) {
	fmt.Fprintln(w, key.Name)
	fmt.Fprintln(w, strings.Repeat("-", len(key.Name)))
	fmt.Fprintf(w, "  %s\n", key.Doc)
	if len(key.EnumValues) > 0 {
		fmt.Fprintf(w, "  Values: %s\n", strings.Join(key.EnumValues, ", "))
	}
	for _, field := range key.Fields {
		fmt.Fprintf(w, "\n  %s: %s\n", field.Name, field.Doc)
		for _, o := range field.Options {
			fmt.Fprintf(w, "    - %s: %s\n", o.Value, o.Doc)
		}
	}
	fmt.Fprintln(w)
}
