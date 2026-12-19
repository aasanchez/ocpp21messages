// Package firmwarestatusnotification implements the OCPP 2.1
// FirmwareStatusNotification message (Part 2, Messages, section 1.22):
// FirmwareStatusNotificationRequest and FirmwareStatusNotificationResponse.
//
// FirmwareStatusNotificationRequest (section 1.22.1): "This contains the field
// definition of the FirmwareStatusNotificationRequest PDU sent by the Charging
// Station to the CSMS."
//
// FirmwareStatusNotificationResponse (section 1.22.2): "This contains the field
// definition of the FirmwareStatusNotificationResponse PDU sent by the CSMS to
// the Charging Station in response to a FirmwareStatusNotificationRequest. No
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
package firmwarestatusnotification
