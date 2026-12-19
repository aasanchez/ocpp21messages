// Package check holds the helpers that the message packages use to check
// the rules of Part 2, section 1, and to report a failure in the error
// model of ocpp21types: every failure is a [*types.ValidationError] whose
// Field is the path of the field in the message, in the spec spelling,
// such as "idTokenInfo.status".
//
// It is internal, so it is not part of the public API.
package check

import (
	"errors"
	"reflect"
	"strconv"
	"strings"

	types "github.com/aasanchez/ocpp21types"
)

const (
	// emptyText is the empty string, the zero value of an enumeration.
	emptyText = ""
	// emptyLen is the length of an empty list.
	emptyLen = 0
)

// enumeration is an enumeration of ocpp21types: a string type with an
// IsValid method.
type enumeration interface {
	~string
	IsValid() bool
}

// InField adds field to the front of the Field path of every
// [*types.ValidationError] in err, and returns err. It returns nil if err is
// nil. For example, InField("idTokenInfo", err) turns the Field "status"
// into "idTokenInfo.status", and InField("meterValue[0]", err) turns
// "sampledValue[1].value" into "meterValue[0].sampledValue[1].value".
func InField(field string, err error) error {
	for _, validationErr := range types.ValidationErrors(err) {
		switch {
		case validationErr.Field == emptyText:
			validationErr.Field = field
		case strings.HasPrefix(validationErr.Field, "["):
			validationErr.Field = field + validationErr.Field
		default:
			validationErr.Field = field + "." + validationErr.Field
		}
	}

	return err
}

// Index returns the path of the item at index in the list field, for
// example Index("meterValue", 0) returns "meterValue[0]".
func Index(field string, index int) string {
	return field + "[" + strconv.Itoa(index) + "]"
}

// Class checks a class field of a message. A value of an ocpp21types class
// is either built by its constructor, and then meets every rule, or it is
// the zero value, because the fields of a class are unexported. Class
// returns nil for a value that is not the zero value. For the zero value,
// it returns the error of build, the constructor of the class, called with
// the zero value of its fields struct, with field added to the front of
// each Field path. That error is nil when the zero value meets every rule.
func Class[T, F any](field string, value T, build func(F) (T, error)) error {
	if !reflect.ValueOf(&value).Elem().IsZero() {
		return nil
	}

	var fields F

	_, err := build(fields)

	return InField(field, err)
}

// OptionalClass checks an optional class field of a message. It returns nil
// when the field is absent (value is nil), and otherwise the result of
// [Class].
func OptionalClass[T, F any](
	field string, value *T, build func(F) (T, error),
) error {
	if value == nil {
		return nil
	}

	return Class(field, *value, build)
}

// ClassItems checks each item of a list field of a message with [Class].
// It returns the errors of the items, each with the path of its item, such
// as "meterValue[1].timestamp", joined in order.
func ClassItems[T, F any](
	field string, values []T, build func(F) (T, error),
) error {
	errs := make([]error, emptyLen, len(values))

	for index, value := range values {
		errs = append(errs, Class(Index(field, index), value, build))
	}

	return errors.Join(errs...)
}

// Empty returns a [*types.ValidationError] that wraps [types.ErrEmptyValue]
// for a required field of a message that holds no value. rule is the spec
// text of the field and section is the section of the message, such as
// "Messages 1.3.1".
func Empty(field, ocppType, rule, section string) error {
	return &types.ValidationError{
		Field:   field,
		Type:    ocppType,
		Value:   emptyText,
		Rule:    rule,
		Section: section,
		Err:     types.ErrEmptyValue,
	}
}

// Invalid returns a [*types.ValidationError] that wraps
// [types.ErrInvalidValue] for a rule of a message. rule is the spec text of
// the rule and section is the section of the message.
func Invalid(field, ocppType, value, rule, section string) error {
	return &types.ValidationError{
		Field:   field,
		Type:    ocppType,
		Value:   value,
		Rule:    rule,
		Section: section,
		Err:     types.ErrInvalidValue,
	}
}

// RequiredEnum checks a required enumeration field of a message. It returns
// nil when value is a value of the enumeration ocppType. It returns a
// [*types.ValidationError] that wraps [types.ErrEmptyValue] when value is
// empty, with rule and section, the spec text of the field and the section
// of the message. It returns one that wraps [types.ErrInvalidValue] for any
// other text, with enumSection, the section of the enumeration, such as
// "Enumerations 3.43".
func RequiredEnum[E enumeration](
	field, ocppType string, value E, rule, section, enumSection string,
) error {
	if value == emptyText {
		return Empty(field, ocppType, rule, section)
	}

	return OptionalEnum(field, ocppType, &value, enumSection)
}

// OptionalEnum checks an optional enumeration field of a message. It
// returns nil when value is nil or points to a value of the enumeration
// ocppType. Otherwise it returns a [*types.ValidationError] with
// enumSection, the section of the enumeration. The error wraps
// [types.ErrEmptyValue] when value points to an empty string, as in
// ocpp21types, and [types.ErrInvalidValue] for any other text.
func OptionalEnum[E enumeration](
	field, ocppType string, value *E, enumSection string,
) error {
	if value == nil || (*value).IsValid() {
		return nil
	}

	if *value == emptyText {
		return Empty(
			field,
			ocppType,
			"the empty string is not a value of the "+ocppType+" enumeration",
			enumSection,
		)
	}

	return Invalid(
		field,
		ocppType,
		string(*value),
		"not a value of the "+ocppType+" enumeration",
		enumSection,
	)
}

// EnumItems checks each item of a list field of enumerations with
// [OptionalEnum]. It returns the errors of the items, each with the path
// of its item, such as "allowedEnergyTransfer[1]", joined in order.
func EnumItems[E enumeration](
	field, ocppType string, values []E, enumSection string,
) error {
	errs := make([]error, emptyLen, len(values))

	for index := range values {
		errs = append(
			errs,
			OptionalEnum(
				Index(field, index), ocppType, &values[index], enumSection,
			),
		)
	}

	return errors.Join(errs...)
}

// Items checks the number of items of a list field. It returns a
// [*types.ValidationError] that wraps [types.ErrEmptyValue] when the field
// is required (minimum 1) and the list is empty, and one that wraps
// [types.ErrInvalidValue] when the list has more than maximum items. A
// maximum of 0 means no maximum (cardinality 0..* or 1..*). ocppType is
// the type of an item, rule the spec text of the field and section the
// section of the message.
func Items(
	field, ocppType, rule, section string, count, minimum, maximum int,
) error {
	if count < minimum {
		return Empty(field, ocppType, rule, section)
	}

	if maximum > emptyLen && count > maximum {
		return Invalid(
			field, ocppType, strconv.Itoa(count)+" items", rule, section,
		)
	}

	return nil
}

// Integer checks an integer field whose type gives it a range, such as
// "integer, 0 <= val". It returns nil when value holds a value from low to
// high, and otherwise a [*types.ValidationError] that wraps
// [types.ErrInvalidValue]. ocppType is the field type as the spec writes
// it, rule the range, such as "0 <= val", and section the section of the
// message.
func Integer(
	field, ocppType, rule, section string, value types.Integer, low, high int32,
) error {
	number := value.Value()
	if number >= low && number <= high {
		return nil
	}

	return Invalid(field, ocppType, value.String(), rule, section)
}

// OptionalInteger checks an optional integer field with [Integer]. It
// returns nil when the field is absent (value is nil).
func OptionalInteger(
	field, ocppType, rule, section string,
	value *types.Integer,
	low, high int32,
) error {
	if value == nil {
		return nil
	}

	return Integer(field, ocppType, rule, section, *value, low, high)
}

// IntegerItems checks each item of a list field of integers with
// [Integer]. It returns the errors of the items, each with the path of its
// item, such as "chargingProfileId[1]", joined in order.
func IntegerItems(
	field, ocppType, rule, section string,
	values []types.Integer,
	low, high int32,
) error {
	errs := make([]error, emptyLen, len(values))

	for index, value := range values {
		errs = append(
			errs,
			Integer(
				Index(field, index), ocppType, rule, section, value, low, high,
			),
		)
	}

	return errors.Join(errs...)
}
