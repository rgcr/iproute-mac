package net

// WiFiList returns Wi-Fi status for all Wi-Fi interfaces.
func (c *Client) WiFiList() ([]WiFiInfo, error) {
	ifaces := c.backend.WiFiInterfaces()
	var result []WiFiInfo
	for _, name := range ifaces {
		raw, err := c.backend.WiFiStatus(name)
		if err != nil {
			continue // skip interfaces that error
		}
		result = append(result, WiFiInfo{
			Interface: raw.Interface,
			SSID:      raw.SSID,
			BSSID:     raw.BSSID,
			Channel:   raw.Channel,
			Band:      raw.Band,
			RSSI:      raw.RSSI,
			Noise:     raw.Noise,
			TxRate:    raw.TxRate,
			TxPower:   raw.TxPower,
			Security:  raw.Security,
		})
	}
	return result, nil
}

// WiFiStatus returns Wi-Fi status for a specific interface (or default).
func (c *Client) WiFiStatus(ifname string) (*WiFiInfo, error) {
	raw, err := c.backend.WiFiStatus(ifname)
	if err != nil {
		return nil, wrapSyscallErr("wifi status", err)
	}
	return &WiFiInfo{
		Interface: raw.Interface,
		SSID:      raw.SSID,
		BSSID:     raw.BSSID,
		Channel:   raw.Channel,
		Band:      raw.Band,
		RSSI:      raw.RSSI,
		Noise:     raw.Noise,
		TxRate:    raw.TxRate,
		TxPower:   raw.TxPower,
		Security:  raw.Security,
	}, nil
}
