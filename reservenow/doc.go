// Package reservenow implements the OCPP 2.1 ReserveNow message (Part 2,
// Messages, section 1.69): ReserveNowRequest and ReserveNowResponse.
//
// ReserveNowRequest (section 1.69.1): "This contains the field definition of
// the ReserveNowRequest PDU sent by the CSMS to the Charging Station."
//
// ReserveNowResponse (section 1.69.2): "This contains the field definition of
// the ReserveNowResponse PDU sent by the Charging Station to the CSMS in
// response to ReserveNowRequest PDU."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package reservenow
