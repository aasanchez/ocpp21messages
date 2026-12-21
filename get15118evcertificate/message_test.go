//go:build !functional && !integration

package get15118evcertificate_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21messages/get15118evcertificate"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// action is a value of action in the tests.
	action = types.CertificateActionEnumTypeInstall
	// maximumContractCertificateChainsBelowRange is a value of
	// maximumContractCertificateChains below range (integer, 0 <= val).
	maximumContractCertificateChainsBelowRange = -1
	// prioritizedEMAIDsTooMany is one item more than the maximum of
	// prioritizedEMAIDs (0..8).
	prioritizedEMAIDsTooMany = 9
	// remainingContractsBelowRange is a value of remainingContracts below range
	// (integer, 0 <= val).
	remainingContractsBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() get15118evcertificate.RequestFields {
	return get15118evcertificate.RequestFields{
		Iso15118SchemaVersion:            testutil.String50(),
		Action:                           action,
		ExiRequest:                       testutil.String11000(),
		MaximumContractCertificateChains: new(testutil.Integer(validInteger)),
		PrioritizedEMAIDs: []types.IdentifierString255{
			testutil.Identifier255(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() get15118evcertificate.RequestFields {
	return get15118evcertificate.RequestFields{
		Iso15118SchemaVersion:            testutil.String50(),
		Action:                           action,
		ExiRequest:                       testutil.String11000(),
		MaximumContractCertificateChains: nil,
		PrioritizedEMAIDs:                nil,
		CustomData:                       nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message get15118evcertificate.Request,
	want get15118evcertificate.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"Iso15118SchemaVersion",
		message.Iso15118SchemaVersion(),
		want.Iso15118SchemaVersion,
	)
	testutil.RequireEqual(t, "Action", message.Action(), want.Action)
	testutil.RequireEqual(
		t,
		"ExiRequest",
		message.ExiRequest(),
		want.ExiRequest,
	)
	testutil.RequireEqual(
		t,
		"MaximumContractCertificateChains",
		message.MaximumContractCertificateChains(),
		want.MaximumContractCertificateChains,
	)
	testutil.RequireEqual(
		t,
		"PrioritizedEMAIDs",
		message.PrioritizedEMAIDs(),
		want.PrioritizedEMAIDs,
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
	message, err := get15118evcertificate.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := get15118evcertificate.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := get15118evcertificate.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.MaximumContractCertificateChains = types.Integer{}
	clear(fields.PrioritizedEMAIDs)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.MaximumContractCertificateChains() = types.Integer{}
	clear(message.PrioritizedEMAIDs())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

//nolint:funlen // A table of test cases.
func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*get15118evcertificate.RequestFields)
		field string
		want  error
	}{
		{
			name: "action empty",
			edit: func(fields *get15118evcertificate.RequestFields) {
				fields.Action = ""
			},
			field: "action",
			want:  types.ErrEmptyValue,
		},
		{
			name: "action not a value",
			edit: func(fields *get15118evcertificate.RequestFields) {
				fields.Action = bogus
			},
			field: "action",
			want:  types.ErrInvalidValue,
		},
		{
			name: "maximumContractCertificateChains below range",
			edit: func(fields *get15118evcertificate.RequestFields) {
				fields.MaximumContractCertificateChains = new(
					testutil.Integer(
						maximumContractCertificateChainsBelowRange,
					),
				)
			},
			field: "maximumContractCertificateChains",
			want:  types.ErrInvalidValue,
		},
		{
			name: "prioritizedEMAIDs too many items",
			edit: func(fields *get15118evcertificate.RequestFields) {
				fields.PrioritizedEMAIDs = slices.Repeat(
					fields.PrioritizedEMAIDs,
					prioritizedEMAIDsTooMany,
				)
			},
			field: "prioritizedEMAIDs",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := get15118evcertificate.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				get15118evcertificate.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() get15118evcertificate.ResponseFields {
	return get15118evcertificate.ResponseFields{
		Status:             types.Iso15118EVCertificateStatusEnumTypeAccepted,
		ExiResponse:        testutil.String17000(),
		RemainingContracts: new(testutil.Integer(validInteger)),
		StatusInfo:         new(testutil.StatusInfoType()),
		CustomData:         new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() get15118evcertificate.ResponseFields {
	return get15118evcertificate.ResponseFields{
		Status:             types.Iso15118EVCertificateStatusEnumTypeAccepted,
		ExiResponse:        testutil.String17000(),
		RemainingContracts: nil,
		StatusInfo:         nil,
		CustomData:         nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message get15118evcertificate.Response,
	want get15118evcertificate.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(
		t,
		"ExiResponse",
		message.ExiResponse(),
		want.ExiResponse,
	)
	testutil.RequireEqual(
		t,
		"RemainingContracts",
		message.RemainingContracts(),
		want.RemainingContracts,
	)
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
	message, err := get15118evcertificate.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := get15118evcertificate.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := get15118evcertificate.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.RemainingContracts = types.Integer{}
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.RemainingContracts() = types.Integer{}
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*get15118evcertificate.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *get15118evcertificate.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *get15118evcertificate.ResponseFields) {
				fields.Status = bogus
			},
			field: "status",
			want:  types.ErrInvalidValue,
		},
		{
			name: "remainingContracts below range",
			edit: func(fields *get15118evcertificate.ResponseFields) {
				fields.RemainingContracts = new(
					testutil.Integer(remainingContractsBelowRange),
				)
			},
			field: "remainingContracts",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := get15118evcertificate.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				get15118evcertificate.Response{},
			)
		})
	}
}
