package cmd

import (
	"github.com/spf13/cobra"

	"github.com/morenews/sanremonews-cli/internal/output"
	"github.com/morenews/sanremonews-cli/internal/sanremonews"
)

func newTopicsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "topics",
		Short: "List the available news rubrics and their RSS feeds",
		Long: `List the available SanremoNews rubrics and the slug to pass to ` + "`list`" + `.

With --json, stdout is a single JSON object:

{"items":[{"name":"Tutte le notizie","slug":"all","path":"/links/rss/..."}],"pagination":{"has_more":false}}

Exit codes: 0 success, 2 usage error.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			items := make([]sanremonews.Topic, len(sanremonews.Topics))
			copy(items, sanremonews.Topics)
			if jsonOut {
				env := output.Envelope{Items: items, Pagination: &output.Pagination{HasMore: false}}
				return output.WriteJSON(env)
			}
			for _, t := range items {
				cmd.Printf("%-28s %s\n", t.Name, t.Slug)
			}
			return nil
		},
	}
}
