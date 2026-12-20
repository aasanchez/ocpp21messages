//go:build !functional && !integration

package batteryswap_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/batteryswap"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() batteryswap.RequestFields {
	return batteryswap.RequestFields{
		EventType:   types.BatterySwapEventEnumTypeBatteryIn,
		RequestId:   testutil.Integer(validInteger),
		IdToken:     testutil.IdTokenType(),
		BatteryData: []types.BatteryDataType{testutil.BatteryDataType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() batteryswap.RequestFields {
	return batteryswap.RequestFields{
		EventType:   types.BatterySwapEventEnumTypeBatteryIn,
		RequestId:   testutil.Integer(validInteger),
		IdToken:     testutil.IdTokenType(),
		BatteryData: []types.BatteryDataType{testutil.BatteryDataType()},
		CustomData:  nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message batteryswap.Request,
	want batteryswap.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "EventType", message.EventType(), want.EventType)
	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
	testutil.RequireEqual(t, "IdToken", message.IdToken(), want.IdToken)
	testutil.RequireEqual(
		t,
		"BatteryData",
		message.BatteryData(),
		want.BatteryData,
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
	message, err := batteryswap.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := batteryswap.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := batteryswap.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.BatteryData)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.BatteryData())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*batteryswap.RequestFields)
		field string
		want  error
	}{
		{
			name: "eventType empty",
			edit: func(fields *batteryswap.RequestFields) {
				fields.EventType = ""
			},
			field: "eventType",
			want:  types.ErrEmptyValue,
		},
		{
			name: "eventType not a value",
			edit: func(fields *batteryswap.RequestFields) {
				fields.EventType = bogus
			},
			field: "eventType",
			want:  types.ErrInvalidValue,
		},
		{
			name: "batteryData empty",
			edit: func(fields *batteryswap.RequestFields) {
				fields.BatteryData = nil
			},
			field: "batteryData",
			want:  types.ErrEmptyValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := batteryswap.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				batteryswap.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() batteryswap.ResponseFields {
	return batteryswap.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() batteryswap.ResponseFields {
	return batteryswap.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message batteryswap.Response,
	want batteryswap.ResponseFields,
) {
	t.Helper()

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
	message := batteryswap.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := batteryswap.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := batteryswap.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
