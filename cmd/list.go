package cmd

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/morenews/sanremonews-cli/internal/output"
	"github.com/morenews/sanremonews-cli/internal/sanremonews"
)

func newListCmd() *cobra.Command {
	var limit int

	cmd := &cobra.Command{
		Use:   "list [topic]",
		Short: "Show the latest headlines from a SanremoNews rubric",
		Long: `Show the latest headlines from SanremoNews. A topic slug filters the
feed; without one, all stories ("Tutte le notizie") are shown.

Topics: run ` + "`sanremonews topics`" + ` to see the available slugs.

With --json, stdout is a single JSON document:

{"items":[{"title":"...","url":"https://www.sanremonews.it/...","guid":"...","summary":"...","image_url":"...","category":"...","published_at":"2026-08-16T14:49:46Z"}],"pagination":{"has_more":false}}

Exit codes: 0 success, 1 runtime/API failure, 2 usage error.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := "all"
			if len(args) == 1 {
				slug = strings.ToLower(args[0])
			}
			topic, ok := sanremonews.ResolveTopic(slug)
			if !ok {
				return usageErr("unknown topic %q; run 'sanremonews topics' for the list", slug)
			}

			feedURL := cfg.APIURL + topic.Path
			items, err := sanremonews.FetchItemsURL(cli, feedURL)
			if err != nil {
				return apiErr(err)
			}
			if limit > 0 && len(items) > limit {
				items = items[:limit]
			}

			if jsonOut {
				env := output.Envelope{Items: items, Pagination: &output.Pagination{HasMore: false}}
				return output.WriteJSON(env)
			}

			base := strings.TrimRight(cfg.APIURL, "/")
			for _, it := range items {
				pub := ""
				if it.PublishedAt != "" {
					pub = " [" + it.PublishedAt + "]"
				}
				title := it.Title
				if it.Category != "" {
					title = strings.ToUpper(it.Category) + " | " + title
				}
				cmd.Printf("%s%s\n%s\n\n", title, pub, linkDisplay(it.URL, base))
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 0, "maximum number of items to return (0 = all)")
	return cmd
}

// linkDisplay shows the article URL, trimmed to its path when it lives on the
// configured site so terminal lines stay short.
func linkDisplay(url, base string) string {
	if strings.HasPrefix(url, base) {
		return strings.TrimPrefix(url, base)
	}
	return url
}