//go:build !functional && !integration

package changetransactiontariff_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/changetransactiontariff"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	transactionId, err := types.NewIdentifierString36("example")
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

	request := changetransactiontariff.NewRequest(
		changetransactiontariff.RequestFields{
			TransactionId: transactionId,
			Tariff:        tariff,
			CustomData:    nil,
		},
	)

	fmt.Println("transactionId:", request.TransactionId())
	fmt.Println("tariff:", request.Tariff())
	// Output:
	// transactionId: example
	// tariff: TariffType{tariffId: example, currency: EUR}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := changetransactiontariff.NewResponse(
		changetransactiontariff.ResponseFields{
			Status:     types.TariffChangeStatusEnumTypeAccepted,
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
