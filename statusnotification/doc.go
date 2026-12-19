// Package statusnotification implements the OCPP 2.1 StatusNotification message
// (Part 2, Messages, section 1.83): StatusNotificationRequest and
// StatusNotificationResponse.
//
// StatusNotificationRequest (section 1.83.1): "This contains the field
// definition of the StatusNotificationRequest PDU sent by the Charging Station
// to the CSMS. This message might be removed in a future version of OCPP. It
// will be replaced by Device Management Monitoring events."
//
// StatusNotificationResponse (section 1.83.2): "This contains the field
// definition of StatusNotificationResponse sent by the CSMS to the Charging
// Station in response to a StatusNotificationRequest. This message might be
// removed in a future version of OCPP. It will be replaced by Device Management
// Monitoring events. No fields are defined."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package statusnotification
