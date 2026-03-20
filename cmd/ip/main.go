package main

import (
	"fmt"
	gonet "net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/rgcr/iproute-mac/internal/format"
	"github.com/rgcr/iproute-mac/internal/version"
	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

var (
	flagJSON    bool
	flagPretty  bool
	flagBrief   bool
	flagOneline bool
	flagStats   bool
	flagDetails bool
	flagColor   bool
	flagResolve bool
	flagNative  bool
	flagIPv4    bool
	flagIPv6    bool
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:     "ip",
		Short:   "iproute2 for macOS",
		Version: version.Version,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: false,
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().BoolVarP(&flagJSON, "json", "j", false, "JSON output")
	root.PersistentFlags().BoolVarP(&flagPretty, "pretty", "p", false, "pretty-print JSON")
	root.PersistentFlags().BoolVarP(&flagBrief, "brief", "b", false, "brief output")
	root.PersistentFlags().BoolVarP(&flagOneline, "oneline", "o", false, "one line per record")
	root.PersistentFlags().BoolVarP(&flagStats, "stats", "s", false, "show statistics")
	root.PersistentFlags().BoolVarP(&flagDetails, "detail", "d", false, "show details")
	root.PersistentFlags().BoolVarP(&flagColor, "color", "c", false, "colorized output")
	root.PersistentFlags().BoolVarP(&flagResolve, "resolve", "r", false, "resolve IPs to hostnames")
	root.PersistentFlags().BoolVar(&flagNative, "native", false, "macOS-native output format")
	root.PersistentFlags().BoolVarP(&flagIPv4, "ipv4", "4", false, "IPv4 only")
	root.PersistentFlags().BoolVarP(&flagIPv6, "ipv6", "6", false, "IPv6 only")

	root.AddCommand(linkCmd())
	root.AddCommand(addrCmd())
	root.AddCommand(routeCmd())
	root.AddCommand(neighCmd())
	root.AddCommand(tunnelCmd())
	root.AddCommand(maddrCmd())
	root.AddCommand(monitorCmd())
	root.AddCommand(ruleCmd())
	root.AddCommand(wifiCmd())

	// Unsupported Linux commands — return clear errors.
	for _, name := range []string{
		"netns", "vrf", "xfrm", "mptcp", "l2tp",
		"fou", "ila", "macsec", "seg6", "ioam",
	} {
		n := name // capture
		root.AddCommand(&cobra.Command{
			Use:    n,
			Short:  fmt.Sprintf("%s (not available on macOS)", n),
			Hidden: true,
			RunE: func(cmd *cobra.Command, args []string) error {
				return fmt.Errorf("ip %s: %w", n, pkgnet.ErrNotSupported)
			},
		})
	}

	return root
}

func fmtOpts() *format.Options {
	opts := &format.Options{
		Writer:  os.Stdout,
		Pretty:  flagPretty,
		Brief:   flagBrief,
		Oneline: flagOneline,
		Stats:   flagStats,
		Details: flagDetails,
		Color:   flagColor,
		Resolve: flagResolve,
	}
	if flagJSON {
		opts.Mode = format.ModeJSON
	} else if flagNative {
		opts.Mode = format.ModeNative
	}
	return opts
}

func familyFilter() pkgnet.Family {
	if flagIPv4 {
		return pkgnet.FamilyIPv4
	}
	if flagIPv6 {
		return pkgnet.FamilyIPv6
	}
	return pkgnet.FamilyAll
}

func newClient() (*pkgnet.Client, error) {
	return pkgnet.New()
}

// parseDevArg extracts a device name from positional args.
// Handles "dev NAME" (keyword) or just "NAME" (first non-keyword arg).
func parseDevArg(args []string) string {
	for i, a := range args {
		if a == "dev" && i+1 < len(args) {
			return args[i+1]
		}
	}
	for _, a := range args {
		if a != "up" && a != "default" && a != "dev" {
			return a
		}
	}
	return ""
}

// --- ip link ---

func linkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "link",
		Aliases: []string{"l", "li", "lin"},
		Short:   "Network device configuration",
	}
	cmd.AddCommand(linkShowCmd())
	cmd.AddCommand(linkSetCmd())
	// Default to show.
	cmd.RunE = linkShowCmd().RunE
	return cmd
}

func linkShowCmd() *cobra.Command {
	var dev string
	var up bool
	cmd := &cobra.Command{
		Use:   "show [dev NAME]",
		Short: "Display link attributes",
		Aliases: []string{"sh", "list", "ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dev == "" {
				dev = parseDevArg(args)
			}
			for _, a := range args {
				if a == "up" {
					up = true
				}
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			links, err := c.LinkList()
			if err != nil {
				return err
			}
			var filtered []pkgnet.Link
			for _, l := range links {
				if dev != "" && l.Name != dev {
					continue
				}
				if up && l.OperState != pkgnet.OperUp {
					continue
				}
				filtered = append(filtered, l)
			}
			return format.FormatLinks(fmtOpts(), filtered)
		},
	}
	cmd.Flags().StringVar(&dev, "dev", "", "device name")
	cmd.Flags().BoolVar(&up, "up", false, "show only UP interfaces")
	return cmd
}

func linkSetCmd() *cobra.Command {
	var (
		mtu     int
		address string
		up      bool
		down    bool
	)
	cmd := &cobra.Command{
		Use:   "set DEV [up|down] [mtu MTU] [address LLADDR]",
		Short: "Change device attributes",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dev := args[0]
			c, err := newClient()
			if err != nil {
				return err
			}

			// Check positional args for up/down.
			for _, a := range args[1:] {
				switch strings.ToLower(a) {
				case "up":
					up = true
				case "down":
					down = true
				}
			}

			opts := pkgnet.LinkSetOptions{}
			if up {
				t := true
				opts.Up = &t
			} else if down {
				f := false
				opts.Up = &f
			}
			if cmd.Flags().Changed("mtu") {
				opts.MTU = &mtu
			}
			if address != "" {
				hw, err := gonet.ParseMAC(address)
				if err != nil {
					return fmt.Errorf("invalid MAC address %q: %w", address, err)
				}
				opts.HWAddr = hw
			}
			return c.LinkSet(dev, opts)
		},
	}
	cmd.Flags().IntVar(&mtu, "mtu", 0, "set MTU")
	cmd.Flags().StringVar(&address, "address", "", "set hardware address")
	return cmd
}

// --- ip addr ---

func addrCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "addr",
		Aliases: []string{"a", "ad", "add", "address"},
		Short:   "Protocol address management",
	}
	cmd.AddCommand(addrShowCmd())
	cmd.AddCommand(addrAddCmd())
	cmd.AddCommand(addrDelCmd())
	// Default to show.
	cmd.RunE = addrShowCmd().RunE
	return cmd
}

func addrShowCmd() *cobra.Command {
	var dev string
	cmd := &cobra.Command{
		Use:     "show [dev NAME]",
		Short:   "Display addresses",
		Aliases: []string{"sh", "list", "ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dev == "" {
				dev = parseDevArg(args)
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			links, err := c.LinkList()
			if err != nil {
				return err
			}
			addrs, err := c.AddrList(pkgnet.AddrFilterOptions{
				Interface: dev,
				Family:    familyFilter(),
			})
			if err != nil {
				return err
			}
			if dev != "" {
				var filtered []pkgnet.Link
				for _, l := range links {
					if l.Name == dev {
						filtered = append(filtered, l)
					}
				}
				links = filtered
			}
			return format.FormatAddrsByInterface(fmtOpts(), links, addrs)
		},
	}
	cmd.Flags().StringVar(&dev, "dev", "", "device name")
	return cmd
}

func addrAddCmd() *cobra.Command {
	var dev string
	cmd := &cobra.Command{
		Use:   "add ADDR/PREFIX dev NAME",
		Short: "Add an address",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			addr := args[0]
			// Parse dev from args: ip addr add 10.0.0.1/24 dev eth0
			for i, a := range args {
				if a == "dev" && i+1 < len(args) {
					dev = args[i+1]
				}
			}
			if dev == "" {
				return fmt.Errorf("missing 'dev NAME'")
			}
			ip, ipnet, err := gonet.ParseCIDR(addr)
			if err != nil {
				return fmt.Errorf("invalid address %q: %w", addr, err)
			}
			ipnet.IP = ip
			c, err := newClient()
			if err != nil {
				return err
			}
			return c.AddrAdd(dev, ipnet, pkgnet.AddrAddOptions{})
		},
	}
	cmd.Flags().StringVar(&dev, "dev", "", "device name")
	return cmd
}

func addrDelCmd() *cobra.Command {
	var dev string
	cmd := &cobra.Command{
		Use:   "del ADDR/PREFIX dev NAME",
		Short: "Delete an address",
		Aliases: []string{"delete"},
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			addr := args[0]
			for i, a := range args {
				if a == "dev" && i+1 < len(args) {
					dev = args[i+1]
				}
			}
			if dev == "" {
				return fmt.Errorf("missing 'dev NAME'")
			}
			ip, ipnet, err := gonet.ParseCIDR(addr)
			if err != nil {
				return fmt.Errorf("invalid address %q: %w", addr, err)
			}
			ipnet.IP = ip
			c, err := newClient()
			if err != nil {
				return err
			}
			return c.AddrDel(dev, ipnet)
		},
	}
	cmd.Flags().StringVar(&dev, "dev", "", "device name")
	return cmd
}

// --- ip route ---

func routeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "route",
		Aliases: []string{"r", "ro", "rou", "rout"},
		Short:   "Routing table management",
	}
	cmd.AddCommand(routeShowCmd())
	cmd.AddCommand(routeAddCmd())
	cmd.AddCommand(routeDelCmd())
	cmd.AddCommand(routeGetCmd())
	cmd.AddCommand(routeReplaceCmd())
	// Default to show.
	cmd.RunE = routeShowCmd().RunE
	return cmd
}

func routeShowCmd() *cobra.Command {
	var dflt bool
	var cache bool
	cmd := &cobra.Command{
		Use:     "show [default|cache]",
		Short:   "Display routes",
		Aliases: []string{"sh", "list", "ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, a := range args {
				switch a {
				case "default":
					dflt = true
				case "cache":
					cache = true
				}
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			routes, err := c.RouteList(pkgnet.RouteFilterOptions{
				Family:  familyFilter(),
				Default: dflt,
				Cache:   cache,
			})
			if err != nil {
				return err
			}
			return format.FormatRoutes(fmtOpts(), routes)
		},
	}
	return cmd
}

func routeAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add PREFIX via GATEWAY [dev NAME]",
		Short: "Add a route",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rt, err := parseRouteArgs(args)
			if err != nil {
				return err
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			return c.RouteAdd(rt)
		},
	}
	return cmd
}

func routeDelCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "del PREFIX [via GATEWAY] [dev NAME]",
		Short:   "Delete a route",
		Aliases: []string{"delete"},
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rt, err := parseRouteArgs(args)
			if err != nil {
				return err
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			return c.RouteDel(rt)
		},
	}
	return cmd
}

func routeGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get ADDRESS",
		Short: "Lookup route for address",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dst := gonet.ParseIP(args[0])
			if dst == nil {
				return fmt.Errorf("invalid address %q", args[0])
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			rt, err := c.RouteGet(dst)
			if err != nil {
				return err
			}
			return format.FormatRoutes(fmtOpts(), []pkgnet.Route{*rt})
		},
	}
	return cmd
}

func routeReplaceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "replace PREFIX via GATEWAY [dev NAME]",
		Short: "Replace or add a route",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rt, err := parseRouteArgs(args)
			if err != nil {
				return err
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			return c.RouteReplace(rt)
		},
	}
	return cmd
}

// parseRouteArgs parses route arguments: PREFIX [via GW] [dev NAME] [metric N].
func parseRouteArgs(args []string) (pkgnet.Route, error) {
	if len(args) == 0 {
		return pkgnet.Route{}, fmt.Errorf("missing destination")
	}

	rt := pkgnet.Route{}

	// Parse destination.
	dst := args[0]
	if dst == "default" {
		rt.Destination = &gonet.IPNet{
			IP:   gonet.IPv4(0, 0, 0, 0),
			Mask: gonet.CIDRMask(0, 32),
		}
	} else {
		_, ipnet, err := gonet.ParseCIDR(dst)
		if err != nil {
			// Try as plain IP (host route).
			ip := gonet.ParseIP(dst)
			if ip == nil {
				return rt, fmt.Errorf("invalid destination %q", dst)
			}
			if ip.To4() != nil {
				ipnet = &gonet.IPNet{IP: ip, Mask: gonet.CIDRMask(32, 32)}
			} else {
				ipnet = &gonet.IPNet{IP: ip, Mask: gonet.CIDRMask(128, 128)}
			}
		}
		rt.Destination = ipnet
	}

	// Parse keyword args.
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "via":
			if i+1 < len(args) {
				i++
				rt.Gateway = gonet.ParseIP(args[i])
				if rt.Gateway == nil {
					return rt, fmt.Errorf("invalid gateway %q", args[i])
				}
			}
		case "dev":
			if i+1 < len(args) {
				i++
				rt.Interface = args[i]
			}
		case "metric":
			if i+1 < len(args) {
				i++
				fmt.Sscanf(args[i], "%d", &rt.Metric)
			}
		case "src":
			if i+1 < len(args) {
				i++
				rt.Source = gonet.ParseIP(args[i])
			}
		}
	}

	return rt, nil
}

// --- ip neigh ---

func neighCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "neigh",
		Aliases: []string{"n", "ne", "nei", "neig", "neighbour", "neighbor"},
		Short:   "Neighbor/ARP table management",
	}
	cmd.AddCommand(neighShowCmd())
	cmd.AddCommand(neighAddCmd())
	cmd.AddCommand(neighDelCmd())
	cmd.AddCommand(neighFlushCmd())
	// Default to show.
	cmd.RunE = neighShowCmd().RunE
	return cmd
}

func neighShowCmd() *cobra.Command {
	var dev string
	cmd := &cobra.Command{
		Use:     "show [dev NAME]",
		Short:   "Display neighbor entries",
		Aliases: []string{"sh", "list", "ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dev == "" {
				dev = parseDevArg(args)
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			neighs, err := c.NeighList(pkgnet.NeighFilterOptions{
				Interface: dev,
				Family:    familyFilter(),
			})
			if err != nil {
				return err
			}
			return format.FormatNeighbors(fmtOpts(), neighs)
		},
	}
	cmd.Flags().StringVar(&dev, "dev", "", "device name")
	return cmd
}

func neighAddCmd() *cobra.Command {
	var dev, lladdr string
	cmd := &cobra.Command{
		Use:   "add ADDRESS lladdr LLADDR dev DEV",
		Short: "Add a neighbor entry",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ip := gonet.ParseIP(args[0])
			if ip == nil {
				return fmt.Errorf("invalid IP address: %s", args[0])
			}

			// Parse lladdr and dev from positional args if not set via flags.
			for i := 1; i < len(args); i++ {
				switch args[i] {
				case "lladdr":
					if i+1 < len(args) {
						lladdr = args[i+1]
						i++
					}
				case "dev":
					if i+1 < len(args) {
						dev = args[i+1]
						i++
					}
				}
			}

			if lladdr == "" {
				return fmt.Errorf("missing lladdr")
			}
			if dev == "" {
				return fmt.Errorf("missing dev")
			}

			hw, err := gonet.ParseMAC(lladdr)
			if err != nil {
				return fmt.Errorf("invalid lladdr %q: %w", lladdr, err)
			}

			c, err := newClient()
			if err != nil {
				return err
			}
			return c.NeighAdd(pkgnet.Neighbor{
				IP:           ip,
				HardwareAddr: hw,
				Interface:    dev,
			})
		},
	}
	cmd.Flags().StringVar(&dev, "dev", "", "device name")
	cmd.Flags().StringVar(&lladdr, "lladdr", "", "link-layer address")
	return cmd
}

func neighDelCmd() *cobra.Command {
	var dev string
	cmd := &cobra.Command{
		Use:     "del ADDRESS dev DEV",
		Short:   "Delete a neighbor entry",
		Aliases: []string{"delete"},
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ip := gonet.ParseIP(args[0])
			if ip == nil {
				return fmt.Errorf("invalid IP address: %s", args[0])
			}

			// Parse dev from positional args if not set via flags.
			for i := 1; i < len(args); i++ {
				if args[i] == "dev" && i+1 < len(args) {
					dev = args[i+1]
					break
				}
			}

			if dev == "" {
				return fmt.Errorf("missing dev")
			}

			c, err := newClient()
			if err != nil {
				return err
			}
			return c.NeighDel(pkgnet.Neighbor{
				IP:        ip,
				Interface: dev,
			})
		},
	}
	cmd.Flags().StringVar(&dev, "dev", "", "device name")
	return cmd
}

func neighFlushCmd() *cobra.Command {
	var dev string
	cmd := &cobra.Command{
		Use:   "flush [dev DEV]",
		Short: "Flush neighbor entries",
		Aliases: []string{"f"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dev == "" {
				dev = parseDevArg(args)
			}

			c, err := newClient()
			if err != nil {
				return err
			}
			return c.NeighFlush(pkgnet.NeighFilterOptions{
				Interface: dev,
				Family:    familyFilter(),
			})
		},
	}
	cmd.Flags().StringVar(&dev, "dev", "", "device name")
	return cmd
}

func tunnelCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "tunnel",
		Aliases: []string{"tun", "tu"},
		Short:   "Tunnel interface management",
	}
	cmd.AddCommand(tunnelShowCmd())
	cmd.RunE = tunnelShowCmd().RunE
	return cmd
}

func tunnelShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "show",
		Short:   "Display tunnel interfaces",
		Aliases: []string{"sh", "list", "ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			tunnels, err := c.TunnelList()
			if err != nil {
				return err
			}
			return format.FormatTunnels(fmtOpts(), tunnels)
		},
	}
}

func maddrCmd() *cobra.Command {
	var dev string
	cmd := &cobra.Command{
		Use:     "maddr",
		Aliases: []string{"m", "ma", "mad", "madd"},
		Short:   "Multicast address management",
		RunE: func(cmd *cobra.Command, args []string) error {
			if dev == "" {
				dev = parseDevArg(args)
			}
			c, err := newClient()
			if err != nil {
				return err
			}
			entries, err := c.McastList(dev)
			if err != nil {
				return err
			}
			return format.FormatMcastAddrs(fmtOpts(), entries)
		},
	}
	cmd.Flags().StringVar(&dev, "dev", "", "device name")
	return cmd
}

func monitorCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "monitor [link|addr|route|all]",
		Aliases: []string{"mon"},
		Short:   "Monitor network events in real-time",
		RunE: func(cmd *cobra.Command, args []string) error {
			filter := pkgnet.MonitorAll
			if len(args) > 0 {
				switch args[0] {
				case "link":
					filter = pkgnet.MonitorLink
				case "addr", "address":
					filter = pkgnet.MonitorAddr
				case "route":
					filter = pkgnet.MonitorRoute
				case "neigh", "neighbour":
					filter = pkgnet.MonitorNeigh
				case "all":
					filter = pkgnet.MonitorAll
				default:
					return fmt.Errorf("unknown monitor type: %s", args[0])
				}
			}

			c, err := newClient()
			if err != nil {
				return err
			}

			opts := fmtOpts()
			w := opts.Writer
			stopCh := make(chan struct{})

			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
			go func() {
				<-sigCh
				close(stopCh)
			}()

			return c.Monitor(filter, func(ev pkgnet.Event) {
				fmt.Fprintln(w, ev.Message)
			}, stopCh)
		},
	}
}

func ruleCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "rule",
		Aliases: []string{"ru", "rul"},
		Short:   "Policy routing rules",
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("ip rule: %w (macOS uses scoped routing via RTF_IFSCOPE instead)", pkgnet.ErrNotSupported)
		},
	}
}

func wifiCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "wifi",
		Aliases: []string{"wi", "wif", "wlan"},
		Short:   "Wi-Fi interface details (macOS extension)",
	}
	cmd.AddCommand(wifiShowCmd())
	cmd.RunE = wifiShowCmd().RunE
	return cmd
}

func wifiShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "show [INTERFACE]",
		Short:   "Display Wi-Fi interface details",
		Aliases: []string{"sh", "status"},
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}

			if len(args) > 0 {
				wi, err := c.WiFiStatus(args[0])
				if err != nil {
					return err
				}
				return format.FormatWiFi(fmtOpts(), []pkgnet.WiFiInfo{*wi})
			}

			wifis, err := c.WiFiList()
			if err != nil {
				return err
			}
			if len(wifis) == 0 {
				return fmt.Errorf("no Wi-Fi interfaces found")
			}
			return format.FormatWiFi(fmtOpts(), wifis)
		},
	}
}
