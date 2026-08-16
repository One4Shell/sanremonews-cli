package cmd

import (
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/morenews/sanremonews-cli/internal/output"
	"github.com/morenews/sanremonews-cli/internal/sanremonews"
)

func newGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <url>",
		Short: "Fetch the full text of a SanremoNews article",
		Long: `Fetch the full text of a SanremoNews article from its URL, e.g.
https://www.sanremonews.it/2026/08/16/leggi-notizia/...

With --json, stdout is the article as a single JSON object:

{"title":"...","subtitle":"...","url":"...","category":"Eventi","description":"...","author":"","image_url":"...","published_at":"2026-08-16T14:22:33+02:00","updated_at":"...","body":"..."}

Exit codes: 0 success, 1 runtime/API failure, 2 usage error.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			u := args[0]
			if strings.HasPrefix(u, "/") {
				u = strings.TrimRight(cfg.APIURL, "/") + u
			}
			parsed, err := url.Parse(u)
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
				return usageErr("invalid article URL %q", args[0])
			}

			article, err := sanremonews.FetchArticle(cli, parsed.String())
			if err != nil {
				return apiErr(err)
			}

			if jsonOut {
				return output.WriteJSON(article)
			}
			cmd.Printf("%s\n", article.Title)
			if article.PublishedAt != "" {
				cmd.Printf("Pubblicato: %s\n", article.PublishedAt)
			}
			if article.Category != "" {
				cmd.Printf("Sezione: %s\n", article.Category)
			}
			if article.Author != "" {
				cmd.Printf("Autore: %s\n", article.Author)
			}
			cmd.Printf("URL: %s\n\n", article.URL)
			if article.Subtitle != "" {
				cmd.Printf("%s\n\n", article.Subtitle)
			}
			cmd.Printf("%s\n", article.Body)
			return nil
		},
	}
}