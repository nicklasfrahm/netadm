package upnp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/nicklasfrahm/netadm/pkg/driver"
)

const (
	// MulticastAddr is the multicast group devices listen on for searches.
	MulticastAddr = "239.255.255.250:1900"
	// NetgearSwitchServer is the token that Netgear switches put into the
	// SERVER header of their search responses, such as the GS308EPP with
	// firmware V2, which dropped NSDP in favor of UPnP for discovery.
	NetgearSwitchServer = "netgear_switch"
)

// rootDescription is the subset of the UPnP device description we use.
type rootDescription struct {
	Device struct {
		FriendlyName    string `xml:"friendlyName"`
		ModelName       string `xml:"modelName"`
		FirmwareVersion string `xml:"firmwareVersion"`
		MACAddress      string `xml:"macAddress"`
	} `xml:"device"`
}

// Discover sends an SSDP search on the IPv4 address of the interface and
// returns the Netgear switches that respond before the context expires.
func Discover(ctx context.Context, iface *net.Interface) ([]driver.Device, error) {
	ip, err := interfaceIPv4(iface)
	if err != nil {
		return nil, err
	}

	// Binding to the address of the interface makes the kernel send the
	// multicast search out of that interface instead of the default route.
	socket, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ip})
	if err != nil {
		return nil, err
	}
	defer socket.Close()

	group, err := net.ResolveUDPAddr("udp4", MulticastAddr)
	if err != nil {
		return nil, err
	}

	// Devices wait a random delay of up to MX seconds before responding.
	search := "M-SEARCH * HTTP/1.1\r\n" +
		"HOST: " + MulticastAddr + "\r\n" +
		"MAN: \"ssdp:discover\"\r\n" +
		"MX: 1\r\n" +
		"ST: upnp:rootdevice\r\n\r\n"
	if _, err := socket.WriteToUDP([]byte(search), group); err != nil {
		return nil, err
	}

	if deadline, ok := ctx.Deadline(); ok {
		socket.SetReadDeadline(deadline)
	}

	// Collect the description URLs of all Netgear switches, keyed by
	// location as devices may respond more than once.
	locations := make(map[string]net.IP)
	buf := make([]byte, 2048)
	for {
		n, addr, err := socket.ReadFromUDP(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				break
			}
			return nil, err
		}

		res, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(buf[:n])), nil)
		if err != nil {
			continue
		}
		res.Body.Close()

		if !strings.Contains(strings.ToLower(res.Header.Get("Server")), NetgearSwitchServer) {
			continue
		}
		if location := res.Header.Get("Location"); location != "" {
			locations[location] = addr.IP
		}
	}

	devices := make([]driver.Device, 0, len(locations))
	for location, ip := range locations {
		device, err := describe(location)
		if err != nil {
			return nil, err
		}
		device.IP = ip
		devices = append(devices, *device)
	}

	return devices, nil
}

// describe fetches and decodes the UPnP device description of a device.
func describe(location string) (*driver.Device, error) {
	client := http.Client{Timeout: 2 * time.Second}
	res, err := client.Get(location)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch device description from %s: %s", location, res.Status)
	}

	var desc rootDescription
	if err := xml.NewDecoder(res.Body).Decode(&desc); err != nil {
		return nil, err
	}

	mac, err := net.ParseMAC(desc.Device.MACAddress)
	if err != nil {
		return nil, err
	}

	// The friendly name is the configured switch name with the last three
	// bytes of the MAC appended, e.g. "gs308epp-0001-AC71A8".
	suffix := fmt.Sprintf("-%02X%02X%02X", mac[3], mac[4], mac[5])

	return &driver.Device{
		Name:     strings.TrimSuffix(desc.Device.FriendlyName, suffix),
		Model:    desc.Device.ModelName,
		MAC:      mac,
		Firmware: desc.Device.FirmwareVersion,
	}, nil
}

// interfaceIPv4 returns the first IPv4 address of the interface.
func interfaceIPv4(iface *net.Interface) (net.IP, error) {
	addrs, err := iface.Addrs()
	if err != nil {
		return nil, err
	}
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && ipNet.IP.To4() != nil {
			return ipNet.IP, nil
		}
	}
	return nil, fmt.Errorf(`interface "%s" has no IPv4 address`, iface.Name)
}
