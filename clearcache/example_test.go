//go:build !functional && !integration

package clearcache_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/clearcache"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	request := clearcache.NewRequest(clearcache.RequestFields{
		CustomData: nil,
	})

	fmt.Println("customData:", request.CustomData())
	// Output:
	// customData: <nil>
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := clearcache.NewResponse(clearcache.ResponseFields{
		Status:     types.ClearCacheStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Accepted
}
