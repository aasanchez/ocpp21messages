// Package ocpp21messages implements the messages of OCPP 2.1 Edition 2,
// Part 2 (Specification), section 1 Messages, with the errata sheet
// 2026-09, and the rules that the spec states for their fields.
//
// This root package holds only the overview. Each message has a package of
// its own, named after the message in lower case, such as authorize or
// transactionevent. The module holds all 91 messages, checked against the
// official JSON schemas of Part 3, with fuzz, race and benchmark suites.
// v1.0.0 is the first stable release.
//
// # Scope
//
// The module holds only the messages of Part 2, section 1. The primitive
// datatypes, datatypes and enumerations, and their rules, belong to
// github.com/aasanchez/ocpp21types. The use cases of Part 2 describe
// behaviour and are not checked here. JSON encoding (Part 4, OCPP-J)
// belongs to a transport library.
//
// # Messages
//
// Each message package has a Request and a Response type. Build them with
// NewRequest(RequestFields) and NewResponse(ResponseFields), which take the
// validated values of ocpp21types. A message is immutable: its fields are
// unexported, and each field has an accessor with the spec name. An
// optional field is a pointer, and nil means that the message does not
// have the field. NotifyPeriodicEventStream is a SEND message, so its
// package has no Response.
//
// Every message has the optional customData field of the JSON schemas,
// of type CustomDataType from ocpp21types.
//
// # Errors
//
// A constructor returns an error only when section 1 states a rule for
// the message, or when a class field holds a value that its ocpp21types
// constructor did not build. The error joins one *ValidationError of
// ocpp21types for each broken rule. Its Field is the path of the field in
// the message, such as "idTokenInfo.status". The package never panics,
// logs or exits.
package ocpp21messages
