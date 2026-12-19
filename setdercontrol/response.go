package setdercontrol

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// SetDERControlResponse.
	responseSection = "Messages 1.75.2"
	// responseSupersededIDsMinItems is the least number of items of
	// supersededIds (0..24).
	responseSupersededIDsMinItems = 0
	// responseSupersededIDsMaxItems is the largest number of items of
	// supersededIds (0..24); 0 means no maximum.
	responseSupersededIDsMaxItems = 24
	// responseStatusRule is the description of status in section 1.75.2.
	responseStatusRule = "Required. Result of operation."
	// responseSupersededIDsRule is the description of supersededIds in section
	// 1.75.2.
	responseSupersededIDsRule = "Optional. List of controlIds that are " +
		"superseded as a result of setting this control."
)

// ResponseFields holds the fields of a SetDERControlResponse message (section
// 1.75.2). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type ResponseFields struct {
	// Status is status, [types.DERControlStatusEnumType], 1..1. Spec:
	// "Required. Result of operation."
	Status types.DERControlStatusEnumType
	// SupersededIds is supersededIds, identifierString[0..36], 0..24. Spec:
	// "Optional. List of controlIds that are superseded as a result of setting
	// this control."
	SupersededIds []types.IdentifierString36 //nolint:revive // Spec name supersededIds.
	// StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional.
	// Additional details on status"
	StatusInfo *types.StatusInfoType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 SetDERControlResponse message.
//
// Fields: status ([types.DERControlStatusEnumType], 1..1), supersededIds
// (identifierString[0..36], 0..24), statusInfo ([types.StatusInfoType], 0..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.75.2
// SetDERControlResponse.
type Response struct {
	status        types.DERControlStatusEnumType
	supersededIds []types.IdentifierString36 //nolint:revive // Spec name supersededIds.
	statusInfo    *types.StatusInfoType
	customData    *types.CustomDataType
}

// NewResponse returns the SetDERControlResponse message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Response. Each
// Field is the path of the field in the message. The rules:
//   - status: required, and a value of [types.DERControlStatusEnumType]
//     (section 3.34). The empty string wraps [types.ErrEmptyValue].
//   - supersededIds: at most 24 items (0..24).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.RequiredEnum(
			"status",
			"DERControlStatusEnumType",
			fields.Status,
			responseStatusRule,
			responseSection,
			"Enumerations 3.34",
		),
		check.Items(
			"supersededIds",
			"identifierString[0..36]",
			responseSupersededIDsRule,
			responseSection,
			len(fields.SupersededIds),
			responseSupersededIDsMinItems,
			responseSupersededIDsMaxItems,
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		status:        fields.Status,
		supersededIds: clone.Slice(fields.SupersededIds),
		statusInfo:    clone.Pointer(fields.StatusInfo),
		customData:    clone.Pointer(fields.CustomData),
	}, nil
}

// Status returns status (section 1.75.2): "Result of operation."
func (r Response) Status() types.DERControlStatusEnumType {
	return r.status
}

// SupersededIds returns a copy of supersededIds (section 1.75.2): "List of
// controlIds that are superseded as a result of setting this control." It
// copies the list on each call: call it once and keep the result.
func (r Response) SupersededIds() []types.IdentifierString36 { //nolint:revive // Spec name supersededIds.
	return clone.Slice(r.supersededIds)
}

// StatusInfo returns a copy of statusInfo (section 1.75.2), or nil if the field
// is absent: "Additional details on status"
func (r Response) StatusInfo() *types.StatusInfoType {
	return clone.Pointer(r.statusInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
