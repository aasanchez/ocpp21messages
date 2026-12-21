//go:build !functional && !integration

package check_test

import (
	"errors"
	"math"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/check"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// field is the name of the field in the tests.
	field = "field"
	// section is the section in the tests.
	section = "Messages 1.0"
	// rule is the rule in the tests.
	rule = "Required. A rule."
	// low and high are the range in the tests.
	low  = 0
	high = 3
	// rangeText is the range as the spec writes it.
	rangeText = "0 <= val <= 3"
	// rangeType is the field type with its range.
	rangeType = "integer, 0 <= val <= 3"
	// below and above are just outside the range.
	below = -1
	above = 4
	// none, one, maxItems and tooMany are numbers of items.
	none     = 0
	one      = 1
	maxItems = 2
	tooMany  = 3
	// second is the path of the second item of field.
	second = field + "[1]"
)

func TestInField(t *testing.T) {
	t.Parallel()

	got := check.InField(field, nil)
	if got != nil {
		t.Errorf("InField(nil) = %v, want nil", got)
	}

	err := errors.Join(
		check.Invalid("", rangeType, "", rule, section),
		check.Invalid("[1]", rangeType, "", rule, section),
		check.Empty("status", rangeType, rule, section),
	)
	want := []string{field, second, field + ".status"}

	for index, validationErr := range types.ValidationErrors(
		check.InField(field, err),
	) {
		if validationErr.Field != want[index] {
			t.Errorf("Field = %q, want %q", validationErr.Field, want[index])
		}
	}
}

func TestClass(t *testing.T) {
	t.Parallel()

	valid := testutil.IdTokenInfoType()

	testutil.RequireNoError(
		t, check.Class(field, valid, types.NewIdTokenInfoType),
	)
	testutil.RequireNoError(
		t,
		check.OptionalClass[types.IdTokenInfoType](
			field, nil, types.NewIdTokenInfoType,
		),
	)
	testutil.RequireNoError(
		t, check.OptionalClass(field, &valid, types.NewIdTokenInfoType),
	)
	testutil.RequireFieldError(
		t,
		check.OptionalClass(
			field, &types.IdTokenInfoType{}, types.NewIdTokenInfoType,
		),
		field,
		types.ErrEmptyValue,
	)
	testutil.RequireFieldError(
		t,
		check.ClassItems(
			field,
			[]types.IdTokenInfoType{valid, {}},
			types.NewIdTokenInfoType,
		),
		second,
		types.ErrEmptyValue,
	)
}

func TestEnums(t *testing.T) {
	t.Parallel()

	accepted := types.GenericStatusEnumTypeAccepted
	empty := types.GenericStatusEnumType("")
	bogus := types.GenericStatusEnumType("Bogus")
	ocppType := "GenericStatusEnumType"
	enumSection := "Enumerations 3.43"

	testutil.RequireNoError(
		t,
		check.RequiredEnum(
			field, ocppType, accepted, rule, section, enumSection,
		),
	)
	testutil.RequireFieldError(
		t,
		check.RequiredEnum(field, ocppType, empty, rule, section, enumSection),
		field,
		types.ErrEmptyValue,
	)
	testutil.RequireFieldError(
		t,
		check.RequiredEnum(field, ocppType, bogus, rule, section, enumSection),
		field,
		types.ErrInvalidValue,
	)
	testutil.RequireNoError(
		t,
		check.OptionalEnum[types.GenericStatusEnumType](
			field, ocppType, nil, enumSection,
		),
	)
	testutil.RequireFieldError(
		t,
		check.OptionalEnum(field, ocppType, &empty, enumSection),
		field,
		types.ErrEmptyValue,
	)
	testutil.RequireFieldError(
		t,
		check.EnumItems(
			field,
			ocppType,
			[]types.GenericStatusEnumType{accepted, bogus},
			enumSection,
		),
		second,
		types.ErrInvalidValue,
	)
}

func TestItems(t *testing.T) {
	t.Parallel()

	testutil.RequireNoError(
		t, check.Items(field, rangeType, rule, section, one, one, none),
	)
	testutil.RequireNoError(
		t, check.Items(
			field, rangeType, rule, section, maxItems, none, maxItems,
		),
	)
	testutil.RequireFieldError(
		t,
		check.Items(field, rangeType, rule, section, none, one, maxItems),
		field,
		types.ErrEmptyValue,
	)
	testutil.RequireFieldError(
		t,
		check.Items(
			field, rangeType, rule, section, tooMany, none, maxItems,
		),
		field,
		types.ErrInvalidValue,
	)
}

func TestIntegers(t *testing.T) {
	t.Parallel()

	inRange := testutil.Integer(high)
	tooLow := testutil.Integer(below)
	tooHigh := testutil.Integer(above)

	testutil.RequireNoError(
		t,
		check.Integer(field, rangeType, rangeText, section, inRange, low, high),
	)
	testutil.RequireFieldError(
		t,
		check.Integer(field, rangeType, rangeText, section, tooLow, low, high),
		field,
		types.ErrInvalidValue,
	)
	testutil.RequireNoError(
		t,
		check.OptionalInteger(
			field, rangeType, rangeText, section, nil, low, math.MaxInt32,
		),
	)
	testutil.RequireFieldError(
		t,
		check.OptionalInteger(
			field, rangeType, rangeText, section, &tooHigh, low, high,
		),
		field,
		types.ErrInvalidValue,
	)
	testutil.RequireFieldError(
		t,
		check.IntegerItems(
			field,
			rangeType,
			rangeText,
			section,
			[]types.Integer{inRange, tooHigh},
			low,
			high,
		),
		second,
		types.ErrInvalidValue,
	)
}
