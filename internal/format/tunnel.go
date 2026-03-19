package format

import (
	"fmt"

	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

// FormatTunnels writes tunnel interface info.
func FormatTunnels(opts *Options, tunnels []pkgnet.TunnelInfo) error {
	if opts.Mode == ModeJSON {
		jt := make([]jsonTunnel, len(tunnels))
		for i, t := range tunnels {
			jt[i] = jsonTunnel{
				Name:  t.Name,
				Type:  t.Type,
				MTU:   t.MTU,
				Up:    t.Up,
				Flags: linkFlagsToStrings(t.Flags),
			}
		}
		return writeJSONTyped(opts, jt)
	}

	w := opts.writer()
	c := opts.Color
	for _, t := range tunnels {
		state := "DOWN"
		if t.Up {
			state = "UP"
		}
		flags := formatLinkFlags(t.Flags)
		fmt.Fprintf(w, "%s: <%s> mtu %d type %s state %s\n",
			colorIfName(c, t.Name),
			colorFlags(c, flags),
			t.MTU,
			t.Type,
			colorOperState(c, state))
	}
	return nil
}

type jsonTunnel struct {
	Name  string   `json:"ifname"`
	Type  string   `json:"type"`
	MTU   int      `json:"mtu"`
	Up    bool     `json:"up"`
	Flags []string `json:"flags"`
}
