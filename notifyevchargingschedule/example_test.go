//go:build !functional && !integration

package notifyevchargingschedule_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifyevchargingschedule"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		evseIdNumber      = 1
		idNumber          = 1
		startPeriodNumber = 1
	)

	timeBase, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	evseId, err := types.NewInteger(evseIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	idValue, err := types.NewInteger(idNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	startPeriod, err := types.NewInteger(startPeriodNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	chargingSchedulePeriod, err := types.NewChargingSchedulePeriodType(
		types.ChargingSchedulePeriodTypeFields{
			StartPeriod:            startPeriod,
			Limit:                  nil,
			LimitL2:                nil,
			LimitL3:                nil,
			NumberPhases:           nil,
			PhaseToUse:             nil,
			DischargeLimit:         nil,
			DischargeLimitL2:       nil,
			DischargeLimitL3:       nil,
			Setpoint:               nil,
			SetpointL2:             nil,
			SetpointL3:             nil,
			SetpointReactive:       nil,
			SetpointReactiveL2:     nil,
			SetpointReactiveL3:     nil,
			PreconditioningRequest: nil,
			EvseSleep:              nil,
			V2xBaseline:            nil,
			OperationMode:          nil,
			V2xFreqWattCurve:       nil,
			V2xSignalWattCurve:     nil,
			CustomData:             nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	chargingSchedule, err := types.NewChargingScheduleType(
		types.ChargingScheduleTypeFields{
			Id:               idValue,
			StartSchedule:    nil,
			Duration:         nil,
			ChargingRateUnit: types.ChargingRateUnitEnumTypeW,
			MinChargingRate:  nil,
			PowerTolerance:   nil,
			SignatureId:      nil,
			DigestValue:      nil,
			UseLocalTime:     nil,
			RandomizedDelay:  nil,
			SalesTariff:      nil,
			ChargingSchedulePeriod: []types.ChargingSchedulePeriodType{
				chargingSchedulePeriod,
			},
			AbsolutePriceSchedule: nil,
			PriceLevelSchedule:    nil,
			LimitAtSoC:            nil,
			CustomData:            nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := notifyevchargingschedule.NewRequest(
		notifyevchargingschedule.RequestFields{
			TimeBase:                   timeBase,
			EvseId:                     evseId,
			SelectedChargingScheduleId: nil,
			PowerToleranceAcceptance:   nil,
			ChargingSchedule:           chargingSchedule,
			CustomData:                 nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("timeBase:", request.TimeBase())
	fmt.Println("evseId:", request.EvseId())
	fmt.Println("chargingSchedule:", request.ChargingSchedule())
	// Output:
	// timeBase: 2026-01-02T03:04:05Z
	// evseId: 1
	// chargingSchedule: ChargingScheduleType{id: 1, chargingRateUnit: W, chargingSchedulePeriod: [1 item]}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := notifyevchargingschedule.NewResponse(
		notifyevchargingschedule.ResponseFields{
			Status:     types.GenericStatusEnumTypeAccepted,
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
