// Command probe lists and reads every supported device without starting the desktop UI.
package main

import (
	"context"
	"fmt"
	"os"

	"mouse-battery/internal/battery"
	"mouse-battery/internal/drivers"
)

func formatSample(s battery.Sample) string {
	switch s.Charge {
	case battery.Charging:
		if s.Percent >= 0 {
			return fmt.Sprintf("充电中 (%d%%)", s.Percent)
		}
		return "充电中"
	case battery.Full:
		return fmt.Sprintf("%d%% (已充满)", s.Percent)
	default:
		return fmt.Sprintf("%d%%", s.Percent)
	}
}

func main() {
	ctx := context.Background()
	devices, err := drivers.Discover(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if len(devices) == 0 {
		fmt.Println("未发现已识别的鼠标")
		os.Exit(1)
	}
	failed := err != nil
	for _, device := range devices {
		sample, readErr := device.ReadBattery(ctx)
		if readErr != nil {
			fmt.Fprintf(os.Stderr, "%s [%s] · 暂不可读 (%v)\n", device.Name, device.Connection, readErr)
			failed = true
			continue
		}
		fmt.Printf("%s [%s] · %s\n", device.Name, device.Connection, formatSample(sample))
	}
	if failed {
		os.Exit(1)
	}
}
