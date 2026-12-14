package driver

import (
	"errors"
	"net"
	"testing"
)

type fakeDriver struct {
	name    string
	devices []Device
}

func (f *fakeDriver) Name() string                            { return f.name }
func (f *fakeDriver) Scan(ifaceName string) ([]Device, error) { return f.devices, nil }

func device(mac string, ip string) Device {
	hw, _ := net.ParseMAC(mac)
	return Device{MAC: hw, IP: net.ParseIP(ip)}
}

func TestScanMergesByMAC(t *testing.T) {
	first := &fakeDriver{name: "first", devices: []Device{
		device("00:00:00:00:00:02", "10.0.0.2"),
	}}
	second := &fakeDriver{name: "second", devices: []Device{
		device("00:00:00:00:00:02", "10.0.0.2"),
		device("00:00:00:00:00:01", "10.0.0.1"),
	}}

	devices, err := Scan("eth0", first, second)
	if err != nil {
		t.Fatal(err)
	}

	if len(devices) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(devices))
	}
	if devices[0].IP.String() != "10.0.0.1" || devices[0].Driver != "second" {
		t.Errorf("expected 10.0.0.1 from second, got %s from %s", devices[0].IP, devices[0].Driver)
	}
	if devices[1].IP.String() != "10.0.0.2" || devices[1].Driver != "first" {
		t.Errorf("expected 10.0.0.2 from first, got %s from %s", devices[1].IP, devices[1].Driver)
	}
}

func TestScanNoDevices(t *testing.T) {
	_, err := Scan("eth0", &fakeDriver{name: "empty"})
	if !errors.Is(err, ErrNoDevicesFound) {
		t.Errorf("expected ErrNoDevicesFound, got %v", err)
	}
}
