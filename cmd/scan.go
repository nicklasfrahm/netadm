package cmd

import (
	"os"
	"time"

	"github.com/nicklasfrahm/netadm/pkg/driver"
	"github.com/nicklasfrahm/netadm/pkg/fmt"
	"github.com/nicklasfrahm/netadm/pkg/nsdp"
	"github.com/nicklasfrahm/netadm/pkg/upnp"
	"github.com/spf13/cobra"
)

// upnpTimeout is how long to wait for UPnP responses. Devices
// delay their response randomly by up to one second.
const upnpTimeout = 1500 * time.Millisecond

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan for devices",
	Long: `Scan for devices in your local network.

Devices are discovered via NSDP and via UPnP,
as newer firmware of some switches, such as
the GS308EPP V2, no longer supports NSDP.
The DRIVER column shows the protocol that
found the device. Only devices found via
NSDP can be managed by netadm.

The program will exit with a non-zero exit
code if the scan does not return anything.

If your scan doesn't return any devices
despite them being present on your network
please increase the timeout and try again.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		devices, err := driver.Scan(interfaceName,
			nsdp.NewDriver(
				nsdp.WithRetries(retries),
				nsdp.WithTimeout(timeout),
			),
			upnp.NewDriver(upnpTimeout),
		)
		if err != nil {
			return err
		}

		// Print results.
		fmt.Devices(os.Stdout, devices)

		return nil
	},
}

func init() {
	scanCmd.Flags().StringVarP(&interfaceName, "interface", "i", "", "name of the interface to use")
	scanCmd.MarkFlagRequired("interface")

	rootCmd.AddCommand(scanCmd)
}
