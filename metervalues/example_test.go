//go:build !functional && !integration

package metervalues_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/metervalues"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		evseIdNumber = 1
	)

	evseId, err := types.NewInteger(evseIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	value, err := types.NewDecimal("1")
	if err != nil {
		fmt.Println(err)

		return
	}

	sampledValue, err := types.NewSampledValueType(types.SampledValueTypeFields{
		Value:            value,
		Measurand:        nil,
		Context:          nil,
		Phase:            nil,
		Location:         nil,
		SignedMeterValue: nil,
		UnitOfMeasure:    nil,
		CustomData:       nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	meterValue, err := types.NewMeterValueType(types.MeterValueTypeFields{
		Timestamp:    timestamp,
		SampledValue: []types.SampledValueType{sampledValue},
		CustomData:   nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := metervalues.NewRequest(metervalues.RequestFields{
		EvseId:     evseId,
		MeterValue: []types.MeterValueType{meterValue},
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("evseId:", request.EvseId())
	// Output:
	// evseId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := metervalues.NewResponse(metervalues.ResponseFields{
		CustomData: nil,
	})

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
