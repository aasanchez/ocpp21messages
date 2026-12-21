//go:build !functional && !integration

package notifysettlement_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifysettlement"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	pspRef, err := types.NewIdentifierString255("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	settlementAmount, err := types.NewDecimal("1")
	if err != nil {
		fmt.Println(err)

		return
	}

	settlementTime, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := notifysettlement.NewRequest(notifysettlement.RequestFields{
		TransactionId:    nil,
		PspRef:           pspRef,
		Status:           types.PaymentStatusEnumTypeSettled,
		StatusInfo:       nil,
		SettlementAmount: settlementAmount,
		SettlementTime:   settlementTime,
		ReceiptId:        nil,
		ReceiptUrl:       nil,
		VatNumber:        nil,
		VatCompany:       nil,
		CustomData:       nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("pspRef:", request.PspRef())
	fmt.Println("status:", request.Status())
	fmt.Println("settlementAmount:", request.SettlementAmount())
	fmt.Println("settlementTime:", request.SettlementTime())
	// Output:
	// pspRef: example
	// status: Settled
	// settlementAmount: 1
	// settlementTime: 2026-01-02T03:04:05Z
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := notifysettlement.NewResponse(notifysettlement.ResponseFields{
		ReceiptUrl: nil,
		ReceiptId:  nil,
		CustomData: nil,
	})

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
