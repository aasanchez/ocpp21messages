//go:build !functional && !integration

package gettransactionstatus_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/gettransactionstatus"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() gettransactionstatus.RequestFields {
	return gettransactionstatus.RequestFields{
		TransactionId: new(testutil.Identifier36()),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() gettransactionstatus.RequestFields {
	return gettransactionstatus.RequestFields{
		TransactionId: nil,
		CustomData:    nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message gettransactionstatus.Request,
	want gettransactionstatus.RequestFields,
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
		"CustomData",
		message.CustomData(),
		want.CustomData,
	)
}

func TestNewRequest_AllFields(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message := gettransactionstatus.NewRequest(fields)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message := gettransactionstatus.NewRequest(fields)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message := gettransactionstatus.NewRequest(fields)

	// Change the fields after the build.
	*fields.TransactionId = types.IdentifierString36{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.TransactionId() = types.IdentifierString36{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() gettransactionstatus.ResponseFields {
	return gettransactionstatus.ResponseFields{
		OngoingIndicator: new(true),
		MessagesInQueue:  true,
		CustomData:       new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() gettransactionstatus.ResponseFields {
	return gettransactionstatus.ResponseFields{
		OngoingIndicator: nil,
		MessagesInQueue:  true,
		CustomData:       nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message gettransactionstatus.Response,
	want gettransactionstatus.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"OngoingIndicator",
		message.OngoingIndicator(),
		want.OngoingIndicator,
	)
	testutil.RequireEqual(
		t,
		"MessagesInQueue",
		message.MessagesInQueue(),
		want.MessagesInQueue,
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
	message := gettransactionstatus.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := gettransactionstatus.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := gettransactionstatus.NewResponse(fields)

	// Change the fields after the build.
	*fields.OngoingIndicator = false
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.OngoingIndicator() = false
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
