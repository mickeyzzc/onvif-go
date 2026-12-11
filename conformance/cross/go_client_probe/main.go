// Cross-library ONVIF client probe (P2): drive a foreign server with the
// real Go client.
//
//	go run ./conformance/cross/go_client_probe <device-url> [user] [password]
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mickeyzzc/onvif-go/v2/onvif"
)

func main() {
	url := "http://127.0.0.1:18443/onvif/device_service"
	user, password := "admin", "conformance-password"
	if len(os.Args) > 1 {
		url = os.Args[1]
	}
	if len(os.Args) > 3 {
		user, password = os.Args[2], os.Args[3]
	}
	client, err := onvif.NewClient(url, onvif.WithCredentials(user, password))
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	// Foreign servers may serve Media on its own path: resolve the
	// service endpoints from GetServices/GetCapabilities first.
	if err := client.Initialize(ctx); err != nil {
		panic(fmt.Sprintf("Initialize: %v", err))
	}

	info, err := client.Device().GetDeviceInformation(ctx)
	if err != nil {
		panic(fmt.Sprintf("GetDeviceInformation: %v", err))
	}
	fmt.Printf("device: mfr=%s model=%s fw=%s sn=%s hw=%s\n",
		info.Manufacturer, info.Model, info.FirmwareVersion, info.SerialNumber, info.HardwareID)

	caps, err := client.Device().GetCapabilities(ctx)
	if err != nil {
		panic(fmt.Sprintf("GetCapabilities: %v", err))
	}
	fmt.Printf("capabilities: device=%v media=%v events=%v ptz=%v\n",
		caps.Device != nil, caps.Media != nil, caps.Events != nil, caps.PTZ != nil)

	profiles, err := client.Media().GetProfiles(ctx)
	if err != nil {
		panic(fmt.Sprintf("GetProfiles: %v", err))
	}
	if len(profiles) == 0 {
		panic("GetProfiles returned no profile")
	}
	fmt.Printf("profiles: %d first=%s name=%s\n", len(profiles), profiles[0].Token, profiles[0].Name)

	uri, err := client.Media().GetStreamURI(ctx, profiles[0].Token)
	if err != nil {
		panic(fmt.Sprintf("GetStreamURI: %v", err))
	}
	fmt.Printf("stream uri: %s\n", uri.URI)
	if uri.URI == "" {
		panic("empty stream URI")
	}
	fmt.Println("cross-client probe OK")
}
