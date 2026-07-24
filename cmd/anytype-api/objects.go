package main

import (
	"fmt"

	"github.com/jaxkodex/anytype-api-cli/internal/anytype"
	"github.com/jaxkodex/anytype-api-cli/internal/api"
	"github.com/jaxkodex/anytype-api-cli/internal/output"
	"github.com/spf13/cobra"
)

func newObjectsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "objects",
		Short: "Work with the objects stored in a space",
		Long: `Work with the objects (pages, notes, tasks, ...) stored within a space.

Objects are scoped to a space, so every subcommand requires a --space id. List
the spaces accessible to you in the Anytype app, or via the API, to find one.`,
	}

	cmd.AddCommand(newObjectsListCmd())
	cmd.AddCommand(newObjectsGetCmd())
	cmd.AddCommand(newObjectsCreateCmd())
	cmd.AddCommand(newObjectsUpdateCmd())
	cmd.AddCommand(newObjectsDeleteCmd())

	return cmd
}

func newObjectsListCmd() *cobra.Command {
	var (
		spaceID string
		limit   int
		offset  int
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the objects in a space",
		Args:  cobra.NoArgs,
		Example: `  # List objects in a space
  anytype-api objects list --space bafyre...

  # Emit raw JSON for scripting
  anytype-api objects list --space bafyre... --format json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.ListSpaceObjects(cmd.Context(), anytype.ListSpaceObjectsOptions{
				SpaceID: spaceID,
				Limit:   limit,
				Offset:  offset,
			})
			if err != nil {
				return err
			}

			objects := deref(result.Data)
			list := output.List{Name: "objects", Fields: []string{"name", "type", "id"}}
			for _, o := range objects {
				typeName := "-"
				if o.Type != nil {
					typeName = orDash(deref(o.Type.Name))
				}
				list.Rows = append(list.Rows, []string{
					orDash(deref(o.Name)),
					typeName,
					deref(o.Id),
				})
			}

			if p := result.Pagination; p != nil {
				list.Total = derefInt(p.Total)
				list.HasMore = derefBool(p.HasMore)
				if list.HasMore {
					list.NextPageHint = fmt.Sprintf("--offset %d", derefInt(p.Offset)+len(objects))
				}
			} else {
				list.Total = len(objects)
			}

			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api objects get <id> --space %s` to open one", spaceID),
			}
			return output.RenderList(cmd.OutOrStdout(), list, result, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id to list objects from (required)")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of results to return (max 1000)")
	cmd.Flags().IntVar(&offset, "offset", 0, "Number of results to skip")
	addJSONAlias(cmd)
	cmd.MarkFlagRequired("space")

	return cmd
}

func newObjectsGetCmd() *cobra.Command {
	var spaceID string

	cmd := &cobra.Command{
		Use:   "get [object-id]",
		Short: "Show a single object by id",
		Args:  cobra.ExactArgs(1),
		Example: `  # Show one object's details
  anytype-api objects get bafyre... --space bafyre...`,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.GetObject(cmd.Context(), spaceID, args[0])
			if err != nil {
				return err
			}

			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api objects update %s --space %s --name \"...\"` to change it", args[0], spaceID),
				fmt.Sprintf("Run `anytype-api objects delete %s --space %s` to archive it", args[0], spaceID),
			}
			return output.RenderDetail(cmd.OutOrStdout(), objectDetail(result), result, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id the object belongs to (required)")
	addJSONAlias(cmd)
	cmd.MarkFlagRequired("space")

	return cmd
}

func newObjectsCreateCmd() *cobra.Command {
	var (
		spaceID string
		file    string
		typeKey string
		name    string
		body    string
		icon    string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new object in a space",
		Args:  cobra.NoArgs,
		Long: `Create a new object in a space.

The object definition may be supplied as a JSON payload via --file (use "-" to
read from stdin) and/or with the convenience flags below. Flags take precedence
over fields in the payload, so you can use a file as a template and tweak it.

An object requires a type key (see "anytype-api types list" for the keys of the
types defined in a space).`,
		Example: `  # Create an object with convenience flags
  anytype-api objects create --space bafyre... \
    --type-key page --name "My page" --icon 📄

  # Create from a JSON payload on stdin
  cat object.json | anytype-api objects create --space bafyre... --file -`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var reqBody api.CreateObjectRequest
			if file != "" {
				if err := readPayload(cmd, file, &reqBody); err != nil {
					return err
				}
			}

			if typeKey != "" {
				reqBody.TypeKey = typeKey
			}
			if name != "" {
				reqBody.Name = &name
			}
			if body != "" {
				reqBody.Body = &body
			}
			if icon != "" {
				ic, err := emojiIcon(icon)
				if err != nil {
					return err
				}
				reqBody.Icon = ic
			}

			if reqBody.TypeKey == "" {
				return fmt.Errorf("a type key is required: pass --type-key or include it in --file")
			}

			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.CreateObject(cmd.Context(), spaceID, reqBody)
			if err != nil {
				return err
			}

			if id := objectID(result); id != "" {
				opts.Suggestions = []string{
					fmt.Sprintf("Run `anytype-api objects get %s --space %s` to inspect it", id, spaceID),
				}
			}
			return output.RenderDetail(cmd.OutOrStdout(), objectDetail(result), result, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id to create the object in (required)")
	cmd.Flags().StringVarP(&file, "file", "f", "", `JSON payload file ("-" for stdin)`)
	cmd.Flags().StringVar(&typeKey, "type-key", "", "Key of the type of object to create")
	cmd.Flags().StringVar(&name, "name", "", "Name of the object")
	cmd.Flags().StringVar(&body, "body", "", "Markdown body of the object")
	cmd.Flags().StringVar(&icon, "icon", "", "Emoji icon for the object")
	addJSONAlias(cmd)
	cmd.MarkFlagRequired("space")

	return cmd
}

func newObjectsUpdateCmd() *cobra.Command {
	var (
		spaceID  string
		file     string
		typeKey  string
		name     string
		markdown string
		icon     string
	)

	cmd := &cobra.Command{
		Use:   "update [object-id]",
		Short: "Update an existing object",
		Args:  cobra.ExactArgs(1),
		Long: `Update an existing object. Only the fields you supply are changed.

Provide changes as a JSON payload via --file (use "-" for stdin) and/or with the
convenience flags below. Flags take precedence over fields in the payload.`,
		Example: `  # Rename an object
  anytype-api objects update bafyre... --space bafyre... --name "New name"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var reqBody api.UpdateObjectRequest
			if file != "" {
				if err := readPayload(cmd, file, &reqBody); err != nil {
					return err
				}
			}

			if typeKey != "" {
				reqBody.TypeKey = &typeKey
			}
			if name != "" {
				reqBody.Name = &name
			}
			if markdown != "" {
				reqBody.Markdown = &markdown
			}
			if icon != "" {
				ic, err := emojiIcon(icon)
				if err != nil {
					return err
				}
				reqBody.Icon = ic
			}

			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.UpdateObject(cmd.Context(), spaceID, args[0], reqBody)
			if err != nil {
				return err
			}

			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api objects get %s --space %s` to confirm the change", args[0], spaceID),
			}
			return output.RenderDetail(cmd.OutOrStdout(), objectDetail(result), result, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id the object belongs to (required)")
	cmd.Flags().StringVarP(&file, "file", "f", "", `JSON payload file ("-" for stdin)`)
	cmd.Flags().StringVar(&typeKey, "type-key", "", "New type key for the object")
	cmd.Flags().StringVar(&name, "name", "", "New name of the object")
	cmd.Flags().StringVar(&markdown, "body", "", "New markdown body of the object")
	cmd.Flags().StringVar(&icon, "icon", "", "New emoji icon for the object")
	addJSONAlias(cmd)
	cmd.MarkFlagRequired("space")

	return cmd
}

func newObjectsDeleteCmd() *cobra.Command {
	var (
		spaceID string
		yes     bool
	)

	cmd := &cobra.Command{
		Use:   "delete [object-id]",
		Short: "Delete (archive) an object",
		Args:  cobra.ExactArgs(1),
		Long: `Delete an object. This archives the object rather than permanently removing it.

You are asked to confirm before the object is archived; pass --yes to skip the
prompt when scripting.`,
		Example: `  # Delete an object, with confirmation
  anytype-api objects delete bafyre... --space bafyre...

  # Delete without prompting
  anytype-api objects delete bafyre... --space bafyre... --yes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			objectArg := args[0]

			if !yes {
				confirmed, err := confirm(cmd, fmt.Sprintf("Archive object %s? This can be undone in the Anytype app.", objectArg))
				if err != nil {
					return err
				}
				if !confirmed {
					fmt.Fprintln(cmd.OutOrStdout(), "Aborted.")
					return nil
				}
			}

			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.DeleteObject(cmd.Context(), spaceID, objectArg)
			if err != nil {
				return err
			}

			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api objects list --space %s` to see the remaining objects", spaceID),
			}
			return output.RenderDetail(cmd.OutOrStdout(), objectDetail(result), result, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id the object belongs to (required)")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt")
	addJSONAlias(cmd)
	cmd.MarkFlagRequired("space")

	return cmd
}

// objectDetail builds the detail view for a single-object response. An empty
// Fields slice signals "not found" to the renderer (AXI principle 5).
func objectDetail(result *api.ObjectResponse) output.Detail {
	d := output.Detail{Name: "object"}
	if result == nil || result.Object == nil {
		return d
	}

	o := result.Object
	d.Fields = []output.Field{
		{Key: "name", Value: deref(o.Name)},
	}
	if o.Type != nil {
		d.Fields = append(d.Fields, output.Field{Key: "type", Value: deref(o.Type.Name)})
	}
	d.Fields = append(d.Fields,
		output.Field{Key: "layout", Value: deref(o.Layout)},
		output.Field{Key: "archived", Value: fmt.Sprintf("%t", deref(o.Archived))},
		output.Field{Key: "space", Value: deref(o.SpaceId)},
		output.Field{Key: "id", Value: deref(o.Id)},
	)
	if props := deref(o.Properties); len(props) > 0 {
		d.Fields = append(d.Fields, output.Field{Key: "properties", Value: fmt.Sprintf("%d", len(props))})
	}
	if md := deref(o.Markdown); md != "" {
		d.Fields = append(d.Fields, output.Field{Key: "body", Value: fmt.Sprintf("%d chars", len(md))})
	}
	return d
}

func objectID(result *api.ObjectResponse) string {
	if result == nil || result.Object == nil {
		return ""
	}
	return deref(result.Object.Id)
}
