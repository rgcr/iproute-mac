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
	flagTCP     bool
	flagUDP     bool
	flagUnix    bool
	flagListen  bool
	flagAll     bool
	flagNumeric bool
	flagProcess bool
	flagIPv4    bool
	flagIPv6    bool
	flagJSON    bool
	flagSummary bool
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:     "ss",
		Short:   "Socket statistics for macOS",
		Version: version.Version,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: false,
		},
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          run,
	}

	root.Flags().BoolVarP(&flagTCP, "tcp", "t", false, "display TCP sockets")
	root.Flags().BoolVarP(&flagUDP, "udp", "u", false, "display UDP sockets")
	root.Flags().BoolVarP(&flagUnix, "unix", "x", false, "display Unix sockets")
	root.Flags().BoolVarP(&flagListen, "listening", "l", false, "display listening sockets")
	root.Flags().BoolVarP(&flagAll, "all", "a", false, "display all sockets")
	root.Flags().BoolVarP(&flagNumeric, "numeric", "n", false, "don't resolve service names")
	root.Flags().BoolVarP(&flagProcess, "processes", "p", false, "show process using socket")
	root.Flags().BoolVarP(&flagIPv4, "ipv4", "4", false, "display IPv4 sockets only")
	root.Flags().BoolVarP(&flagIPv6, "ipv6", "6", false, "display IPv6 sockets only")
	root.Flags().BoolVarP(&flagJSON, "json", "j", false, "JSON output")
	root.Flags().BoolVarP(&flagSummary, "summary", "s", false, "print summary statistics")

	return root
}

func run(cmd *cobra.Command, args []string) error {
	c, err := pkgnet.New()
	if err != nil {
		return err
	}

	opts := &format.Options{
		Writer:  os.Stdout,
		Numeric: flagNumeric,
	}
	if flagJSON {
		opts.Mode = format.ModeJSON
	}

	// Summary mode.
	if flagSummary {
		stats, err := c.SocketSummary()
		if err != nil {
			return err
		}
		return format.FormatSocketSummary(opts, stats)
	}

	family := pkgnet.FamilyAll
	if flagIPv4 {
		family = pkgnet.FamilyIPv4
	} else if flagIPv6 {
		family = pkgnet.FamilyIPv6
	}

	sockets, err := c.SocketList(pkgnet.SocketFilterOptions{
		TCP:       flagTCP,
		UDP:       flagUDP,
		Unix:      flagUnix,
		Listening: flagListen,
		All:       flagAll,
		Family:    family,
	})
	if err != nil {
		return err
	}

	// Filter process info visibility.
	if !flagProcess {
		for i := range sockets {
			sockets[i].PID = 0
			sockets[i].ProcessName = ""
		}
	}

	return format.FormatSockets(opts, sockets)
}
