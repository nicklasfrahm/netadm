package upnp

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/nicklasfrahm/netadm/pkg/driver"
)

// Driver discovers devices via UPnP.
type Driver struct {
	timeout time.Duration
}

// NewDriver returns a driver that waits for responses for the timeout.
// Devices delay their response randomly by up to one second, so the
// timeout should be longer than that.
func NewDriver(timeout time.Duration) *Driver {
	return &Driver{timeout: timeout}
}

// Name returns the name of the driver.
func (d *Driver) Name() string {
	return "upnp"
}

// Scan returns all Netgear switches that respond to UPnP on the network interface.
func (d *Driver) Scan(ifaceName string) ([]driver.Device, error) {
	iface, err := net.InterfaceByName(ifaceName)
	if err != nil {
		return nil, fmt.Errorf(`interface not found with name "%s"`, ifaceName)
	}

	ctx, cancel := context.WithTimeout(context.Background(), d.timeout)
	defer cancel()

	return Discover(ctx, iface)
}
