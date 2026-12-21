//go:build !functional && !integration

package notifyallowedenergytransfer_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() notifyallowedenergytransfer.RequestFields {
	return notifyallowedenergytransfer.RequestFields{
		TransactionId: testutil.Identifier36(),
		AllowedEnergyTransfer: []types.EnergyTransferModeEnumType{
			types.EnergyTransferModeEnumTypeACsinglephase,
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() notifyallowedenergytransfer.RequestFields {
	return notifyallowedenergytransfer.RequestFields{
		TransactionId: testutil.Identifier36(),
		AllowedEnergyTransfer: []types.EnergyTransferModeEnumType{
			types.EnergyTransferModeEnumTypeACsinglephase,
		},
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message notifyallowedenergytransfer.Request,
	want notifyallowedenergytransfer.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"TransactionId",
		message.TransactionId(),
		want.TransactionId,
	)
	testutil.RequireEqual(
		t,
		"AllowedEnergyTransfer",
		message.AllowedEnergyTransfer(),
		want.AllowedEnergyTransfer,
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
	message, err := notifyallowedenergytransfer.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := notifyallowedenergytransfer.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := notifyallowedenergytransfer.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.AllowedEnergyTransfer)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.AllowedEnergyTransfer())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifyallowedenergytransfer.RequestFields)
		field string
		want  error
	}{
		{
			name: "allowedEnergyTransfer empty",
			edit: func(fields *notifyallowedenergytransfer.RequestFields) {
				fields.AllowedEnergyTransfer = nil
			},
			field: "allowedEnergyTransfer",
			want:  types.ErrEmptyValue,
		},
		{
			name: "allowedEnergyTransfer item empty",
			edit: func(fields *notifyallowedenergytransfer.RequestFields) {
				clear(fields.AllowedEnergyTransfer)
			},
			field: "allowedEnergyTransfer[0]",
			want:  types.ErrEmptyValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := notifyallowedenergytransfer.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				notifyallowedenergytransfer.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() notifyallowedenergytransfer.ResponseFields {
	return notifyallowedenergytransfer.ResponseFields{
		Status:     types.NotifyAllowedEnergyTransferStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() notifyallowedenergytransfer.ResponseFields {
	return notifyallowedenergytransfer.ResponseFields{
		Status:     types.NotifyAllowedEnergyTransferStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message notifyallowedenergytransfer.Response,
	want notifyallowedenergytransfer.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(
		t,
		"StatusInfo",
		message.StatusInfo(),
		want.StatusInfo,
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
	message, err := notifyallowedenergytransfer.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := notifyallowedenergytransfer.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := notifyallowedenergytransfer.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifyallowedenergytransfer.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *notifyallowedenergytransfer.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *notifyallowedenergytransfer.ResponseFields) {
				fields.Status = bogus
			},
			field: "status",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := notifyallowedenergytransfer.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				notifyallowedenergytransfer.Response{},
			)
		})
	}
}
