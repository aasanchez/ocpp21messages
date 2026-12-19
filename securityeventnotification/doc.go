// Package securityeventnotification implements the OCPP 2.1
// SecurityEventNotification message (Part 2, Messages, section 1.71):
// SecurityEventNotificationRequest and SecurityEventNotificationResponse.
//
// SecurityEventNotificationRequest (section 1.71.1): "Sent by the Charging
// Station to the CSMS in case of a security event."
//
// SecurityEventNotificationResponse (section 1.71.2): "Sent by the CSMS to the
// Charging Station to confirm the receipt of a SecurityEventNotificationRequest
// message. No fields are defined."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package securityeventnotification
