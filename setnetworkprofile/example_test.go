//go:build !functional && !integration

package setnetworkprofile_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/setnetworkprofile"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		configurationSlotNumber = 1
		messageTimeoutNumber    = 1
		securityProfileNumber   = 1
	)

	configurationSlot, err := types.NewInteger(configurationSlotNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	messageTimeout, err := types.NewInteger(messageTimeoutNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	ocppCsmsUrl, err := types.NewString2000("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	securityProfile, err := types.NewInteger(securityProfileNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	networkConnectionProfile, err := types.NewNetworkConnectionProfileType(
		types.NetworkConnectionProfileTypeFields{
			OcppVersion:       nil,
			OcppInterface:     types.OCPPInterfaceEnumTypeWired0,
			OcppTransport:     types.OCPPTransportEnumTypeJSON,
			MessageTimeout:    messageTimeout,
			OcppCsmsUrl:       ocppCsmsUrl,
			SecurityProfile:   securityProfile,
			Identity:          nil,
			BasicAuthPassword: nil,
			Vpn:               nil,
			Apn:               nil,
			CustomData:        nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := setnetworkprofile.NewRequest(
		setnetworkprofile.RequestFields{
			ConfigurationSlot: configurationSlot,
			ConnectionData:    networkConnectionProfile,
			CustomData:        nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("configurationSlot:", request.ConfigurationSlot())
	fmt.Println("connectionData:", request.ConnectionData())
	// Output:
	// configurationSlot: 1
	// connectionData: NetworkConnectionProfileType{ocppInterface: Wired0, ocppTransport: JSON, messageTimeout: 1, ocppCsmsUrl: example, securityProfile: 1}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.SetNetworkProfileStatusEnumTypeAccepted

	response, err := setnetworkprofile.NewResponse(
		setnetworkprofile.ResponseFields{
			Status:     status,
			StatusInfo: nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Accepted
}
