//go:build darwin

package darwin

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework CoreWLAN -framework Foundation

#import <CoreWLAN/CoreWLAN.h>
#import <Foundation/Foundation.h>

typedef struct {
    char ifname[32];
    char ssid[256];
    char bssid[32];
    int  channel;
    int  band;       // 2 = 2.4GHz, 5 = 5GHz, 6 = 6GHz
    int  rssi;       // dBm
    int  noise;      // dBm
    double txRate;   // Mbps
    int  txPower;    // mW
    int  security;   // CWSecurity enum
    int  ok;         // 1 if valid
} wifi_info_t;

static wifi_info_t get_wifi_info(const char *ifname) {
    wifi_info_t info = {0};
    @autoreleasepool {
        CWWiFiClient *client = [CWWiFiClient sharedWiFiClient];
        CWInterface *iface = nil;
        if (ifname && ifname[0]) {
            iface = [client interfaceWithName:[NSString stringWithUTF8String:ifname]];
        } else {
            iface = [client interface];
        }
        if (!iface) return info;

        info.ok = 1;
        const char *name = [[iface interfaceName] UTF8String];
        if (name) strncpy(info.ifname, name, sizeof(info.ifname)-1);

        const char *ssid = [[iface ssid] UTF8String];
        if (ssid) strncpy(info.ssid, ssid, sizeof(info.ssid)-1);

        const char *bssid = [[iface bssid] UTF8String];
        if (bssid) strncpy(info.bssid, bssid, sizeof(info.bssid)-1);

        CWChannel *ch = [iface wlanChannel];
        if (ch) {
            info.channel = (int)[ch channelNumber];
            switch ([ch channelBand]) {
                case kCWChannelBand2GHz: info.band = 2; break;
                case kCWChannelBand5GHz: info.band = 5; break;
                case kCWChannelBand6GHz: info.band = 6; break;
                default: info.band = 0; break;
            }
        }

        info.rssi = (int)[iface rssiValue];
        info.noise = (int)[iface noiseMeasurement];
        info.txRate = [iface transmitRate];
        info.txPower = (int)[iface transmitPower];
        info.security = (int)[iface security];
    }
    return info;
}

// List all Wi-Fi interface names.
static int list_wifi_interfaces(char names[][32], int max) {
    int count = 0;
    @autoreleasepool {
        CWWiFiClient *client = [CWWiFiClient sharedWiFiClient];
        NSArray<NSString*> *ifnames = [client interfaceNames];
        for (NSString *n in ifnames) {
            if (count >= max) break;
            strncpy(names[count], [n UTF8String], 31);
            count++;
        }
    }
    return count;
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// WiFiInfo holds Wi-Fi interface details from CoreWLAN.
type WiFiInfo struct {
	Interface string
	SSID      string
	BSSID     string
	Channel   int
	Band      string // "2.4GHz", "5GHz", "6GHz"
	RSSI      int    // dBm
	Noise     int    // dBm
	TxRate    float64 // Mbps
	TxPower   int    // mW
	Security  string
}

// WiFiInterfaces returns names of all Wi-Fi interfaces.
func WiFiInterfaces() []string {
	var names [8][32]C.char
	n := C.list_wifi_interfaces(&names[0], 8)
	result := make([]string, int(n))
	for i := 0; i < int(n); i++ {
		result[i] = C.GoString(&names[i][0])
	}
	return result
}

// WiFiStatus returns Wi-Fi info for the given interface (or default if empty).
func WiFiStatus(ifname string) (*WiFiInfo, error) {
	var cname *C.char
	if ifname != "" {
		cname = C.CString(ifname)
		defer C.free(unsafe.Pointer(cname))
	}
	info := C.get_wifi_info(cname)
	if info.ok == 0 {
		return nil, fmt.Errorf("no Wi-Fi interface found")
	}

	return &WiFiInfo{
		Interface: C.GoString(&info.ifname[0]),
		SSID:      C.GoString(&info.ssid[0]),
		BSSID:     C.GoString(&info.bssid[0]),
		Channel:   int(info.channel),
		Band:      bandName(int(info.band)),
		RSSI:      int(info.rssi),
		Noise:     int(info.noise),
		TxRate:    float64(info.txRate),
		TxPower:   int(info.txPower),
		Security:  securityName(int(info.security)),
	}, nil
}

func bandName(b int) string {
	switch b {
	case 2:
		return "2.4GHz"
	case 5:
		return "5GHz"
	case 6:
		return "6GHz"
	default:
		return "unknown"
	}
}

func securityName(s int) string {
	switch s {
	case 0:
		return "none"
	case 1:
		return "WEP"
	case 2:
		return "WPA Personal"
	case 3:
		return "WPA Personal Mixed"
	case 4:
		return "WPA2 Personal"
	case 5:
		return "Personal"
	case 6:
		return "Dynamic WEP"
	case 7:
		return "WPA Enterprise"
	case 8:
		return "WPA Enterprise Mixed"
	case 9:
		return "WPA2 Enterprise"
	case 10:
		return "Enterprise"
	case 11:
		return "WPA3 Personal"
	case 12:
		return "WPA3 Enterprise"
	case 13:
		return "WPA3 Transition"
	default:
		return "unknown"
	}
}
