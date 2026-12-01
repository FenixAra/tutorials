package cmd

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/fenixara/shortyctl/internal/client"
)

func newCreateCmd(opts *options) *cobra.Command {
	var code string
	c := &cobra.Command{
		Use:     "create <url>",
		Short:   "Shorten a URL",
		Example: "  shortyctl create https://example.com/a/very/long/path --code docs",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			l, err := opts.client().Create(cmd.Context(), args[0], code)
			if err != nil {
				return err
			}
			return printLink(cmd.OutOrStdout(), l, opts.json)
		},
	}
	c.Flags().StringVarP(&code, "code", "c", "", "custom short code (default: random)")
	return c
}

func newGetCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "get <code>",
		Short: "Show a link and its click count",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			l, err := opts.client().Get(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return printLink(cmd.OutOrStdout(), l, opts.json)
		},
	}
}

func newDeleteCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:     "delete <code>",
		Aliases: []string{"rm"},
		Short:   "Delete a link",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := opts.client().Delete(cmd.Context(), args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "deleted %s\n", args[0])
			return nil
		},
	}
}

func printLink(w io.Writer, l client.Link, asJSON bool) error {
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(l)
	}
	_, err := fmt.Fprintf(w, "%s -> %s (%d clicks)\n", l.ShortURL, l.URL, l.Clicks)
	return err
}
