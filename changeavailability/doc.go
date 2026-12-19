// Package changeavailability implements the OCPP 2.1 ChangeAvailability message
// (Part 2, Messages, section 1.8): ChangeAvailabilityRequest and
// ChangeAvailabilityResponse.
//
// ChangeAvailabilityRequest (section 1.8.1): "This contains the field
// definition of the ChangeAvailabilityRequest PDU sent by the CSMS to the
// Charging Station."
//
// ChangeAvailabilityResponse (section 1.8.2): "This contains the field
// definition of the ChangeAvailabilityResponse PDU sent by the Charging Station
// to the CSMS."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package changeavailability
