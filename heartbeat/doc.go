// Package heartbeat implements the OCPP 2.1 Heartbeat message (Part 2,
// Messages, section 1.40): HeartbeatRequest and HeartbeatResponse.
//
// HeartbeatRequest (section 1.40.1): "This contains the field definition of the
// HeartbeatRequest PDU sent by the Charging Station to the CSMS. No fields are
// defined."
//
// HeartbeatResponse (section 1.40.2): "This contains the field definition of
// the HeartbeatResponse PDU sent by the CSMS to the Charging Station in
// response to a HeartbeatRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package heartbeat
