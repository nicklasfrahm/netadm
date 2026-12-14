package nsdp

import (
	"errors"

	"github.com/nicklasfrahm/netadm/pkg/driver"
)

// Driver discovers devices via NSDP.
type Driver struct {
	options []Option
}

// NewDriver returns a driver that uses the options for every operation.
func NewDriver(options ...Option) *Driver {
	return &Driver{options: options}
}

// Name returns the name of the driver.
func (d *Driver) Name() string {
	return "nsdp"
}

// Scan returns all devices that respond to NSDP on the network interface.
func (d *Driver) Scan(ifaceName string) ([]driver.Device, error) {
	keys := []string{"name", "model", "mac", "ip", "dhcp", "firmware"}
	options := append([]Option{WithInterfaceName(ifaceName)}, d.options...)

	found, err := Get("all", keys, options...)
	if errors.Is(err, ErrNoDevicesFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	devices := make([]driver.Device, len(found))
	for i, device := range found {
		dhcp := device.DHCP
		devices[i] = driver.Device{
			Name:     device.Name,
			Model:    device.Model,
			MAC:      device.MAC,
			IP:       device.IP,
			DHCP:     &dhcp,
			Firmware: device.Firmware,
		}
	}

	return devices, nil
}
