// Package notifyderstartstop implements the OCPP 2.1 NotifyDERStartStop message
// (Part 2, Messages, section 1.48): NotifyDERStartStopRequest and
// NotifyDERStartStopResponse.
//
// NotifyDERStartStopResponse (section 1.48.2): "This message has no fields."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package notifyderstartstop
