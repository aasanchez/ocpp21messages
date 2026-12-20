//go:build !functional && !integration

package getmonitoringreport_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21messages/getmonitoringreport"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// monitoringCriteriaTooMany is one item more than the maximum of
	// monitoringCriteria (0..3).
	monitoringCriteriaTooMany = 4
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() getmonitoringreport.RequestFields {
	return getmonitoringreport.RequestFields{
		RequestId: testutil.Integer(validInteger),
		MonitoringCriteria: []types.MonitoringCriterionEnumType{
			types.MonitoringCriterionEnumTypeThresholdMonitoring,
		},
		ComponentVariable: []types.ComponentVariableType{
			testutil.ComponentVariableType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() getmonitoringreport.RequestFields {
	return getmonitoringreport.RequestFields{
		RequestId:          testutil.Integer(validInteger),
		MonitoringCriteria: nil,
		ComponentVariable:  nil,
		CustomData:         nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message getmonitoringreport.Request,
	want getmonitoringreport.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
	testutil.RequireEqual(
		t,
		"MonitoringCriteria",
		message.MonitoringCriteria(),
		want.MonitoringCriteria,
	)
	testutil.RequireEqual(
		t,
		"ComponentVariable",
		message.ComponentVariable(),
		want.ComponentVariable,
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
	message, err := getmonitoringreport.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := getmonitoringreport.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := getmonitoringreport.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.MonitoringCriteria)
	clear(fields.ComponentVariable)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.MonitoringCriteria())
	clear(message.ComponentVariable())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getmonitoringreport.RequestFields)
		field string
		want  error
	}{
		{
			name: "monitoringCriteria too many items",
			edit: func(fields *getmonitoringreport.RequestFields) {
				fields.MonitoringCriteria = slices.Repeat(
					fields.MonitoringCriteria,
					monitoringCriteriaTooMany,
				)
			},
			field: "monitoringCriteria",
			want:  types.ErrInvalidValue,
		},
		{
			name: "monitoringCriteria item empty",
			edit: func(fields *getmonitoringreport.RequestFields) {
				clear(fields.MonitoringCriteria)
			},
			field: "monitoringCriteria[0]",
			want:  types.ErrEmptyValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := getmonitoringreport.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				getmonitoringreport.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() getmonitoringreport.ResponseFields {
	return getmonitoringreport.ResponseFields{
		Status:     types.GenericDeviceModelStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() getmonitoringreport.ResponseFields {
	return getmonitoringreport.ResponseFields{
		Status:     types.GenericDeviceModelStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message getmonitoringreport.Response,
	want getmonitoringreport.ResponseFields,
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
	message, err := getmonitoringreport.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := getmonitoringreport.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := getmonitoringreport.NewResponse(fields)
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
		edit  func(*getmonitoringreport.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *getmonitoringreport.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *getmonitoringreport.ResponseFields) {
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

			message, err := getmonitoringreport.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				getmonitoringreport.Response{},
			)
		})
	}
}
