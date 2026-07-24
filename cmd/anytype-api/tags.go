package main

import (
	"fmt"

	"github.com/jaxkodex/anytype-api-cli/internal/api"
	"github.com/jaxkodex/anytype-api-cli/internal/output"
	"github.com/spf13/cobra"
)

// tagsFields is the list schema (AXI principle 2), mirroring the old table
// columns.
var tagsFields = []string{"name", "color", "key", "id"}

func newTagsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tags",
		Short: "Manage the tags defined on a select/multi-select property",
		Long: `Work with the tags (the selectable values) of a select or multi-select
property within a space.

Tags are nested under a property, so every subcommand requires both a --space id
and a --property id.`,
	}

	cmd.AddCommand(newTagsListCmd())
	cmd.AddCommand(newTagsGetCmd())
	cmd.AddCommand(newTagsCreateCmd())
	cmd.AddCommand(newTagsUpdateCmd())
	cmd.AddCommand(newTagsDeleteCmd())

	return cmd
}

func newTagsListCmd() *cobra.Command {
	var (
		spaceID    string
		propertyID string
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the tags defined on a property",
		Args:  cobra.NoArgs,
		Example: `  # List every tag on a property (TOON)
  anytype-api tags list --space bafyre... --property bafyre...

  # Human-friendly table
  anytype-api tags list --space bafyre... --property bafyre... --format table`,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.ListTags(cmd.Context(), spaceID, propertyID)
			if err != nil {
				return err
			}

			tags := deref(result.Data)
			list := output.List{Name: "tags", Fields: tagsFields}
			for _, t := range tags {
				list.Rows = append(list.Rows, []string{
					deref(t.Name),
					string(deref(t.Color)),
					deref(t.Key),
					deref(t.Id),
				})
			}

			if p := result.Pagination; p != nil {
				list.Total = derefInt(p.Total)
				list.HasMore = derefBool(p.HasMore)
				if list.HasMore {
					list.NextPageHint = fmt.Sprintf("--offset %d", derefInt(p.Offset)+len(tags))
				}
			} else {
				list.Total = len(tags)
			}

			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api tags get <id> --space %s --property %s` to inspect one tag", spaceID, propertyID),
				fmt.Sprintf("Run `anytype-api tags create --space %s --property %s --name \"...\" --color red` to add a tag", spaceID, propertyID),
			}
			return output.RenderList(cmd.OutOrStdout(), list, result, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id the property belongs to (required)")
	cmd.Flags().StringVarP(&propertyID, "property", "p", "", "Property id to list tags from (required)")
	cmd.MarkFlagRequired("space")
	cmd.MarkFlagRequired("property")
	addJSONAlias(cmd)

	return cmd
}

func newTagsGetCmd() *cobra.Command {
	var (
		spaceID    string
		propertyID string
	)

	cmd := &cobra.Command{
		Use:   "get [tag-id]",
		Short: "Show a single tag by id",
		Args:  cobra.ExactArgs(1),
		Example: `  # Show one tag's details
  anytype-api tags get bafyre... --space bafyre... --property bafyre...`,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.GetTag(cmd.Context(), spaceID, propertyID, args[0])
			if err != nil {
				return err
			}

			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api tags update %s --space %s --property %s --name \"...\"` to change it", args[0], spaceID, propertyID),
				fmt.Sprintf("Run `anytype-api tags delete %s --space %s --property %s` to remove it", args[0], spaceID, propertyID),
			}
			return output.RenderDetail(cmd.OutOrStdout(), tagDetail(result), result, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id the property belongs to (required)")
	cmd.Flags().StringVarP(&propertyID, "property", "p", "", "Property id the tag belongs to (required)")
	cmd.MarkFlagRequired("space")
	cmd.MarkFlagRequired("property")
	addJSONAlias(cmd)

	return cmd
}

func newTagsCreateCmd() *cobra.Command {
	var (
		spaceID    string
		propertyID string
		file       string
		name       string
		color      string
		key        string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new tag on a property",
		Args:  cobra.NoArgs,
		Long: `Create a new tag on a select or multi-select property.

The tag definition may be supplied as a JSON payload via --file (use "-" to read
from stdin) and/or with the convenience flags below. Flags take precedence over
fields in the payload, so you can use a file as a template and tweak it.

A tag requires a name and a color. Color is one of: grey, yellow, orange, red,
pink, purple, blue, ice, teal, lime.`,
		Example: `  # Create a tag with convenience flags
  anytype-api tags create --space bafyre... --property bafyre... \
    --name Urgent --color red

  # Create from a JSON payload on stdin
  cat tag.json | anytype-api tags create --space bafyre... --property bafyre... --file -`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var body api.CreateTagRequest
			if file != "" {
				if err := readPayload(cmd, file, &body); err != nil {
					return err
				}
			}

			if name != "" {
				body.Name = name
			}
			if color != "" {
				body.Color = api.Color(color)
			}
			if cmd.Flags().Changed("key") {
				body.Key = &key
			}

			if body.Name == "" {
				return fmt.Errorf("a name is required: pass --name or include it in --file")
			}
			if body.Color == "" {
				return fmt.Errorf("a color is required: pass --color or include it in --file")
			}

			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.CreateTag(cmd.Context(), spaceID, propertyID, body)
			if err != nil {
				return err
			}

			if id := tagID(result); id != "" {
				opts.Suggestions = []string{
					fmt.Sprintf("Run `anytype-api tags get %s --space %s --property %s` to inspect it", id, spaceID, propertyID),
				}
			}
			return output.RenderDetail(cmd.OutOrStdout(), tagDetail(result), result, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id the property belongs to (required)")
	cmd.Flags().StringVarP(&propertyID, "property", "p", "", "Property id to create the tag on (required)")
	cmd.Flags().StringVarP(&file, "file", "f", "", `JSON payload file ("-" for stdin)`)
	cmd.Flags().StringVar(&name, "name", "", "Name of the tag")
	cmd.Flags().StringVar(&color, "color", "", "Color of the tag (e.g. grey, yellow, red, blue)")
	cmd.Flags().StringVar(&key, "key", "", "Optional custom key for the tag")
	cmd.MarkFlagRequired("space")
	cmd.MarkFlagRequired("property")
	addJSONAlias(cmd)

	return cmd
}

func newTagsUpdateCmd() *cobra.Command {
	var (
		spaceID    string
		propertyID string
		file       string
		name       string
		color      string
		key        string
	)

	cmd := &cobra.Command{
		Use:   "update [tag-id]",
		Short: "Update an existing tag",
		Args:  cobra.ExactArgs(1),
		Long: `Update an existing tag. Only the fields you supply are changed.

Provide changes as a JSON payload via --file (use "-" for stdin) and/or with the
convenience flags below. Flags take precedence over fields in the payload.`,
		Example: `  # Rename a tag and recolor it
  anytype-api tags update bafyre... --space bafyre... --property bafyre... \
    --name "High priority" --color orange`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var body api.UpdateTagRequest
			if file != "" {
				if err := readPayload(cmd, file, &body); err != nil {
					return err
				}
			}

			if name != "" {
				body.Name = &name
			}
			if color != "" {
				c := api.Color(color)
				body.Color = &c
			}
			if cmd.Flags().Changed("key") {
				body.Key = &key
			}

			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.UpdateTag(cmd.Context(), spaceID, propertyID, args[0], body)
			if err != nil {
				return err
			}

			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api tags get %s --space %s --property %s` to confirm the change", args[0], spaceID, propertyID),
			}
			return output.RenderDetail(cmd.OutOrStdout(), tagDetail(result), result, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id the property belongs to (required)")
	cmd.Flags().StringVarP(&propertyID, "property", "p", "", "Property id the tag belongs to (required)")
	cmd.Flags().StringVarP(&file, "file", "f", "", `JSON payload file ("-" for stdin)`)
	cmd.Flags().StringVar(&name, "name", "", "New name of the tag")
	cmd.Flags().StringVar(&color, "color", "", "New color of the tag (e.g. grey, yellow, red, blue)")
	cmd.Flags().StringVar(&key, "key", "", "New key for the tag")
	cmd.MarkFlagRequired("space")
	cmd.MarkFlagRequired("property")
	addJSONAlias(cmd)

	return cmd
}

func newTagsDeleteCmd() *cobra.Command {
	var (
		spaceID    string
		propertyID string
		yes        bool
	)

	cmd := &cobra.Command{
		Use:   "delete [tag-id]",
		Short: "Delete a tag",
		Args:  cobra.ExactArgs(1),
		Long: `Delete a tag from a property.

You are asked to confirm before the tag is deleted; pass --yes to skip the
prompt when scripting.`,
		Example: `  # Delete a tag, with confirmation
  anytype-api tags delete bafyre... --space bafyre... --property bafyre...

  # Delete without prompting
  anytype-api tags delete bafyre... --space bafyre... --property bafyre... --yes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			tagID := args[0]

			if !yes {
				confirmed, err := confirm(cmd, fmt.Sprintf("Delete tag %s?", tagID))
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

			result, err := client.DeleteTag(cmd.Context(), spaceID, propertyID, tagID)
			if err != nil {
				return err
			}

			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api tags list --space %s --property %s` to see remaining tags", spaceID, propertyID),
			}
			return output.RenderDetail(cmd.OutOrStdout(), tagDetail(result), result, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id the property belongs to (required)")
	cmd.Flags().StringVarP(&propertyID, "property", "p", "", "Property id the tag belongs to (required)")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt")
	cmd.MarkFlagRequired("space")
	cmd.MarkFlagRequired("property")
	addJSONAlias(cmd)

	return cmd
}

// tagDetail builds the detail view for a single-tag response. An empty Fields
// slice signals "not found" to the renderer (AXI principle 5).
func tagDetail(result *api.TagResponse) output.Detail {
	d := output.Detail{Name: "tag"}
	if result == nil || result.Tag == nil {
		return d
	}
	t := result.Tag
	d.Fields = []output.Field{
		{Key: "name", Value: deref(t.Name)},
		{Key: "color", Value: string(deref(t.Color))},
		{Key: "key", Value: deref(t.Key)},
		{Key: "id", Value: deref(t.Id)},
	}
	return d
}

func tagID(result *api.TagResponse) string {
	if result == nil || result.Tag == nil {
		return ""
	}
	return deref(result.Tag.Id)
}
