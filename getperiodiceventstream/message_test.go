//go:build !functional && !integration

package getperiodiceventstream_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() getperiodiceventstream.RequestFields {
	return getperiodiceventstream.RequestFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() getperiodiceventstream.RequestFields {
	return getperiodiceventstream.RequestFields{
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message getperiodiceventstream.Request,
	want getperiodiceventstream.RequestFields,
) {
	t.Helper()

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
	message := getperiodiceventstream.NewRequest(fields)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message := getperiodiceventstream.NewRequest(fields)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message := getperiodiceventstream.NewRequest(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() getperiodiceventstream.ResponseFields {
	return getperiodiceventstream.ResponseFields{
		ConstantStreamData: []types.ConstantStreamDataType{
			testutil.ConstantStreamDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() getperiodiceventstream.ResponseFields {
	return getperiodiceventstream.ResponseFields{
		ConstantStreamData: nil,
		CustomData:         nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message getperiodiceventstream.Response,
	want getperiodiceventstream.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"ConstantStreamData",
		message.ConstantStreamData(),
		want.ConstantStreamData,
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
	message := getperiodiceventstream.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := getperiodiceventstream.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := getperiodiceventstream.NewResponse(fields)

	// Change the fields after the build.
	clear(fields.ConstantStreamData)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.ConstantStreamData())
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
