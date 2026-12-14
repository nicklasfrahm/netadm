package upnp

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// rootDescGS308EPP is the description served by a GS308EPP with firmware V2.0.0.5.
const rootDescGS308EPP = `<?xml version="1.0"?><root xmlns="urn:schemas-upnp-org:device-1-0" configId="7544"><specVersion><major>1</major><minor>1</minor></specVersion><device><deviceType>urn:schemas-upnp-org:device:InternetGatewayDevice:1</deviceType><friendlyName>gs308epp-0001-AC71A8</friendlyName><manufacturer>NETGEAR</manufacturer><modelDescription>NETGEAR Switch</modelDescription><modelName>GS308EPP</modelName><modelNumber>GS308EPP</modelNumber><firmwareVersion>V2.0.0.5</firmwareVersion><macAddress>C8:9E:43:AC:71:A8</macAddress><subMask>255.255.255.0</subMask></device></root>`

func TestDescribe(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(rootDescGS308EPP))
	}))
	defer server.Close()

	device, err := describe(server.URL + "/rootDesc.xml")
	if err != nil {
		t.Fatal(err)
	}

	if device.Name != "gs308epp-0001" {
		t.Errorf("expected name %q, got %q", "gs308epp-0001", device.Name)
	}
	if device.Model != "GS308EPP" {
		t.Errorf("expected model %q, got %q", "GS308EPP", device.Model)
	}
	if device.MAC.String() != "c8:9e:43:ac:71:a8" {
		t.Errorf("expected MAC %q, got %q", "c8:9e:43:ac:71:a8", device.MAC)
	}
	if device.Firmware != "V2.0.0.5" {
		t.Errorf("expected firmware %q, got %q", "V2.0.0.5", device.Firmware)
	}
}
