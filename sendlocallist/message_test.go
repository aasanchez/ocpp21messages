//go:build !functional && !integration

package sendlocallist_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/sendlocallist"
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
func requestAllFields() sendlocallist.RequestFields {
	return sendlocallist.RequestFields{
		VersionNumber: testutil.Integer(validInteger),
		UpdateType:    types.UpdateEnumTypeDifferential,
		LocalAuthorizationList: []types.AuthorizationData{
			testutil.AuthorizationData(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() sendlocallist.RequestFields {
	return sendlocallist.RequestFields{
		VersionNumber:          testutil.Integer(validInteger),
		UpdateType:             types.UpdateEnumTypeDifferential,
		LocalAuthorizationList: nil,
		CustomData:             nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message sendlocallist.Request,
	want sendlocallist.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"VersionNumber",
		message.VersionNumber(),
		want.VersionNumber,
	)
	testutil.RequireEqual(
		t,
		"UpdateType",
		message.UpdateType(),
		want.UpdateType,
	)
	testutil.RequireEqual(
		t,
		"LocalAuthorizationList",
		message.LocalAuthorizationList(),
		want.LocalAuthorizationList,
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
	message, err := sendlocallist.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := sendlocallist.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := sendlocallist.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.LocalAuthorizationList)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.LocalAuthorizationList())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*sendlocallist.RequestFields)
		field string
		want  error
	}{
		{
			name: "updateType empty",
			edit: func(fields *sendlocallist.RequestFields) {
				fields.UpdateType = ""
			},
			field: "updateType",
			want:  types.ErrEmptyValue,
		},
		{
			name: "updateType not a value",
			edit: func(fields *sendlocallist.RequestFields) {
				fields.UpdateType = bogus
			},
			field: "updateType",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := sendlocallist.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				sendlocallist.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() sendlocallist.ResponseFields {
	return sendlocallist.ResponseFields{
		Status:     types.SendLocalListStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() sendlocallist.ResponseFields {
	return sendlocallist.ResponseFields{
		Status:     types.SendLocalListStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message sendlocallist.Response,
	want sendlocallist.ResponseFields,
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
	message, err := sendlocallist.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := sendlocallist.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := sendlocallist.NewResponse(fields)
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
		edit  func(*sendlocallist.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *sendlocallist.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *sendlocallist.ResponseFields) {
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

			message, err := sendlocallist.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				sendlocallist.Response{},
			)
		})
	}
}

func TestNewRequest_DuplicateIdToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		item types.AuthorizationData
		want error
	}{
		{
			name: "same value and type",
			item: authorizationData(t, "id1", "s"),
			want: types.ErrInvalidValue,
		},
		{
			name: "same value in other case",
			item: authorizationData(t, "ID1", "s"),
			want: types.ErrInvalidValue,
		},
		{
			name: "same value, other type",
			item: authorizationData(t, "id1", "Other"),
			want: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			fields.LocalAuthorizationList = append(
				fields.LocalAuthorizationList,
				test.item,
			)

			_, err := sendlocallist.NewRequest(fields)
			if test.want == nil {
				testutil.RequireNoError(t, err)

				return
			}

			testutil.RequireFieldError(
				t,
				err,
				"localAuthorizationList[1].idToken",
				test.want,
			)
		})
	}
}

// authorizationData returns an AuthorizationData whose IdToken has the
// value idToken and the type idTokenType.
func authorizationData(
	t *testing.T,
	idToken, idTokenType string,
) types.AuthorizationData {
	t.Helper()

	value, err := types.NewIdentifierString255(idToken)
	testutil.RequireNoError(t, err)

	kind, err := types.NewString20(idTokenType)
	testutil.RequireNoError(t, err)

	token, err := types.NewIdTokenType(types.IdTokenTypeFields{
		IdToken:        value,
		Type:           kind,
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	testutil.RequireNoError(t, err)

	item, err := types.NewAuthorizationData(types.AuthorizationDataFields{
		IdTokenInfo: nil,
		IdToken:     token,
		CustomData:  nil,
	})
	testutil.RequireNoError(t, err)

	return item
}
