package drivers

import (
	"errors"
	"testing"

	"mouse-battery/internal/battery"
)

func TestVKReplyIdentityChargeAndConnect(t *testing.T) {
	// Full over USB: charge=2, q_value=100, connect=1
	full := []byte{0, 0x10, 0, 1, 0x0b, 'M', '2', '2', '0', 0x17, 3, 0x11, 1, 2, 100, 1}
	for _, b := range [][]byte{full, full[1:]} {
		s, match, err := vkSample(b)
		if !match || err != nil || s.Percent != 100 || s.Charge != battery.Full {
			t.Fatalf("full reply: %+v %t %v", s, match, err)
		}
	}

	// Charging over USB: charge=1, q_value=100 (placeholder), connect=1
	charging := []byte{0, 0x10, 0, 1, 0x0b, 'M', '2', '2', '0', 0x17, 3, 0x11, 1, 1, 100, 1}
	if s, match, err := vkSample(charging); !match || err != nil || s.Charge != battery.Charging || s.Percent != battery.PercentUnknown {
		t.Fatalf("charging reply: %+v %t %v", s, match, err)
	}

	// Discharging at 0% over 2.4 GHz: charge=0, q_value=0, connect=1
	empty := []byte{0, 0x10, 0, 1, 0x0b, 'M', '2', '2', '0', 0x84, 1, 0x11, 1, 0, 0, 1}
	if s, match, err := vkSample(empty); !match || err != nil || s.Charge != battery.Discharging || s.Percent != 0 {
		t.Fatalf("valid discharged sample lost: %+v %t %v", s, match, err)
	}

	// Offline 2.4 GHz receiver with stale cached 9%: charge=0, q_value=9, connect=0
	offline := []byte{0, 0x10, 0, 1, 0x0b, 'M', '2', '2', '0', 0x84, 1, 0x11, 1, 0, 9, 0}
	if _, match, err := vkSample(offline); !match || !errors.Is(err, errDisconnectedVK) {
		t.Fatalf("offline receiver not filtered: match=%t err=%v", match, err)
	}

	// Different VK model
	other := append([]byte(nil), full...)
	copy(other[5:9], "E023")
	if _, _, err := vkSample(other); !errors.Is(err, errDifferentVK) {
		t.Fatal("different VK model accepted")
	}
}
