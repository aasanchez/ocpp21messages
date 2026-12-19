// Package getvariables implements the OCPP 2.1 GetVariables message (Part 2,
// Messages, section 1.39): GetVariablesRequest and GetVariablesResponse.
//
// GetVariablesRequest (section 1.39.1): "This contains the field definition of
// the GetVariablesRequest PDU sent by the CSMS to the Charging Station."
//
// GetVariablesResponse (section 1.39.2): "This contains the field definition of
// the GetVariablesResponse PDU sent by the CSMS to the Charging Station in
// response to GetVariablesRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package getvariables
