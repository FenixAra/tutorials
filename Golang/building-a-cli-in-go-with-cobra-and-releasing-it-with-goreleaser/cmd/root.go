// Package cmd holds the shortyctl commands.
package cmd

import (
	"cmp"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/fenixara/shortyctl/internal/client"
)

type BuildInfo struct {
	Version, Commit, Date string
}

type options struct {
	api     string
	timeout time.Duration
	json    bool
}

// NewRoot builds the command tree. Building it in a function (not in init)
// keeps flags from leaking between tests.
func NewRoot(info BuildInfo) *cobra.Command {
	opts := &options{}
	root := &cobra.Command{
		Use:          "shortyctl",
		Short:        "Create and manage shorty links from the terminal",
		SilenceUsage: true, // don't print the whole help on an API error
		Version:      info.Version,
	}
	root.PersistentFlags().StringVar(&opts.api, "api",
		cmp.Or(os.Getenv("SHORTY_API"), "http://localhost:8080"), "shorty base URL (env SHORTY_API)")
	root.PersistentFlags().DurationVar(&opts.timeout, "timeout", 5*time.Second, "HTTP timeout")
	root.PersistentFlags().BoolVar(&opts.json, "json", false, "print JSON instead of text")

	root.AddCommand(
		newCreateCmd(opts),
		newGetCmd(opts),
		newDeleteCmd(opts),
		newVersionCmd(info),
	)
	return root
}

func (o *options) client() *client.Client {
	return client.New(o.api, o.timeout)
}
