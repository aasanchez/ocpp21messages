// Package notifyevent implements the OCPP 2.1 NotifyEvent message (Part 2,
// Messages, section 1.52): NotifyEventRequest and NotifyEventResponse.
//
// NotifyEventRequest (section 1.52.1): "This contains the field definition of
// the NotifyEventRequest PDU sent by the Charging Station to the CSMS."
//
// NotifyEventResponse (section 1.52.2): "Response to NotifyEventRequest. No
// fields are defined."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package notifyevent
