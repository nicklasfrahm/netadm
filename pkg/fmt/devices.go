package fmt

import (
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"

	"github.com/nicklasfrahm/netadm/pkg/driver"
)

// Devices prints the devices found by the drivers as a table. Values
// that a driver can not provide are printed as "-".
func Devices(output io.Writer, devices []driver.Device) {
	w := tabwriter.NewWriter(output, 0, 0, 4, ' ', tabwriter.TabIndent)

	fmt.Fprintln(w, "DRIVER\tNAME\tMODEL\tMAC\tIP\tDHCP\tFIRMWARE\t")
	for _, device := range devices {
		dhcp := "-"
		if device.DHCP != nil {
			dhcp = strconv.FormatBool(*device.DHCP)
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t\n",
			device.Driver,
			orDash(device.Name),
			orDash(device.Model),
			device.MAC,
			device.IP,
			dhcp,
			orDash(device.Firmware),
		)
	}

	w.Flush()
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
