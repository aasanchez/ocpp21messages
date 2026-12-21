//go:build !functional && !integration

package securityeventnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/securityeventnotification"
	types "github.com/evcorehq/ocpp21types"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() securityeventnotification.RequestFields {
	return securityeventnotification.RequestFields{
		Type:       testutil.String50(),
		Timestamp:  testutil.DateTime(),
		TechInfo:   new(testutil.String255()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() securityeventnotification.RequestFields {
	return securityeventnotification.RequestFields{
		Type:       testutil.String50(),
		Timestamp:  testutil.DateTime(),
		TechInfo:   nil,
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message securityeventnotification.Request,
	want securityeventnotification.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Type", message.Type(), want.Type)
	testutil.RequireEqual(t, "Timestamp", message.Timestamp(), want.Timestamp)
	testutil.RequireEqual(t, "TechInfo", message.TechInfo(), want.TechInfo)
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
	message := securityeventnotification.NewRequest(fields)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message := securityeventnotification.NewRequest(fields)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message := securityeventnotification.NewRequest(fields)

	// Change the fields after the build.
	*fields.TechInfo = types.String255{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.TechInfo() = types.String255{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() securityeventnotification.ResponseFields {
	return securityeventnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() securityeventnotification.ResponseFields {
	return securityeventnotification.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message securityeventnotification.Response,
	want securityeventnotification.ResponseFields,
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
	message := securityeventnotification.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := securityeventnotification.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := securityeventnotification.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
