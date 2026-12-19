// Package setvariables implements the OCPP 2.1 SetVariables message (Part 2,
// Messages, section 1.81): SetVariablesRequest and SetVariablesResponse.
//
// SetVariablesRequest (section 1.81.1): "This contains the field definition of
// the SetVariablesRequest PDU sent by the CSMS to the Charging Station."
//
// SetVariablesResponse (section 1.81.2): "This contains the field definition of
// the SetVariablesResponse PDU sent by the Charging Station to the CSMS in
// response to a SetVariablesRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package setvariables
