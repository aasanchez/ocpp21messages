//go:build !functional && !integration

package getlocallistversion_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/getlocallistversion"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	request := getlocallistversion.NewRequest(getlocallistversion.RequestFields{
		CustomData: nil,
	})

	fmt.Println("customData:", request.CustomData())
	// Output:
	// customData: <nil>
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	const (
		versionNumberNumber = 1
	)

	versionNumber, err := types.NewInteger(versionNumberNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	response := getlocallistversion.NewResponse(
		getlocallistversion.ResponseFields{
			VersionNumber: versionNumber,
			CustomData:    nil,
		},
	)

	fmt.Println("versionNumber:", response.VersionNumber())
	// Output:
	// versionNumber: 1
}
