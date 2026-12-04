package battery

import (
	"context"
	"errors"
	"testing"
)

func TestSelectedMouseAcrossDisconnectAndReadFailure(t *testing.T) {
	ctx := context.Background()
	a := Device{ID: "a", Name: "Twin", Read: func(context.Context) (Sample, error) { return Sample{Percent: 84}, nil }}
	b := Device{ID: "b", Name: "Twin", Read: func(context.Context) (Sample, error) { return Sample{Percent: 0}, nil }}
	devices := []Device{a, b}
	m := NewMonitor(func(context.Context) ([]Device, error) { return devices, nil })
	selected := Entry{ID: "b", Name: "Twin"}
	read := func() Snapshot { s, _ := m.sample(ctx, selected); return s }
	if s := read(); s.Status != Ready || s.Percent != 0 || s.Charge != Discharging || s.Selected.ID != "b" {
		t.Fatalf("selected empty battery: %+v", s)
	}
	devices = []Device{a}
	if s := read(); s.Status != Disconnected || s.Selected.ID != "b" {
		t.Fatalf("disconnected selection: %+v", s)
	}
	b.Read = func(context.Context) (Sample, error) { return Sample{}, errors.New("timeout") }
	devices = []Device{a, b}
	if s := read(); s.Status != Unavailable {
		t.Fatalf("failed read: %+v", s)
	}
	b.Read = func(context.Context) (Sample, error) {
		return Sample{Percent: PercentUnknown, Charge: Charging}, nil
	}
	devices = []Device{a, b}
	if s := read(); s.Status != Ready || s.Charge != Charging || s.HasPercent() {
		t.Fatalf("charging without percent: %+v", s)
	}
}

func TestReadBatteryValidation(t *testing.T) {
	ctx := context.Background()
	d := Device{
		ID: "x", Name: "Test",
		Read: func(context.Context) (Sample, error) {
			return Sample{Percent: PercentUnknown, Charge: Discharging}, nil
		},
	}
	if _, err := d.ReadBattery(ctx); err == nil {
		t.Fatal("expected error for unknown percent while discharging")
	}
	d.Read = func(context.Context) (Sample, error) {
		return Sample{Percent: PercentUnknown, Charge: Charging}, nil
	}
	if s, err := d.ReadBattery(ctx); err != nil || s.Charge != Charging || s.Percent != PercentUnknown {
		t.Fatalf("charging unknown percent failed: %+v %v", s, err)
	}
}
