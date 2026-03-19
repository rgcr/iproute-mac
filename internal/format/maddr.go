package format

import (
	"fmt"

	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

// FormatMcastAddrs writes multicast group memberships.
func FormatMcastAddrs(opts *Options, entries []pkgnet.McastEntry) error {
	if opts.Mode == ModeJSON {
		jm := make([]jsonMcast, len(entries))
		for i, e := range entries {
			jm[i] = jsonMcast{
				Dev:    e.Interface,
				Family: e.Family,
				Group:  e.Group,
			}
		}
		return writeJSONTyped(opts, jm)
	}

	w := opts.writer()
	c := opts.Color
	curIface := ""
	for _, e := range entries {
		if e.Interface != curIface {
			if curIface != "" {
				fmt.Fprintln(w)
			}
			fmt.Fprintf(w, "%s\n", colorIfName(c, e.Interface))
			curIface = e.Interface
		}
		fmt.Fprintf(w, "\t%-6s %s\n", e.Family, e.Group)
	}
	return nil
}

type jsonMcast struct {
	Dev    string `json:"dev"`
	Family string `json:"family"`
	Group  string `json:"group"`
}
