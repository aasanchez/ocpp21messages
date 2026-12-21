//go:build !functional && !integration

package getchargingprofiles_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/getchargingprofiles"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		requestIdNumber = 1
	)

	requestId, err := types.NewInteger(requestIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	chargingProfileCriterion, err := types.NewChargingProfileCriterionType(
		types.ChargingProfileCriterionTypeFields{
			ChargingProfilePurpose: nil,
			StackLevel:             nil,
			ChargingProfileId:      nil,
			ChargingLimitSource:    nil,
			CustomData:             nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := getchargingprofiles.NewRequest(
		getchargingprofiles.RequestFields{
			RequestId:       requestId,
			EvseId:          nil,
			ChargingProfile: chargingProfileCriterion,
			CustomData:      nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("requestId:", request.RequestId())
	fmt.Println("chargingProfile:", request.ChargingProfile())
	// Output:
	// requestId: 1
	// chargingProfile: ChargingProfileCriterionType{}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.GetChargingProfileStatusEnumTypeAccepted

	response, err := getchargingprofiles.NewResponse(
		getchargingprofiles.ResponseFields{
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
