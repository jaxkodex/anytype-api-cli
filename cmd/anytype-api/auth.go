package main

import (
	"fmt"

	"github.com/jaxkodex/anytype-api-cli/internal/anytype"
	"github.com/jaxkodex/anytype-api-cli/internal/output"
	"github.com/spf13/cobra"
)

func newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Obtain an API key from the local Anytype app",
		Long: `Bootstrap an API key for the Anytype API.

Authentication is a two-step flow against the local Anytype desktop app:

  1. "auth challenge" asks the app to start a challenge. The app pops up a
     4-digit code and the command prints a challenge id.
  2. "auth api-key" exchanges that challenge id and the 4-digit code for an
     API key, which you then export as ANYTYPE_API_KEY for other commands.

These commands talk to the local Anytype app and do not themselves require an
API key.`,
	}

	cmd.AddCommand(newAuthChallengeCmd())
	cmd.AddCommand(newAuthAPIKeyCmd())

	return cmd
}

func newAuthChallengeCmd() *cobra.Command {
	var appName string

	cmd := &cobra.Command{
		Use:   "challenge",
		Short: "Start an authentication challenge",
		Args:  cobra.NoArgs,
		Long: `Start an authentication challenge with the local Anytype app.

The app displays a 4-digit code; this command prints the matching challenge id.
Pass both to "auth api-key" to obtain an API key.`,
		Example: `  # Start a challenge for an app named my-cli
  anytype-api auth challenge --app my-cli`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := anytype.NewUnauthenticatedClient()
			if err != nil {
				return err
			}

			result, err := client.CreateChallenge(cmd.Context(), appName)
			if err != nil {
				return err
			}

			if result.ChallengeId == nil || *result.ChallengeId == "" {
				return fmt.Errorf("server did not return a challenge id")
			}

			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			id := *result.ChallengeId
			detail := output.Detail{Name: "challenge", Fields: []output.Field{
				{Key: "challenge_id", Value: id},
			}}
			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api auth api-key --challenge %s --code <code>` with the 4-digit code shown in the Anytype app", id),
			}
			return output.RenderDetail(cmd.OutOrStdout(), detail, result, opts)
		},
	}

	cmd.Flags().StringVar(&appName, "app", "anytype-api-cli", "Name of the app requesting access")
	addJSONAlias(cmd)

	return cmd
}

func newAuthAPIKeyCmd() *cobra.Command {
	var (
		challengeID string
		code        string
	)

	cmd := &cobra.Command{
		Use:   "api-key",
		Short: "Exchange a challenge and code for an API key",
		Args:  cobra.NoArgs,
		Long: `Exchange a challenge id and the 4-digit code shown in the Anytype app for an
API key.

Run "auth challenge" first to obtain a challenge id, then read the 4-digit code
from the Anytype desktop app. Export the returned key as ANYTYPE_API_KEY so the
other commands can authenticate.`,
		Example: `  # Exchange a challenge for an API key
  anytype-api auth api-key --challenge 67647f... --code 1234

  # Capture the key into the environment
  export ANYTYPE_API_KEY=$(anytype-api auth api-key \
    --challenge 67647f... --code 1234 --json | jq -r .api_key)`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := anytype.NewUnauthenticatedClient()
			if err != nil {
				return err
			}

			result, err := client.CreateAPIKey(cmd.Context(), challengeID, code)
			if err != nil {
				return err
			}

			if result.ApiKey == nil || *result.ApiKey == "" {
				return fmt.Errorf("server did not return an api key")
			}

			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			key := *result.ApiKey
			detail := output.Detail{Name: "api_key", Fields: []output.Field{
				{Key: "api_key", Value: key},
			}}
			opts.Suggestions = []string{
				fmt.Sprintf("Run `export ANYTYPE_API_KEY=%s` so other commands can authenticate", key),
			}
			return output.RenderDetail(cmd.OutOrStdout(), detail, result, opts)
		},
	}

	cmd.Flags().StringVar(&challengeID, "challenge", "", "Challenge id from 'auth challenge' (required)")
	cmd.Flags().StringVar(&code, "code", "", "4-digit code shown in the Anytype app (required)")
	addJSONAlias(cmd)
	cmd.MarkFlagRequired("challenge")
	cmd.MarkFlagRequired("code")

	return cmd
}
