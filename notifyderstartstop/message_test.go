//go:build !functional && !integration

package notifyderstartstop_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/notifyderstartstop"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// supersededIDsTooMany is one item more than the maximum of supersededIds
	// (0..24).
	supersededIDsTooMany = 25
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() notifyderstartstop.RequestFields {
	return notifyderstartstop.RequestFields{
		ControlId:     testutil.Identifier36(),
		Started:       true,
		Timestamp:     testutil.DateTime(),
		SupersededIds: []types.IdentifierString36{testutil.Identifier36()},
		CustomData:    new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() notifyderstartstop.RequestFields {
	return notifyderstartstop.RequestFields{
		ControlId:     testutil.Identifier36(),
		Started:       true,
		Timestamp:     testutil.DateTime(),
		SupersededIds: nil,
		CustomData:    nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message notifyderstartstop.Request,
	want notifyderstartstop.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "ControlId", message.ControlId(), want.ControlId)
	testutil.RequireEqual(t, "Started", message.Started(), want.Started)
	testutil.RequireEqual(t, "Timestamp", message.Timestamp(), want.Timestamp)
	testutil.RequireEqual(
		t,
		"SupersededIds",
		message.SupersededIds(),
		want.SupersededIds,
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
	message, err := notifyderstartstop.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := notifyderstartstop.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := notifyderstartstop.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.SupersededIds)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.SupersededIds())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifyderstartstop.RequestFields)
		field string
		want  error
	}{
		{
			name: "supersededIds too many items",
			edit: func(fields *notifyderstartstop.RequestFields) {
				fields.SupersededIds = slices.Repeat(
					fields.SupersededIds,
					supersededIDsTooMany,
				)
			},
			field: "supersededIds",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := notifyderstartstop.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				notifyderstartstop.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() notifyderstartstop.ResponseFields {
	return notifyderstartstop.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() notifyderstartstop.ResponseFields {
	return notifyderstartstop.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message notifyderstartstop.Response,
	want notifyderstartstop.ResponseFields,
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
	message := notifyderstartstop.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := notifyderstartstop.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := notifyderstartstop.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
