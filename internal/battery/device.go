// Package battery defines devices and the state shared by all displays.
package battery

import (
	"context"
	"fmt"
)

// ChargeState describes whether a device is discharging, actively charging, or full.
type ChargeState uint8

const (
	Discharging ChargeState = iota
	Charging
	Full
)

// PercentUnknown indicates the device did not report a real battery percentage
// (for example, while charging on firmware that reports a fixed placeholder).
const PercentUnknown = -1

// Sample represents one battery reading from a mouse.
type Sample struct {
	Percent int
	Charge  ChargeState
}

// Device describes one identifiable mouse. ID is an instance key, not a model name.
// Read is bound to this device and may reuse a sample obtained during discovery.
type Device struct {
	ID, Name, Connection string
	Read                 func(context.Context) (Sample, error)
}

func (d Device) ReadBattery(ctx context.Context) (Sample, error) {
	s, err := d.Read(ctx)
	if err != nil {
		return Sample{}, err
	}
	if s.Percent == PercentUnknown {
		if s.Charge != Charging {
			return Sample{}, fmt.Errorf("%s returned unknown battery level while not charging", d.Name)
		}
		return s, nil
	}
	if s.Percent < 0 || s.Percent > 100 {
		return Sample{}, fmt.Errorf("%s returned invalid battery level %d", d.Name, s.Percent)
	}
	return s, nil
}

type Discover func(context.Context) ([]Device, error)

type Status uint8

const (
	Reading Status = iota + 1
	Ready
	Disconnected
	Unavailable
)

type Entry struct{ ID, Name, Connection string }

type Snapshot struct {
	Devices  []Entry
	Selected Entry
	Status   Status
	Percent  int         // meaningful only when Status == Ready (PercentUnknown when unknown while charging)
	Charge   ChargeState // meaningful only when Status == Ready
}

func (s Snapshot) HasPercent() bool {
	return s.Status == Ready && s.Percent >= 0
}
