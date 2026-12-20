//go:build !functional && !integration

package transactionevent_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/transactionevent"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// seqNoBelowRange is a value of seqNo below range (integer, 0 <= val).
	seqNoBelowRange = -1
	// numberOfPhasesUsedBelowRange is a value of numberOfPhasesUsed below range
	// (integer, 0 <= val <= 3).
	numberOfPhasesUsedBelowRange = -1
	// numberOfPhasesUsedAboveRange is a value of numberOfPhasesUsed above range
	// (integer, 0 <= val <= 3).
	numberOfPhasesUsedAboveRange = 4
	// reservationIdBelowRange is a value of reservationId below range (integer,
	// 0 <= val).
	reservationIdBelowRange = -1
	// updatedPersonalMessageExtraTooMany is one item more than the maximum of
	// updatedPersonalMessageExtra (0..4).
	updatedPersonalMessageExtraTooMany = 5
	// chargingPriorityBelowRange is a value of chargingPriority below the
	// range -9 to 9.
	chargingPriorityBelowRange = -10
	// chargingPriorityAboveRange is a value of chargingPriority above the
	// range -9 to 9.
	chargingPriorityAboveRange = 10
	// chargingPriorityLowest is the lowest chargingPriority.
	chargingPriorityLowest = -9
	// chargingPriorityHighest is the highest chargingPriority.
	chargingPriorityHighest = 9
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() transactionevent.RequestFields {
	return transactionevent.RequestFields{
		EventType:             types.TransactionEventEnumTypeEnded,
		Timestamp:             testutil.DateTime(),
		TriggerReason:         types.TriggerReasonEnumTypeAbnormalCondition,
		SeqNo:                 testutil.Integer(validInteger),
		Offline:               new(true),
		NumberOfPhasesUsed:    new(testutil.Integer(validInteger)),
		CableMaxCurrent:       new(testutil.Integer(validInteger)),
		ReservationId:         new(testutil.Integer(validInteger)),
		PreconditioningStatus: new(types.PreconditioningStatusEnumTypeUnknown),
		EvseSleep:             new(true),
		MeterValue: []types.MeterValueType{
			testutil.MeterValueType(),
		},
		IdToken:         new(testutil.IdTokenType()),
		Evse:            new(testutil.EVSEType()),
		TransactionInfo: testutil.TransactionType(),
		CostDetails:     new(testutil.CostDetailsType()),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() transactionevent.RequestFields {
	return transactionevent.RequestFields{
		EventType:             types.TransactionEventEnumTypeEnded,
		Timestamp:             testutil.DateTime(),
		TriggerReason:         types.TriggerReasonEnumTypeAbnormalCondition,
		SeqNo:                 testutil.Integer(validInteger),
		Offline:               nil,
		NumberOfPhasesUsed:    nil,
		CableMaxCurrent:       nil,
		ReservationId:         nil,
		PreconditioningStatus: nil,
		EvseSleep:             nil,
		MeterValue:            nil,
		IdToken:               nil,
		Evse:                  nil,
		TransactionInfo:       testutil.TransactionType(),
		CostDetails:           nil,
		CustomData:            nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
//
//nolint:funlen // A table of test cases.
func requireRequest(
	t *testing.T,
	message transactionevent.Request,
	want transactionevent.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "EventType", message.EventType(), want.EventType)
	testutil.RequireEqual(t, "Timestamp", message.Timestamp(), want.Timestamp)
	testutil.RequireEqual(
		t,
		"TriggerReason",
		message.TriggerReason(),
		want.TriggerReason,
	)
	testutil.RequireEqual(t, "SeqNo", message.SeqNo(), want.SeqNo)
	testutil.RequireEqual(t, "Offline", message.Offline(), want.Offline)
	testutil.RequireEqual(
		t,
		"NumberOfPhasesUsed",
		message.NumberOfPhasesUsed(),
		want.NumberOfPhasesUsed,
	)
	testutil.RequireEqual(
		t,
		"CableMaxCurrent",
		message.CableMaxCurrent(),
		want.CableMaxCurrent,
	)
	testutil.RequireEqual(
		t,
		"ReservationId",
		message.ReservationId(),
		want.ReservationId,
	)
	testutil.RequireEqual(
		t,
		"PreconditioningStatus",
		message.PreconditioningStatus(),
		want.PreconditioningStatus,
	)
	testutil.RequireEqual(t, "EvseSleep", message.EvseSleep(), want.EvseSleep)
	testutil.RequireEqual(
		t,
		"MeterValue",
		message.MeterValue(),
		want.MeterValue,
	)
	testutil.RequireEqual(t, "IdToken", message.IdToken(), want.IdToken)
	testutil.RequireEqual(t, "Evse", message.Evse(), want.Evse)
	testutil.RequireEqual(
		t,
		"TransactionInfo",
		message.TransactionInfo(),
		want.TransactionInfo,
	)
	testutil.RequireEqual(
		t,
		"CostDetails",
		message.CostDetails(),
		want.CostDetails,
	)
	testutil.RequireEqual(
		t,
		"CustomData",
		message.CustomData(),
		want.CustomData,
	)
}

func TestNewRequest_AllFields(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := transactionevent.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := transactionevent.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := transactionevent.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Offline = false
	*fields.NumberOfPhasesUsed = types.Integer{}
	*fields.CableMaxCurrent = types.Integer{}
	*fields.ReservationId = types.Integer{}
	*fields.PreconditioningStatus = types.PreconditioningStatusEnumType("")
	*fields.EvseSleep = false
	clear(fields.MeterValue)
	*fields.IdToken = types.IdTokenType{}
	*fields.Evse = types.EVSEType{}
	*fields.CostDetails = types.CostDetailsType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Offline() = false
	*message.NumberOfPhasesUsed() = types.Integer{}
	*message.CableMaxCurrent() = types.Integer{}
	*message.ReservationId() = types.Integer{}
	*message.PreconditioningStatus() = types.PreconditioningStatusEnumType("")
	*message.EvseSleep() = false
	clear(message.MeterValue())
	*message.IdToken() = types.IdTokenType{}
	*message.Evse() = types.EVSEType{}
	*message.CostDetails() = types.CostDetailsType{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

//nolint:funlen,revive // A table of test cases.
func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*transactionevent.RequestFields)
		field string
		want  error
	}{
		{
			name: "eventType empty",
			edit: func(fields *transactionevent.RequestFields) {
				fields.EventType = ""
			},
			field: "eventType",
			want:  types.ErrEmptyValue,
		},
		{
			name: "eventType not a value",
			edit: func(fields *transactionevent.RequestFields) {
				fields.EventType = bogus
			},
			field: "eventType",
			want:  types.ErrInvalidValue,
		},
		{
			name: "triggerReason empty",
			edit: func(fields *transactionevent.RequestFields) {
				fields.TriggerReason = ""
			},
			field: "triggerReason",
			want:  types.ErrEmptyValue,
		},
		{
			name: "triggerReason not a value",
			edit: func(fields *transactionevent.RequestFields) {
				fields.TriggerReason = bogus
			},
			field: "triggerReason",
			want:  types.ErrInvalidValue,
		},
		{
			name: "seqNo below range",
			edit: func(fields *transactionevent.RequestFields) {
				fields.SeqNo = testutil.Integer(seqNoBelowRange)
			},
			field: "seqNo",
			want:  types.ErrInvalidValue,
		},
		{
			name: "numberOfPhasesUsed below range",
			edit: func(fields *transactionevent.RequestFields) {
				fields.NumberOfPhasesUsed = new(
					testutil.Integer(numberOfPhasesUsedBelowRange),
				)
			},
			field: "numberOfPhasesUsed",
			want:  types.ErrInvalidValue,
		},
		{
			name: "numberOfPhasesUsed above range",
			edit: func(fields *transactionevent.RequestFields) {
				fields.NumberOfPhasesUsed = new(
					testutil.Integer(numberOfPhasesUsedAboveRange),
				)
			},
			field: "numberOfPhasesUsed",
			want:  types.ErrInvalidValue,
		},
		{
			name: "reservationId below range",
			edit: func(fields *transactionevent.RequestFields) {
				fields.ReservationId = new(
					testutil.Integer(reservationIdBelowRange),
				)
			},
			field: "reservationId",
			want:  types.ErrInvalidValue,
		},
		{
			name: "preconditioningStatus empty",
			edit: func(fields *transactionevent.RequestFields) {
				fields.PreconditioningStatus = new(
					types.PreconditioningStatusEnumType(""),
				)
			},
			field: "preconditioningStatus",
			want:  types.ErrEmptyValue,
		},
		{
			name: "preconditioningStatus not a value",
			edit: func(fields *transactionevent.RequestFields) {
				fields.PreconditioningStatus = new(
					types.PreconditioningStatusEnumType(bogus),
				)
			},
			field: "preconditioningStatus",
			want:  types.ErrInvalidValue,
		},
		{
			name: "meterValue zero value",
			edit: func(fields *transactionevent.RequestFields) {
				clear(fields.MeterValue)
			},
			field: "meterValue[0]",
			want:  nil,
		},
		{
			name: "evse zero value",
			edit: func(fields *transactionevent.RequestFields) {
				fields.Evse = new(types.EVSEType{})
			},
			field: "evse",
			want:  nil,
		},
		{
			name: "costDetails zero value",
			edit: func(fields *transactionevent.RequestFields) {
				fields.CostDetails = new(types.CostDetailsType{})
			},
			field: "costDetails",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := transactionevent.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				transactionevent.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() transactionevent.ResponseFields {
	return transactionevent.ResponseFields{
		TotalCost:              new(testutil.Decimal()),
		ChargingPriority:       new(testutil.Integer(validInteger)),
		IdTokenInfo:            new(testutil.IdTokenInfoType()),
		UpdatedPersonalMessage: new(testutil.MessageContentType()),
		UpdatedPersonalMessageExtra: []types.MessageContentType{
			testutil.MessageContentType(),
		},
		TransactionLimit: new(testutil.TransactionLimitType()),
		CustomData:       new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() transactionevent.ResponseFields {
	return transactionevent.ResponseFields{
		TotalCost:                   nil,
		ChargingPriority:            nil,
		IdTokenInfo:                 nil,
		UpdatedPersonalMessage:      nil,
		UpdatedPersonalMessageExtra: nil,
		TransactionLimit:            nil,
		CustomData:                  nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message transactionevent.Response,
	want transactionevent.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "TotalCost", message.TotalCost(), want.TotalCost)
	testutil.RequireEqual(
		t,
		"ChargingPriority",
		message.ChargingPriority(),
		want.ChargingPriority,
	)
	testutil.RequireEqual(
		t,
		"IdTokenInfo",
		message.IdTokenInfo(),
		want.IdTokenInfo,
	)
	testutil.RequireEqual(
		t,
		"UpdatedPersonalMessage",
		message.UpdatedPersonalMessage(),
		want.UpdatedPersonalMessage,
	)
	testutil.RequireEqual(
		t,
		"UpdatedPersonalMessageExtra",
		message.UpdatedPersonalMessageExtra(),
		want.UpdatedPersonalMessageExtra,
	)
	testutil.RequireEqual(
		t,
		"TransactionLimit",
		message.TransactionLimit(),
		want.TransactionLimit,
	)
	testutil.RequireEqual(
		t,
		"CustomData",
		message.CustomData(),
		want.CustomData,
	)
}

func TestNewResponse_AllFields(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := transactionevent.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := transactionevent.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := transactionevent.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.TotalCost = types.Decimal{}
	*fields.ChargingPriority = types.Integer{}
	*fields.IdTokenInfo = types.IdTokenInfoType{}
	*fields.UpdatedPersonalMessage = types.MessageContentType{}
	clear(fields.UpdatedPersonalMessageExtra)
	*fields.TransactionLimit = types.TransactionLimitType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.TotalCost() = types.Decimal{}
	*message.ChargingPriority() = types.Integer{}
	*message.IdTokenInfo() = types.IdTokenInfoType{}
	*message.UpdatedPersonalMessage() = types.MessageContentType{}
	clear(message.UpdatedPersonalMessageExtra())
	*message.TransactionLimit() = types.TransactionLimitType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

//nolint:funlen,revive // A table of test cases.
func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*transactionevent.ResponseFields)
		field string
		want  error
	}{
		{
			name: "chargingPriority below range",
			edit: func(fields *transactionevent.ResponseFields) {
				fields.ChargingPriority = new(
					testutil.Integer(chargingPriorityBelowRange),
				)
			},
			field: "chargingPriority",
			want:  types.ErrInvalidValue,
		},
		{
			name: "chargingPriority above range",
			edit: func(fields *transactionevent.ResponseFields) {
				fields.ChargingPriority = new(
					testutil.Integer(chargingPriorityAboveRange),
				)
			},
			field: "chargingPriority",
			want:  types.ErrInvalidValue,
		},
		{
			name: "idTokenInfo zero value",
			edit: func(fields *transactionevent.ResponseFields) {
				fields.IdTokenInfo = new(types.IdTokenInfoType{})
			},
			field: "idTokenInfo",
			want:  nil,
		},
		{
			name: "updatedPersonalMessage zero value",
			edit: func(fields *transactionevent.ResponseFields) {
				fields.UpdatedPersonalMessage = new(types.MessageContentType{})
			},
			field: "updatedPersonalMessage",
			want:  nil,
		},
		{
			name: "updatedPersonalMessageExtra too many items",
			edit: func(fields *transactionevent.ResponseFields) {
				fields.UpdatedPersonalMessageExtra = slices.Repeat(
					fields.UpdatedPersonalMessageExtra,
					updatedPersonalMessageExtraTooMany,
				)
			},
			field: "updatedPersonalMessageExtra",
			want:  types.ErrInvalidValue,
		},
		{
			name: "updatedPersonalMessageExtra zero value",
			edit: func(fields *transactionevent.ResponseFields) {
				clear(fields.UpdatedPersonalMessageExtra)
			},
			field: "updatedPersonalMessageExtra[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := transactionevent.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				transactionevent.Response{},
			)
		})
	}
}

func TestNewResponse_ChargingPriorityRange(t *testing.T) {
	t.Parallel()

	priorities := []int{chargingPriorityLowest, chargingPriorityHighest}
	for _, priority := range priorities {
		fields := responseAllFields()
		fields.ChargingPriority = new(testutil.Integer(priority))

		_, err := transactionevent.NewResponse(fields)
		testutil.RequireNoError(t, err)
	}
}
