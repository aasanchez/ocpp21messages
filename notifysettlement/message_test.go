//go:build !functional && !integration

package notifysettlement_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/notifysettlement"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() notifysettlement.RequestFields {
	return notifysettlement.RequestFields{
		TransactionId:    new(testutil.Identifier36()),
		PspRef:           testutil.Identifier255(),
		Status:           types.PaymentStatusEnumTypeSettled,
		StatusInfo:       new(testutil.String500()),
		SettlementAmount: testutil.Decimal(),
		SettlementTime:   testutil.DateTime(),
		ReceiptId:        new(testutil.String50()),
		ReceiptUrl:       new(testutil.String2000()),
		VatNumber:        new(testutil.String20()),
		VatCompany:       new(testutil.AddressType()),
		CustomData:       new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() notifysettlement.RequestFields {
	return notifysettlement.RequestFields{
		TransactionId:    nil,
		PspRef:           testutil.Identifier255(),
		Status:           types.PaymentStatusEnumTypeSettled,
		StatusInfo:       nil,
		SettlementAmount: testutil.Decimal(),
		SettlementTime:   testutil.DateTime(),
		ReceiptId:        nil,
		ReceiptUrl:       nil,
		VatNumber:        nil,
		VatCompany:       nil,
		CustomData:       nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message notifysettlement.Request,
	want notifysettlement.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"TransactionId",
		message.TransactionId(),
		want.TransactionId,
	)
	testutil.RequireEqual(t, "PspRef", message.PspRef(), want.PspRef)
	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(
		t,
		"StatusInfo",
		message.StatusInfo(),
		want.StatusInfo,
	)
	testutil.RequireEqual(
		t,
		"SettlementAmount",
		message.SettlementAmount(),
		want.SettlementAmount,
	)
	testutil.RequireEqual(
		t,
		"SettlementTime",
		message.SettlementTime(),
		want.SettlementTime,
	)
	testutil.RequireEqual(t, "ReceiptId", message.ReceiptId(), want.ReceiptId)
	testutil.RequireEqual(
		t,
		"ReceiptUrl",
		message.ReceiptUrl(),
		want.ReceiptUrl,
	)
	testutil.RequireEqual(t, "VatNumber", message.VatNumber(), want.VatNumber)
	testutil.RequireEqual(
		t,
		"VatCompany",
		message.VatCompany(),
		want.VatCompany,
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
	message, err := notifysettlement.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := notifysettlement.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := notifysettlement.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.TransactionId = types.IdentifierString36{}
	*fields.StatusInfo = types.String500{}
	*fields.ReceiptId = types.String50{}
	*fields.ReceiptUrl = types.String2000{}
	*fields.VatNumber = types.String20{}
	*fields.VatCompany = types.AddressType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.TransactionId() = types.IdentifierString36{}
	*message.StatusInfo() = types.String500{}
	*message.ReceiptId() = types.String50{}
	*message.ReceiptUrl() = types.String2000{}
	*message.VatNumber() = types.String20{}
	*message.VatCompany() = types.AddressType{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifysettlement.RequestFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *notifysettlement.RequestFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *notifysettlement.RequestFields) {
				fields.Status = bogus
			},
			field: "status",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := notifysettlement.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				notifysettlement.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() notifysettlement.ResponseFields {
	return notifysettlement.ResponseFields{
		ReceiptUrl: new(testutil.String2000()),
		ReceiptId:  new(testutil.String50()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() notifysettlement.ResponseFields {
	return notifysettlement.ResponseFields{
		ReceiptUrl: nil,
		ReceiptId:  nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message notifysettlement.Response,
	want notifysettlement.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"ReceiptUrl",
		message.ReceiptUrl(),
		want.ReceiptUrl,
	)
	testutil.RequireEqual(t, "ReceiptId", message.ReceiptId(), want.ReceiptId)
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
	message := notifysettlement.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := notifysettlement.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := notifysettlement.NewResponse(fields)

	// Change the fields after the build.
	*fields.ReceiptUrl = types.String2000{}
	*fields.ReceiptId = types.String50{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.ReceiptUrl() = types.String2000{}
	*message.ReceiptId() = types.String50{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
