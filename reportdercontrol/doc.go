// Package reportdercontrol implements the OCPP 2.1 ReportDERControl message
// (Part 2, Messages, section 1.64): ReportDERControlRequest and
// ReportDERControlResponse.
//
// ReportDERControlRequest (section 1.64.1): "Reports DER controls requested by
// a GetDERControlRequest message. The report may consist of more than one
// message."
//
// ReportDERControlResponse (section 1.64.2): "This is an empty message sent by
// CSMS in response to a ReportDERControlRequest message."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package reportdercontrol
