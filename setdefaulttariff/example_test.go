//go:build !functional && !integration

package setdefaulttariff_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/setdefaulttariff"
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

	tariffId, err := types.NewString60("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	currency, err := types.NewString3("EUR")
	if err != nil {
		fmt.Println(err)

		return
	}

	tariff, err := types.NewTariffType(types.TariffTypeFields{
		TariffId:         tariffId,
		Currency:         currency,
		ValidFrom:        nil,
		Description:      nil,
		Energy:           nil,
		ChargingTime:     nil,
		IdleTime:         nil,
		FixedFee:         nil,
		MinCost:          nil,
		MaxCost:          nil,
		ReservationTime:  nil,
		ReservationFixed: nil,
		CustomData:       nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := setdefaulttariff.NewRequest(setdefaulttariff.RequestFields{
		EvseId:     evseId,
		Tariff:     tariff,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("evseId:", request.EvseId())
	fmt.Println("tariff:", request.Tariff())
	// Output:
	// evseId: 1
	// tariff: TariffType{tariffId: example, currency: EUR}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := setdefaulttariff.NewResponse(
		setdefaulttariff.ResponseFields{
			Status:     types.TariffSetStatusEnumTypeAccepted,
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
