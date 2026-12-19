// Package reservationstatusupdate implements the OCPP 2.1
// ReservationStatusUpdate message (Part 2, Messages, section 1.68):
// ReservationStatusUpdateRequest and ReservationStatusUpdateResponse.
//
// ReservationStatusUpdateRequest (section 1.68.1): "This contains the field
// definition of the ReservationStatusUpdateRequest PDU sent by the Charging
// Station to the CSMS."
//
// ReservationStatusUpdateResponse (section 1.68.2): "This contains the field
// definition of the ReservationStatusUpdateResponse PDU sent by the CSMS to the
// Charging Station in response to a ReservationStatusUpdateRequest. No fields
// are defined."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package reservationstatusupdate
