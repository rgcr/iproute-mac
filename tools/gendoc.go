//go:build ignore

// gendoc generates man-style markdown documentation for all commands.
// Run: go run tools/gendoc.go [output_dir]
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	cobradoc "github.com/spf13/cobra/doc"
)

func main() {
	dir := "docs/man"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fatal(err)
	}

	header := &cobradoc.GenManHeader{
		Title:   "IPROUTE-MAC",
		Section: "8",
		Source:  "iproute-mac",
		Manual:  "System Manager's Manual",
	}

	for _, cmd := range []*cobra.Command{ipCmd(), bridgeCmd(), ssCmd()} {
		if err := cobradoc.GenManTree(cmd, header, dir); err != nil {
			fatal(err)
		}
	}

	// Count generated files.
	entries, _ := os.ReadDir(dir)
	fmt.Printf("Generated %d man pages in %s/\n", len(entries), dir)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

// Reconstruct command trees without importing package main.

func ipCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "ip",
		Short: "iproute2 for macOS — network configuration tool",
		Long: `ip is a macOS-native implementation of the Linux iproute2 ip command.
It provides network interface, address, route, and neighbor management
using pure macOS system calls (PF_ROUTE, ioctl, sysctl).`,
	}
	root.PersistentFlags().BoolP("json", "j", false, "JSON output")
	root.PersistentFlags().BoolP("pretty", "p", false, "pretty-print JSON")
	root.PersistentFlags().BoolP("color", "c", false, "colorized output")
	root.PersistentFlags().BoolP("brief", "b", false, "brief output")
	root.PersistentFlags().BoolP("stats", "s", false, "show statistics")
	root.PersistentFlags().BoolP("detail", "d", false, "show details")
	root.PersistentFlags().Bool("native", false, "macOS-native output format")
	root.PersistentFlags().BoolP("resolve", "r", false, "resolve IPs to hostnames")
	root.PersistentFlags().BoolP("ipv4", "4", false, "IPv4 only")
	root.PersistentFlags().BoolP("ipv6", "6", false, "IPv6 only")

	root.AddCommand(
		subcmd("link", "Network device configuration",
			"show", "set"),
		subcmd("addr", "Protocol address management",
			"show", "add", "del", "flush"),
		subcmd("route", "Routing table management",
			"show", "add", "del", "replace", "get"),
		subcmd("neigh", "Neighbor/ARP table management",
			"show", "add", "del", "flush"),
		subcmd("tunnel", "Tunnel interface management",
			"show"),
		subcmd("maddr", "Multicast address management"),
		subcmd("monitor", "Monitor network events in real-time"),
		subcmd("rule", "Policy routing rules (not supported on macOS)"),
	)
	return root
}

func bridgeCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "bridge",
		Short: "bridge configuration tool for macOS",
		Long: `bridge is a macOS-native implementation of the Linux iproute2 bridge command.
It provides bridge member port and forwarding database management
using SIOCGDRVSPEC ioctls.`,
	}
	root.PersistentFlags().BoolP("json", "j", false, "JSON output")
	root.PersistentFlags().BoolP("pretty", "p", false, "pretty-print JSON")
	root.PersistentFlags().BoolP("color", "c", false, "colorized output")

	root.AddCommand(
		subcmd("link", "Bridge port configuration", "show"),
		subcmd("fdb", "Forwarding database management", "show"),
	)
	return root
}

func ssCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "ss",
		Short: "socket statistics for macOS",
		Long: `ss is a macOS-native implementation of the Linux ss command.
It displays socket statistics including TCP, UDP, and Unix sockets
using sysctl and proc info.`,
	}
	root.Flags().BoolP("tcp", "t", false, "TCP sockets")
	root.Flags().BoolP("udp", "u", false, "UDP sockets")
	root.Flags().BoolP("unix", "x", false, "Unix sockets")
	root.Flags().BoolP("listening", "l", false, "listening sockets only")
	root.Flags().BoolP("all", "a", false, "all sockets")
	root.Flags().BoolP("processes", "p", false, "show process info")
	root.Flags().BoolP("numeric", "n", false, "don't resolve service names")
	root.Flags().BoolP("summary", "s", false, "socket summary")
	root.Flags().BoolP("json", "j", false, "JSON output")
	return root
}

func subcmd(name, short string, subs ...string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   name,
		Short: short,
	}
	for _, s := range subs {
		cmd.AddCommand(&cobra.Command{
			Use:   s,
			Short: strings.Title(s) + " " + name,
		})
	}
	return cmd
}

// Ensure filepath is imported (used by cobradoc internally).
var _ = filepath.Join
