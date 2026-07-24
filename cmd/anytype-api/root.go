package main

import (
	"github.com/jaxkodex/anytype-api-cli/internal/anytype"
	"github.com/jaxkodex/anytype-api-cli/internal/output"
	"github.com/spf13/cobra"
)

// version is overridable at build time with -ldflags "-X main.version=...".
var version = "dev"

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "anytype-api",
		Short: "A command line interface for Anytype",
		Long: `anytype-api is a command line interface for the Anytype API.

Authentication uses an API token read from the ANYTYPE_API_KEY environment
variable. The CLI talks to the local Anytype API server (` + "http://127.0.0.1:31009" + `
by default); override it with ANYTYPE_API_URL.`,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	// AXI output controls, shared by every command. TOON is the default
	// (agent-optimized); --format table or json opt into other renderings,
	// and --full disables truncation of long values.
	cmd.PersistentFlags().String("format", "toon", "Output format: toon, table, or json")
	cmd.PersistentFlags().Bool("full", false, "Show complete field values without truncation")

	cmd.AddCommand(newAuthCmd())
	cmd.AddCommand(newSearchCmd())
	cmd.AddCommand(newSpacesCmd())
	cmd.AddCommand(newTypesCmd())
	cmd.AddCommand(newFilesCmd())
	cmd.AddCommand(newListsCmd())
	cmd.AddCommand(newPropertiesCmd())
	cmd.AddCommand(newTagsCmd())
	cmd.AddCommand(newObjectsCmd())

	return cmd
}

// newClient resolves configuration from the environment and builds an
// authenticated API client, shared by all commands.
func newClient() (*anytype.Client, error) {
	cfg, err := anytype.ConfigFromEnv()
	if err != nil {
		return nil, err
	}
	return anytype.NewClient(cfg)
}

// resolveOutput builds output.Options from the shared --format/--full flags.
// A command's legacy --json flag, when present and set, overrides --format for
// backward compatibility.
func resolveOutput(cmd *cobra.Command) (output.Options, error) {
	formatName, _ := cmd.Flags().GetString("format")
	if f := cmd.Flags().Lookup("json"); f != nil && f.Changed {
		formatName = "json"
	}
	format, err := output.ParseFormat(formatName)
	if err != nil {
		return output.Options{}, err
	}
	full, _ := cmd.Flags().GetBool("full")
	return output.Options{Format: format, Full: full}, nil
}

// addJSONAlias registers a hidden, deprecated --json flag that resolveOutput
// treats as "--format json". It keeps pre-AXI scripts working while --format
// becomes the documented control.
func addJSONAlias(cmd *cobra.Command) {
	cmd.Flags().Bool("json", false, "Output raw JSON (deprecated: use --format json)")
	_ = cmd.Flags().MarkHidden("json")
}
