// Package driver defines the interface that protocols
// implement to discover devices on the network.
package driver

import (
	"bytes"
	"errors"
	"net"
	"sort"
)

// ErrNoDevicesFound is returned if no driver found any devices.
var ErrNoDevicesFound = errors.New("no devices found")

// Device is a network device as seen by a driver.
type Device struct {
	// Driver is the name of the driver that found the device.
	Driver string
	Name   string
	Model  string
	MAC    net.HardwareAddr
	IP     net.IP
	// DHCP is nil if the driver can not tell whether DHCP is enabled.
	DHCP     *bool
	Firmware string
}

// Driver discovers devices via a specific protocol.
type Driver interface {
	// Name returns the short name of the driver, such as "nsdp".
	Name() string
	// Scan returns the devices that respond on the network interface.
	Scan(ifaceName string) ([]Device, error)
}

// Scan runs the drivers in order and merges their results by MAC address.
// If several drivers find the same device, the earlier driver wins.
func Scan(ifaceName string, drivers ...Driver) ([]Device, error) {
	devices := make([]Device, 0)
	seen := make(map[string]bool)

	for _, d := range drivers {
		found, err := d.Scan(ifaceName)
		if err != nil {
			return nil, err
		}

		for _, device := range found {
			if seen[device.MAC.String()] {
				continue
			}
			seen[device.MAC.String()] = true

			device.Driver = d.Name()
			devices = append(devices, device)
		}
	}

	if len(devices) == 0 {
		return nil, ErrNoDevicesFound
	}

	// Sort by IP address to get a stable output.
	sort.Slice(devices, func(i, j int) bool {
		return bytes.Compare(devices[i].IP.To16(), devices[j].IP.To16()) < 0
	})

	return devices, nil
}
