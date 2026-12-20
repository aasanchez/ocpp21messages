//go:build !functional && !integration

package notifyevent_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifyevent"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		seqNoNumber   = 1
		eventIdNumber = 1
	)

	generatedAt, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	seqNo, err := types.NewInteger(seqNoNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	eventId, err := types.NewInteger(eventIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	actualValue, err := types.NewString2500("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	notificationType := types.EventNotificationEnumTypeHardWiredNotification

	name, err := types.NewIdentifierString50("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	component, err := types.NewComponentType(types.ComponentTypeFields{
		Name:       name,
		Instance:   nil,
		Evse:       nil,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	name2, err := types.NewIdentifierString50("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	variable := types.NewVariableType(types.VariableTypeFields{
		Name:       name2,
		Instance:   nil,
		CustomData: nil,
	})

	eventData, err := types.NewEventDataType(types.EventDataTypeFields{
		EventId:               eventId,
		Timestamp:             timestamp,
		Trigger:               types.EventTriggerEnumTypeAlerting,
		Cause:                 nil,
		ActualValue:           actualValue,
		TechCode:              nil,
		TechInfo:              nil,
		Cleared:               nil,
		TransactionId:         nil,
		VariableMonitoringId:  nil,
		EventNotificationType: notificationType,
		Severity:              nil,
		Component:             component,
		Variable:              variable,
		CustomData:            nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := notifyevent.NewRequest(notifyevent.RequestFields{
		GeneratedAt: generatedAt,
		Tbc:         nil,
		SeqNo:       seqNo,
		EventData:   []types.EventDataType{eventData},
		CustomData:  nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("generatedAt:", request.GeneratedAt())
	fmt.Println("seqNo:", request.SeqNo())
	// Output:
	// generatedAt: 2026-01-02T03:04:05Z
	// seqNo: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := notifyevent.NewResponse(notifyevent.ResponseFields{
		CustomData: nil,
	})

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
