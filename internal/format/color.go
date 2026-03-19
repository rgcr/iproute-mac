package format

import "fmt"

// ANSI color codes matching Linux iproute2 dark-background palette.
const (
	colorReset         = "\033[0m"
	colorRed           = "\033[31m"
	colorGreen         = "\033[32m"
	colorYellow        = "\033[33m"
	colorBlue          = "\033[34m"
	colorMagenta       = "\033[35m"
	colorCyan          = "\033[36m"
	colorBold          = "\033[1m"
	colorBoldRed       = "\033[1;31m"
	colorBoldGreen     = "\033[1;32m"
	colorBoldYellow    = "\033[1;33m"
	colorBoldLightBlue = "\033[1;94m"
	colorBoldMagenta   = "\033[1;35m"
	colorBoldCyan      = "\033[1;36m"
)

// Linux iproute2 color mapping (dark background):
//   IFNAME       = bold cyan
//   MAC          = bold yellow
//   INET (IPv4)  = bold magenta
//   INET6 (IPv6) = bold light blue
//   OPER UP      = bold green
//   OPER DOWN    = bold red

func colorize(enabled bool, color, text string) string {
	if !enabled {
		return text
	}
	return fmt.Sprintf("%s%s%s", color, text, colorReset)
}

// colorIfName colors an interface name (bold cyan).
func colorIfName(enabled bool, text string) string {
	return colorize(enabled, colorBoldCyan, text)
}

// colorMAC colors a hardware address (bold yellow).
func colorMAC(enabled bool, text string) string {
	return colorize(enabled, colorBoldYellow, text)
}

// colorInet colors an IPv4 address (bold magenta).
func colorInet(enabled bool, text string) string {
	return colorize(enabled, colorBoldMagenta, text)
}

// colorInet6 colors an IPv6 address (bold light blue).
func colorInet6(enabled bool, text string) string {
	return colorize(enabled, colorBoldLightBlue, text)
}

// colorOperState colors the operational state (green=UP, red=DOWN).
func colorOperState(enabled bool, state string) string {
	switch state {
	case "UP":
		return colorize(enabled, colorBoldGreen, state)
	case "DOWN":
		return colorize(enabled, colorBoldRed, state)
	default:
		return state
	}
}

// colorFlags colors the flags string (bold).
func colorFlags(enabled bool, text string) string {
	return colorize(enabled, colorBold, text)
}
