package cleartariffs

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// responseSection is the section of Part 2 that defines
	// ClearTariffsResponse.
	responseSection = "Messages 1.15.2"
	// responseClearTariffsResultMinItems is the least number of items of
	// clearTariffsResult (1..*).
	responseClearTariffsResultMinItems = 1
	// responseClearTariffsResultMaxItems is the largest number of items of
	// clearTariffsResult (1..*); 0 means no maximum.
	responseClearTariffsResultMaxItems = 0
	// responseClearTariffsResultRule is the description of clearTariffsResult
	// in section 1.15.2.
	responseClearTariffsResultRule = "Required. Result per tariff."
)

// ResponseFields holds the fields of a ClearTariffsResponse message (section
// 1.15.2). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type ResponseFields struct {
	// ClearTariffsResult is clearTariffsResult, [types.ClearTariffsResultType],
	// 1..*. Spec: "Required. Result per tariff."
	ClearTariffsResult []types.ClearTariffsResultType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 ClearTariffsResponse message.
//
// Fields: clearTariffsResult ([types.ClearTariffsResultType], 1..*), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.15.2
// ClearTariffsResponse.
type Response struct {
	clearTariffsResult []types.ClearTariffsResultType
	customData         *types.CustomDataType
}

// NewResponse returns the ClearTariffsResponse message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Response. Each
// Field is the path of the field in the message. The rules:
//   - clearTariffsResult: at least one item (1..*).
//   - clearTariffsResult: a value built by [types.NewClearTariffsResultType],
//     not the zero value ClearTariffsResultType{}, which breaks the rules of
//     its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewResponse does not check them again.
func NewResponse(fields ResponseFields) (Response, error) {
	err := errors.Join(
		check.Items(
			"clearTariffsResult",
			"ClearTariffsResultType",
			responseClearTariffsResultRule,
			responseSection,
			len(fields.ClearTariffsResult),
			responseClearTariffsResultMinItems,
			responseClearTariffsResultMaxItems,
		),
		check.ClassItems(
			"clearTariffsResult",
			fields.ClearTariffsResult,
			types.NewClearTariffsResultType,
		),
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		clearTariffsResult: clone.Slice(fields.ClearTariffsResult),
		customData:         clone.Pointer(fields.CustomData),
	}, nil
}

// ClearTariffsResult returns a copy of clearTariffsResult (section 1.15.2):
// "Result per tariff." It copies the list on each call: call it once and keep
// the result.
func (r Response) ClearTariffsResult() []types.ClearTariffsResultType {
	return clone.Slice(r.clearTariffsResult)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
