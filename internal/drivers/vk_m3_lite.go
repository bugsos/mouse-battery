package drivers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/telesma-app/hid"

	"mouse-battery/internal/battery"
	"mouse-battery/internal/transport"
)

func init() {
	driver := &vkM3Lite{}
	register(driver.discover)
}

// A plugged-in receiver alone does not identify the paired mouse.
type vkM3Lite struct{ verified map[string]bool }

func vkConnection(info *hid.DeviceInfo) string {
	if info.VendorID.Value == nil || info.ProductID.Value == nil {
		return ""
	}
	vid, pid := *info.VendorID.Value, *info.ProductID.Value
	control := strings.Contains(strings.ToLower(info.Path), "&mi_02") ||
		(info.UsagePage == 1 && info.Usage == 0) || (info.UsagePage == 0xff01 && info.Usage == 0x10)
	if !control {
		return ""
	}
	switch {
	case vid == 0x248a && (pid == 0x5d2e || pid == 0x5c2e):
		return "USB"
	case vid == 0x249a && pid == 0x5c2f:
		return "2.4 GHz"
	}
	return ""
}

var (
	errDifferentVK    = errors.New("receiver reported a different mouse model")
	errDisconnectedVK = errors.New("receiver reported mouse disconnected")
)

// vkSample parses a 0x10 device-info reply from a VK M3 Lite mouse or 2.4 GHz receiver.
// Layout after stripping optional leading report ID 0:
//
//	body[4:8]  product_id ("M220")
//	body[12]   charge state: 0 = discharging, 1 = charging, 2 = full
//	body[13]   battery level (0-100); firmware reports a placeholder 100 while charging
//	body[14]   connect state: 0 = offline/disconnected, 1 = online
func vkSample(report []byte) (battery.Sample, bool, error) {
	body := bytes.TrimPrefix(report, []byte{0})
	if len(body) < 15 || body[0] != 0x10 || body[1] != 0 {
		return battery.Sample{}, false, nil
	}
	if string(body[4:8]) != "M220" {
		return battery.Sample{}, true, errDifferentVK
	}
	if body[14] == 0 {
		return battery.Sample{}, true, errDisconnectedVK
	}
	switch body[12] {
	case 1:
		// VK M3 Lite firmware fixes body[13] to 100 while charging and does not expose real percentage.
		return battery.Sample{Percent: battery.PercentUnknown, Charge: battery.Charging}, true, nil
	case 2:
		if body[13] > 100 {
			return battery.Sample{}, true, fmt.Errorf("VK M3 Lite 电量字段无效 (%d)", body[13])
		}
		return battery.Sample{Percent: int(body[13]), Charge: battery.Full}, true, nil
	default:
		if body[13] > 100 {
			return battery.Sample{}, true, fmt.Errorf("VK M3 Lite 电量字段无效 (%d)", body[13])
		}
		return battery.Sample{Percent: int(body[13]), Charge: battery.Discharging}, true, nil
	}
}

func readVK(ctx context.Context, path string) (battery.Sample, error) {
	ctx, cancel := context.WithTimeout(ctx, 700*time.Millisecond)
	defer cancel()
	req := make([]byte, 33)
	req[1] = 0x10
	var sample battery.Sample
	var replyErr error
	err := transport.Exchange(ctx, path, req, func(report []byte) bool {
		var matched bool
		sample, matched, replyErr = vkSample(report)
		return matched
	})
	return sample, errors.Join(err, replyErr)
}

func (v *vkM3Lite) discover(ctx context.Context, scan *transport.Scan) ([]battery.Device, error) {
	infos, err := scan.HID()
	next := make(map[string]bool)
	var found []battery.Device
	var probeErr error
	for _, info := range infos {
		connection := vkConnection(info)
		if connection == "" {
			continue
		}
		path := info.Path
		sample, readErr := readVK(ctx, path)
		if errors.Is(readErr, errDifferentVK) || errors.Is(readErr, errDisconnectedVK) {
			continue
		}
		if readErr != nil && !v.verified[path] {
			probeErr = errors.Join(probeErr, readErr)
			continue
		}
		next[path] = true
		found = append(found, battery.Device{
			ID: "vk-m3-lite/" + path, Name: "VK M3 Lite", Connection: connection,
			// This protocol returns model identity and charge in the same reply.
			Read: func(context.Context) (battery.Sample, error) { return sample, readErr },
		})
	}
	v.verified = next
	sort.Slice(found, func(i, j int) bool {
		if found[i].Connection != found[j].Connection {
			return found[i].Connection == "USB"
		}
		return found[i].ID < found[j].ID
	})
	return found, errors.Join(err, probeErr)
}
