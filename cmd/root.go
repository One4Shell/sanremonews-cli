package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/morenews/sanremonews-cli/internal/client"
	"github.com/morenews/sanremonews-cli/internal/config"
	"github.com/morenews/sanremonews-cli/internal/output"
	"github.com/morenews/sanremonews-cli/internal/version"
)

var (
	cfg     config.Config
	cli     *client.Client
	apiURL  string
	jsonOut bool
)

var rootCmd = &cobra.Command{
	Use:           "sanremonews",
	Short:         "Notizie in tempo reale da SanremoNews.it: titoli per argomento dai feed RSS e articoli completi.",
	Long:          "Notizie in tempo reale da SanremoNews.it: titoli per argomento dai feed RSS e articoli completi.\n\nStable JSON output is available on every data command with --json.",
	SilenceUsage:  true,
	SilenceErrors: true,
	Version:       version.Version,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&apiURL, "api-url", "", "base URL of the site (env: SANREMONEWS_API_URL)")
	rootCmd.PersistentFlags().BoolVar(&jsonOut, "json", false, "emit machine-readable JSON on stdout")
	rootCmd.AddCommand(newTopicsCmd())
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newGetCmd())
}

// initConfig runs once before any command, applying flag > env > default.
func initConfig() {
	cfg = config.Defaults("SANREMONEWS")
	if apiURL != "" {
		cfg.APIURL = apiURL
	}
	cli = client.New(client.Config{
		APIURL:    cfg.APIURL,
		Timeout:   cfg.Timeout,
		UserAgent: "sanremonews-cli/" + version.Version,
	})
}

// usageErr formats a usage message; Execute() maps it to exit code 2.
func usageErr(format string, args ...any) error {
	return fmt.Errorf("usage: "+format, args...)
}

// apiErr surfaces a runtime/API error: structured JSON on stderr in --json
// mode (exit 1), a readable line otherwise.
func apiErr(err error) error {
	if jsonOut {
		output.Fail(output.Err{Code: "api_error", Message: err.Error()})
		return nil // unreachable; Fail exits
	}
	output.FailText("api_error", err.Error())
	return nil // unreachable; FailText exits
}

// Execute runs the root command. Errors that reach this far are usage errors
// (exit 2); runtime/API failures exit 1 via internal/output.
func Execute() {
	// Data output must land on stdout; cobra's Print* defaults to stderr.
	rootCmd.SetOut(os.Stdout)
	cobra.OnInitialize(initConfig)
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
