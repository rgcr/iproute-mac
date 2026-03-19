package format

import (
	"fmt"

	pkgnet "github.com/rgcr/iproute-mac/pkg/net"
)

// FormatWiFi writes Wi-Fi interface details.
func FormatWiFi(opts *Options, wifis []pkgnet.WiFiInfo) error {
	if opts.Mode == ModeJSON {
		jw := make([]jsonWiFi, len(wifis))
		for i, w := range wifis {
			jw[i] = jsonWiFi{
				Interface: w.Interface,
				SSID:      w.SSID,
				BSSID:     w.BSSID,
				Channel:   w.Channel,
				Band:      w.Band,
				RSSI:      w.RSSI,
				Noise:     w.Noise,
				TxRate:    w.TxRate,
				TxPower:   w.TxPower,
				Security:  w.Security,
			}
		}
		return writeJSONTyped(opts, jw)
	}

	w := opts.writer()
	c := opts.Color
	for _, wi := range wifis {
		fmt.Fprintf(w, "%s:\n", colorIfName(c, wi.Interface))
		if wi.SSID != "" {
			fmt.Fprintf(w, "    ssid %s\n", wi.SSID)
		}
		if wi.BSSID != "" {
			fmt.Fprintf(w, "    bssid %s\n", colorMAC(c, wi.BSSID))
		}
		fmt.Fprintf(w, "    channel %d (%s)\n", wi.Channel, wi.Band)
		fmt.Fprintf(w, "    signal %d dBm  noise %d dBm\n", wi.RSSI, wi.Noise)
		fmt.Fprintf(w, "    tx-rate %.0f Mbps  tx-power %d mW\n", wi.TxRate, wi.TxPower)
		if wi.Security != "" {
			fmt.Fprintf(w, "    security %s\n", wi.Security)
		}
	}
	return nil
}

type jsonWiFi struct {
	Interface string  `json:"ifname"`
	SSID      string  `json:"ssid,omitempty"`
	BSSID     string  `json:"bssid,omitempty"`
	Channel   int     `json:"channel"`
	Band      string  `json:"band"`
	RSSI      int     `json:"rssi_dbm"`
	Noise     int     `json:"noise_dbm"`
	TxRate    float64 `json:"tx_rate_mbps"`
	TxPower   int     `json:"tx_power_mw"`
	Security  string  `json:"security"`
}
