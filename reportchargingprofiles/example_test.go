//go:build !functional && !integration

package reportchargingprofiles_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/reportchargingprofiles"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		requestIdNumber   = 1
		evseIdNumber      = 1
		idNumber          = 1
		stackLevelNumber  = 1
		idNumber2         = 1
		startPeriodNumber = 1
	)

	requestId, err := types.NewInteger(requestIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	chargingLimitSource, err := types.NewString20("example")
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

	stackLevel, err := types.NewInteger(stackLevelNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	profilePurpose := types.ChargingProfilePurposeEnumTypeTxDefaultProfile

	chargingProfileKind := types.ChargingProfileKindEnumTypeAbsolute

	idValue2, err := types.NewInteger(idNumber2)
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
			Id:               idValue2,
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

	chargingProfile, err := types.NewChargingProfileType(
		types.ChargingProfileTypeFields{
			Id:                          idValue,
			StackLevel:                  stackLevel,
			ChargingProfilePurpose:      profilePurpose,
			ChargingProfileKind:         chargingProfileKind,
			RecurrencyKind:              nil,
			ValidFrom:                   nil,
			ValidTo:                     nil,
			TransactionId:               nil,
			MaxOfflineDuration:          nil,
			InvalidAfterOfflineDuration: nil,
			DynUpdateInterval:           nil,
			DynUpdateTime:               nil,
			PriceScheduleSignature:      nil,
			ChargingSchedule: []types.ChargingScheduleType{
				chargingSchedule,
			},
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := reportchargingprofiles.NewRequest(
		reportchargingprofiles.RequestFields{
			RequestId:           requestId,
			ChargingLimitSource: chargingLimitSource,
			Tbc:                 nil,
			EvseId:              evseId,
			ChargingProfile:     []types.ChargingProfileType{chargingProfile},
			CustomData:          nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("requestId:", request.RequestId())
	fmt.Println("chargingLimitSource:", request.ChargingLimitSource())
	fmt.Println("evseId:", request.EvseId())
	// Output:
	// requestId: 1
	// chargingLimitSource: example
	// evseId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := reportchargingprofiles.NewResponse(
		reportchargingprofiles.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
