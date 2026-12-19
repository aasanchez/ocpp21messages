// Package notifydisplaymessages implements the OCPP 2.1 NotifyDisplayMessages
// message (Part 2, Messages, section 1.49): NotifyDisplayMessagesRequest and
// NotifyDisplayMessagesResponse.
//
// NotifyDisplayMessagesRequest (section 1.49.1): "This contains the field
// definition of the NotifyDisplayMessagesRequest PDU sent by the Charging
// Station to the CSMS."
//
// NotifyDisplayMessagesResponse (section 1.49.2): "The
// NotifyDisplayMessagesResponse message is sent by the CSMS to the Charging
// Station in response to a NotifyDisplayMessagesRequest. No fields are
// defined."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package notifydisplaymessages
