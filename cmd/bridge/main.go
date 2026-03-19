package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/rgcr/iproute-mac/internal/format"
	"github.com/rgcr/iproute-mac/internal/version"
	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

var (
	flagJSON   bool
	flagPretty bool
	flagColor  bool
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:     "bridge",
		Short:   "bridge configuration tool for macOS",
		Version: version.Version,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: false,
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().BoolVarP(&flagJSON, "json", "j", false, "JSON output")
	root.PersistentFlags().BoolVarP(&flagPretty, "pretty", "p", false, "pretty-print JSON")
	root.PersistentFlags().BoolVarP(&flagColor, "color", "c", false, "colorized output")

	root.AddCommand(bridgeLinkCmd())
	root.AddCommand(bridgeFdbCmd())

	return root
}

func fmtOpts() *format.Options {
	opts := &format.Options{
		Writer: os.Stdout,
		Pretty: flagPretty,
		Color:  flagColor,
	}
	if flagJSON {
		opts.Mode = format.ModeJSON
	}
	return opts
}

func newClient() (*pkgnet.Client, error) {
	return pkgnet.New()
}

func bridgeLinkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "link",
		Aliases: []string{"l", "li", "lin"},
		Short:   "Bridge port configuration",
	}
	cmd.AddCommand(bridgeLinkShowCmd())
	cmd.RunE = bridgeLinkShowCmd().RunE
	return cmd
}

func bridgeLinkShowCmd() *cobra.Command {
	var dev string
	cmd := &cobra.Command{
		Use:     "show [dev BRIDGE]",
		Short:   "Display bridge member ports",
		Aliases: []string{"sh", "list", "ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			// Parse "dev NAME" from positional args.
			for i, a := range args {
				if a == "dev" && i+1 < len(args) {
					dev = args[i+1]
					break
				}
			}

			c, err := newClient()
			if err != nil {
				return err
			}
			ports, err := c.BridgeLinkList(dev)
			if err != nil {
				return err
			}
			return format.FormatBridgeLinks(fmtOpts(), ports)
		},
	}
	cmd.Flags().StringVar(&dev, "dev", "", "bridge device name")
	return cmd
}

func bridgeFdbCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "fdb",
		Aliases: []string{"f", "fd"},
		Short:   "Forwarding database management",
	}
	cmd.AddCommand(bridgeFdbShowCmd())
	cmd.RunE = bridgeFdbShowCmd().RunE
	return cmd
}

func bridgeFdbShowCmd() *cobra.Command {
	var dev string
	cmd := &cobra.Command{
		Use:     "show [dev BRIDGE]",
		Short:   "Display FDB entries",
		Aliases: []string{"sh", "list", "ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			for i, a := range args {
				if a == "dev" && i+1 < len(args) {
					dev = args[i+1]
					break
				}
			}

			c, err := newClient()
			if err != nil {
				return err
			}
			entries, err := c.BridgeFDBList(dev)
			if err != nil {
				return err
			}
			return format.FormatBridgeFDB(fmtOpts(), entries)
		},
	}
	cmd.Flags().StringVar(&dev, "dev", "", "bridge device name")
	return cmd
}

