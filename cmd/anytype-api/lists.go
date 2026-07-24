package main

import (
	"fmt"

	"github.com/jaxkodex/anytype-api-cli/internal/anytype"
	"github.com/jaxkodex/anytype-api-cli/internal/output"
	"github.com/spf13/cobra"
)

func newListsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lists",
		Short: "Work with the lists (collections and sets) in a space",
		Long: `Work with lists (collections and sets) within a space.

A list has one or more views (grid, list, gallery, ...) that filter and sort
its objects. Use these subcommands to inspect a list's views and objects, and to
add or remove objects from a collection.

Lists are scoped to a space, so every subcommand requires a --space id. Find a
list id by searching the space for objects of type "collection" or "set".`,
	}

	cmd.AddCommand(newListsViewsCmd())
	cmd.AddCommand(newListsObjectsCmd())
	cmd.AddCommand(newListsAddCmd())
	cmd.AddCommand(newListsRemoveCmd())

	return cmd
}

func newListsViewsCmd() *cobra.Command {
	var (
		spaceID string
		limit   int
		offset  int
	)

	cmd := &cobra.Command{
		Use:   "views [list-id]",
		Short: "List the views defined for a list",
		Args:  cobra.ExactArgs(1),
		Example: `  # List every view in a list
  anytype-api lists views bafyre... --space bafyre...

  # Human-friendly table
  anytype-api lists views bafyre... --space bafyre... --format table`,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.ListViews(cmd.Context(), anytype.ListViewsOptions{
				SpaceID: spaceID,
				ListID:  args[0],
				Limit:   limit,
				Offset:  offset,
			})
			if err != nil {
				return err
			}

			views := deref(result.Data)
			list := output.List{Name: "views", Fields: []string{"name", "layout", "filters", "sorts", "id"}}
			for _, v := range views {
				list.Rows = append(list.Rows, []string{
					orDash(deref(v.Name)),
					orDash(string(deref(v.Layout))),
					fmt.Sprintf("%d", len(deref(v.Filters))),
					fmt.Sprintf("%d", len(deref(v.Sorts))),
					deref(v.Id),
				})
			}

			if p := result.Pagination; p != nil {
				list.Total = derefInt(p.Total)
				list.HasMore = derefBool(p.HasMore)
				if list.HasMore {
					list.NextPageHint = fmt.Sprintf("--offset %d", derefInt(p.Offset)+len(views))
				}
			} else {
				list.Total = len(views)
			}

			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api lists objects %s --space %s --view <view-id>` to list a view's objects", args[0], spaceID),
			}
			return output.RenderList(cmd.OutOrStdout(), list, result, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id the list belongs to (required)")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of results to return (max 1000)")
	cmd.Flags().IntVar(&offset, "offset", 0, "Number of results to skip")
	addJSONAlias(cmd)
	cmd.MarkFlagRequired("space")

	return cmd
}

func newListsObjectsCmd() *cobra.Command {
	var (
		spaceID string
		viewID  string
		limit   int
		offset  int
	)

	cmd := &cobra.Command{
		Use:   "objects [list-id]",
		Short: "List the objects in a list view",
		Args:  cobra.ExactArgs(1),
		Long: `List the objects in a list, filtered and sorted according to a view.

Find view ids with "anytype-api lists views <list-id> --space <id>".`,
		Example: `  # List the objects in a view
  anytype-api lists objects bafyre... --space bafyre... --view 67bf3f21...

  # Human-friendly table
  anytype-api lists objects bafyre... --space bafyre... --view 67bf3f21... --format table`,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.ListObjects(cmd.Context(), anytype.ListObjectsOptions{
				SpaceID: spaceID,
				ListID:  args[0],
				ViewID:  viewID,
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

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id the list belongs to (required)")
	cmd.Flags().StringVar(&viewID, "view", "", "View id to filter and sort by (required)")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of results to return (max 1000)")
	cmd.Flags().IntVar(&offset, "offset", 0, "Number of results to skip")
	addJSONAlias(cmd)
	cmd.MarkFlagRequired("space")
	cmd.MarkFlagRequired("view")

	return cmd
}

func newListsAddCmd() *cobra.Command {
	var spaceID string

	cmd := &cobra.Command{
		Use:   "add [list-id] [object-id...]",
		Short: "Add objects to a list (collection)",
		Args:  cobra.MinimumNArgs(2),
		Long: `Add one or more objects to a list. Only collections can be modified this
way; the objects of a set are determined by its query.`,
		Example: `  # Add two objects to a collection
  anytype-api lists add bafyre... --space bafyre... bafyreA... bafyreB...`,
		RunE: func(cmd *cobra.Command, args []string) error {
			listID := args[0]
			objectIDs := args[1:]

			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			msg, err := client.AddListObjects(cmd.Context(), spaceID, listID, objectIDs)
			if err != nil {
				return err
			}

			detail := output.Detail{Name: "list", Fields: []output.Field{
				{Key: "status", Value: fmt.Sprintf("added %d object(s)", len(objectIDs))},
				{Key: "list", Value: listID},
				{Key: "message", Value: msg},
			}}
			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api lists objects %s --space %s --view <view-id>` to see the list", listID, spaceID),
			}
			return output.RenderDetail(cmd.OutOrStdout(), detail, map[string]string{"message": msg}, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id the list belongs to (required)")
	addJSONAlias(cmd)
	cmd.MarkFlagRequired("space")

	return cmd
}

func newListsRemoveCmd() *cobra.Command {
	var (
		spaceID string
		yes     bool
	)

	cmd := &cobra.Command{
		Use:   "remove [list-id] [object-id]",
		Short: "Remove an object from a list (collection)",
		Args:  cobra.ExactArgs(2),
		Long: `Remove an object from a list. This only removes the object from the
collection; the underlying object is not deleted.

You are asked to confirm before the object is removed; pass --yes to skip the
prompt when scripting.`,
		Example: `  # Remove an object from a collection, with confirmation
  anytype-api lists remove bafyre... bafyreA... --space bafyre...

  # Remove without prompting
  anytype-api lists remove bafyre... bafyreA... --space bafyre... --yes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			listID := args[0]
			objectID := args[1]

			if !yes {
				confirmed, err := confirm(cmd, fmt.Sprintf("Remove object %s from list %s?", objectID, listID))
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

			msg, err := client.RemoveListObject(cmd.Context(), spaceID, listID, objectID)
			if err != nil {
				return err
			}

			detail := output.Detail{Name: "list", Fields: []output.Field{
				{Key: "status", Value: "removed"},
				{Key: "object", Value: objectID},
				{Key: "list", Value: listID},
				{Key: "message", Value: msg},
			}}
			opts.Suggestions = []string{
				fmt.Sprintf("Run `anytype-api lists objects %s --space %s --view <view-id>` to see the list", listID, spaceID),
			}
			return output.RenderDetail(cmd.OutOrStdout(), detail, map[string]string{"message": msg}, opts)
		},
	}

	cmd.Flags().StringVarP(&spaceID, "space", "s", "", "Space id the list belongs to (required)")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt")
	addJSONAlias(cmd)
	cmd.MarkFlagRequired("space")

	return cmd
}
