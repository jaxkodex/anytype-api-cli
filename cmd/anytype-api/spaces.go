package main

import (
	"fmt"

	"github.com/jaxkodex/anytype-api-cli/internal/anytype"
	"github.com/jaxkodex/anytype-api-cli/internal/api"
	"github.com/jaxkodex/anytype-api-cli/internal/output"
	"github.com/spf13/cobra"
)

// spacesDefaultFields is the minimal list schema (AXI principle 2). Extra
// columns are opt-in via --fields.
var spacesDefaultFields = []string{"name", "network", "id"}

func newSpacesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "spaces",
		Short: "Manage the spaces accessible to you",
		Long: `Work with the spaces (workspaces) accessible to the authenticated user.

A space groups objects, types and lists together. Use these subcommands to list
your spaces, inspect a single one, or create and update spaces.

Running "spaces" with no subcommand lists your spaces.`,
		Args: cobra.NoArgs,
		// Content first (AXI principle 8): the bare command shows live data.
		RunE: func(cmd *cobra.Command, args []string) error {
			return listSpaces(cmd, 100, 0, spacesDefaultFields)
		},
	}

	cmd.AddCommand(newSpacesListCmd())
	cmd.AddCommand(newSpacesGetCmd())
	cmd.AddCommand(newSpacesCreateCmd())
	cmd.AddCommand(newSpacesUpdateCmd())

	return cmd
}

func newSpacesListCmd() *cobra.Command {
	var (
		limit  int
		offset int
		fields []string
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the spaces accessible to you",
		Args:  cobra.NoArgs,
		Example: `  # List every space you can access (TOON)
  anytype-api spaces list

  # Human-friendly table
  anytype-api spaces list --format table

  # Add extra columns
  anytype-api spaces list --fields description,gateway`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return listSpaces(cmd, limit, offset, fields)
		},
	}

	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of results to return (max 1000)")
	cmd.Flags().IntVar(&offset, "offset", 0, "Number of results to skip")
	cmd.Flags().StringSliceVar(&fields, "fields", spacesDefaultFields, "Columns to include")
	addJSONAlias(cmd)

	return cmd
}

// listSpaces is shared by the list subcommand and the content-first parent.
func listSpaces(cmd *cobra.Command, limit, offset int, fields []string) error {
	if len(fields) == 0 {
		fields = spacesDefaultFields
	}

	opts, err := resolveOutput(cmd)
	if err != nil {
		return err
	}

	client, err := newClient()
	if err != nil {
		return err
	}

	result, err := client.ListSpaces(cmd.Context(), anytype.ListSpacesOptions{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return err
	}

	spaces := deref(result.Data)
	list := output.List{Name: "spaces", Fields: fields}
	for _, s := range spaces {
		row := make([]string, len(fields))
		for i, f := range fields {
			row[i] = spaceField(s, f)
		}
		list.Rows = append(list.Rows, row)
	}

	if p := result.Pagination; p != nil {
		list.Total = derefInt(p.Total)
		list.HasMore = derefBool(p.HasMore)
		if list.HasMore {
			list.NextPageHint = fmt.Sprintf("--offset %d", derefInt(p.Offset)+len(spaces))
		}
	} else {
		list.Total = len(spaces)
	}

	opts.Suggestions = []string{
		"Run `anytype-api spaces get <id>` to inspect one space",
		"Run `anytype-api spaces create --name \"...\"` to add a space",
	}
	return output.RenderList(cmd.OutOrStdout(), list, result, opts)
}

func newSpacesGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get [space-id]",
		Short: "Show a single space by id",
		Args:  cobra.ExactArgs(1),
		Example: `  # Show one space's details
  anytype-api spaces get bafyre...`,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.GetSpace(cmd.Context(), args[0])
			if err != nil {
				return err
			}

			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api spaces update %s --name \"...\"` to rename it", args[0]),
				fmt.Sprintf("Run `anytype-api objects list --space %s` to list its objects", args[0]),
			}
			return output.RenderDetail(cmd.OutOrStdout(), spaceDetail(result), result, opts)
		},
	}

	addJSONAlias(cmd)
	return cmd
}

func newSpacesCreateCmd() *cobra.Command {
	var (
		file        string
		name        string
		description string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new space",
		Args:  cobra.NoArgs,
		Long: `Create a new space.

The space definition may be supplied as a JSON payload via --file (use "-" to
read from stdin) and/or with the convenience flags below. Flags take precedence
over fields in the payload, so you can use a file as a template and tweak it.

A space requires a name.`,
		Example: `  # Create a space with convenience flags
  anytype-api spaces create --name "My space" --description "Notes and tasks"

  # Create from a JSON payload on stdin
  cat space.json | anytype-api spaces create --file -`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var body api.CreateSpaceRequest
			if file != "" {
				if err := readPayload(cmd, file, &body); err != nil {
					return err
				}
			}

			if name != "" {
				body.Name = name
			}
			if cmd.Flags().Changed("description") {
				body.Description = &description
			}

			if body.Name == "" {
				return fmt.Errorf("a name is required: pass --name or include it in --file")
			}

			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.CreateSpace(cmd.Context(), body)
			if err != nil {
				return err
			}

			if id := spaceID(result); id != "" {
				opts.Suggestions = []string{
					fmt.Sprintf("Run `anytype-api spaces get %s` to inspect it", id),
				}
			}
			return output.RenderDetail(cmd.OutOrStdout(), spaceDetail(result), result, opts)
		},
	}

	cmd.Flags().StringVarP(&file, "file", "f", "", `JSON payload file ("-" for stdin)`)
	cmd.Flags().StringVar(&name, "name", "", "Name of the space")
	cmd.Flags().StringVar(&description, "description", "", "Description of the space")
	addJSONAlias(cmd)

	return cmd
}

func newSpacesUpdateCmd() *cobra.Command {
	var (
		file        string
		name        string
		description string
	)

	cmd := &cobra.Command{
		Use:   "update [space-id]",
		Short: "Update an existing space",
		Args:  cobra.ExactArgs(1),
		Long: `Update the name and/or description of an existing space.

Provide changes as a JSON payload via --file (use "-" for stdin) and/or with the
convenience flags below. Flags take precedence over fields in the payload.`,
		Example: `  # Rename a space
  anytype-api spaces update bafyre... --name "New name"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var body api.UpdateSpaceRequest
			if file != "" {
				if err := readPayload(cmd, file, &body); err != nil {
					return err
				}
			}

			if name != "" {
				body.Name = &name
			}
			if cmd.Flags().Changed("description") {
				body.Description = &description
			}

			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.UpdateSpace(cmd.Context(), args[0], body)
			if err != nil {
				return err
			}

			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api spaces get %s` to confirm the change", args[0]),
			}
			return output.RenderDetail(cmd.OutOrStdout(), spaceDetail(result), result, opts)
		},
	}

	cmd.Flags().StringVarP(&file, "file", "f", "", `JSON payload file ("-" for stdin)`)
	cmd.Flags().StringVar(&name, "name", "", "New name of the space")
	cmd.Flags().StringVar(&description, "description", "", "New description of the space")
	addJSONAlias(cmd)

	return cmd
}

// spaceField extracts a single column value from a space by field name.
func spaceField(s api.Space, field string) string {
	switch field {
	case "name":
		return deref(s.Name)
	case "network":
		return deref(s.NetworkId)
	case "id":
		return deref(s.Id)
	case "description":
		return deref(s.Description)
	case "gateway":
		return deref(s.GatewayUrl)
	default:
		return ""
	}
}

// spaceDetail builds the detail view for a single-space response. An empty
// Fields slice signals "not found" to the renderer (AXI principle 5).
func spaceDetail(result *api.SpaceResponse) output.Detail {
	d := output.Detail{Name: "space"}
	if result == nil || result.Space == nil {
		return d
	}
	s := result.Space
	d.Fields = []output.Field{
		{Key: "name", Value: deref(s.Name)},
		{Key: "description", Value: deref(s.Description)},
		{Key: "network", Value: deref(s.NetworkId)},
		{Key: "gateway", Value: deref(s.GatewayUrl)},
		{Key: "id", Value: deref(s.Id)},
	}
	return d
}

func spaceID(result *api.SpaceResponse) string {
	if result == nil || result.Space == nil {
		return ""
	}
	return deref(result.Space.Id)
}
