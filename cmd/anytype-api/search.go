package main

import (
	"fmt"
	"strings"

	"github.com/jaxkodex/anytype-api-cli/internal/anytype"
	"github.com/jaxkodex/anytype-api-cli/internal/api"
	"github.com/jaxkodex/anytype-api-cli/internal/output"
	"github.com/spf13/cobra"
)

func newSearchCmd() *cobra.Command {
	var (
		types  []string
		limit  int
		offset int
	)

	cmd := &cobra.Command{
		Use:   "search [query]",
		Short: "Search objects across all spaces",
		Long: `Run a global search over every space accessible to the authenticated user.

The query matches against object names and snippets. Restrict results to
specific object types with one or more --type flags (e.g. page, task, bookmark).`,
		Args: cobra.MaximumNArgs(1),
		Example: `  # Search every space for "roadmap"
  anytype-api search roadmap

  # Only return tasks and pages, limited to 10 results
  anytype-api search "launch" --type task --type page --limit 10

  # Emit raw JSON for scripting
  anytype-api search roadmap --format json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var query string
			if len(args) == 1 {
				query = args[0]
			}

			opts, err := resolveOutput(cmd)
			if err != nil {
				return err
			}

			client, err := newClient()
			if err != nil {
				return err
			}

			result, err := client.Search(cmd.Context(), anytype.SearchOptions{
				Query:  query,
				Types:  types,
				Limit:  limit,
				Offset: offset,
			})
			if err != nil {
				return err
			}

			objects := deref(result.Data)
			list := output.List{Name: "objects", Fields: []string{"name", "type", "space", "id"}}
			for _, obj := range objects {
				list.Rows = append(list.Rows, []string{
					displayName(obj),
					typeName(obj.Type),
					deref(obj.SpaceId),
					deref(obj.Id),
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
				"Run `anytype-api objects get <id> --space <space-id>` to open a result",
			}
			return output.RenderList(cmd.OutOrStdout(), list, result, opts)
		},
	}

	cmd.Flags().StringSliceVarP(&types, "type", "t", nil, "Object type to include (repeatable), e.g. page, task, bookmark")
	cmd.Flags().IntVarP(&limit, "limit", "L", 100, "Maximum number of results to return (max 1000)")
	cmd.Flags().IntVar(&offset, "offset", 0, "Number of results to skip")
	addJSONAlias(cmd)

	return cmd
}

func displayName(obj api.Object) string {
	if name := deref(obj.Name); name != "" {
		return name
	}
	if snip := strings.TrimSpace(deref(obj.Snippet)); snip != "" {
		return truncate(snip, 50)
	}
	return "(untitled)"
}

func typeName(t *api.Type) string {
	if t == nil {
		return "-"
	}
	if name := deref(t.Name); name != "" {
		return name
	}
	if key := deref(t.Key); key != "" {
		return key
	}
	return "-"
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	if n <= 1 {
		return string(runes[:n])
	}
	return string(runes[:n-1]) + "…"
}

func deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

func derefInt(p *int) int    { return deref(p) }
func derefBool(p *bool) bool { return deref(p) }
