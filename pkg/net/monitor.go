package net

import "fmt"

// MonitorFunc is called for each network event.
type MonitorFunc func(Event)

// Monitor listens for real-time network events and calls fn for each.
// It blocks until stopCh is closed.
func (c *Client) Monitor(filter MonitorType, fn MonitorFunc, stopCh <-chan struct{}) error {
	eventCh := make(chan RawMonitorEvent, 64)
	errCh := make(chan error, 1)

	go func() {
		errCh <- c.backend.Monitor(eventCh, stopCh)
	}()

	for {
		select {
		case raw := <-eventCh:
			ev := convertMonitorEvent(raw, filter)
			if ev != nil {
				fn(*ev)
			}
		case err := <-errCh:
			return err
		case <-stopCh:
			return nil
		}
	}
}

func convertMonitorEvent(raw RawMonitorEvent, filter MonitorType) *Event {
	var evType MonitorType
	var msg string

	switch {
	case raw.Type == 0xe || raw.Type == 0x12: // RTM_IFINFO, RTM_IFINFO2
		evType = MonitorLink
		msg = fmt.Sprintf("[LINK] %s: %s", raw.Interface, raw.TypeName)

	case raw.Type == 0xc || raw.Type == 0xd: // RTM_NEWADDR, RTM_DELADDR
		evType = MonitorAddr
		action := "add"
		if raw.Type == 0xd {
			action = "del"
		}
		addr := ""
		if raw.Addr != nil {
			addr = raw.Addr.String()
		}
		msg = fmt.Sprintf("[ADDR] %s %s dev %s", action, addr, raw.Interface)

	case raw.Type >= 0x1 && raw.Type <= 0x4: // RTM_ADD, DELETE, CHANGE, GET
		evType = MonitorRoute
		action := raw.TypeName
		dst := "default"
		if raw.Destination != nil {
			dst = raw.Destination.String()
		}
		msg = fmt.Sprintf("[ROUTE] %s %s", action, dst)
		if raw.Gateway != nil {
			msg += fmt.Sprintf(" via %s", raw.Gateway)
		}
		if raw.Interface != "" {
			msg += fmt.Sprintf(" dev %s", raw.Interface)
		}

	case raw.Type == 0xf || raw.Type == 0x10: // RTM_NEWMADDR, RTM_DELMADDR
		evType = MonitorNeigh
		msg = fmt.Sprintf("[MADDR] %s dev %s", raw.TypeName, raw.Interface)

	default:
		evType = MonitorAll
		msg = fmt.Sprintf("[%s] dev %s", raw.TypeName, raw.Interface)
	}

	if filter != MonitorAll && filter != evType {
		return nil
	}

	return &Event{
		Type:    evType,
		Message: msg,
	}
}
