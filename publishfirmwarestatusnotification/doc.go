// Package publishfirmwarestatusnotification implements the OCPP 2.1
// PublishFirmwareStatusNotification message (Part 2, Messages, section 1.61):
// PublishFirmwareStatusNotificationRequest and
// PublishFirmwareStatusNotificationResponse.
//
// PublishFirmwareStatusNotificationRequest (section 1.61.1): "This contains the
// field definition of the PublishFirmwareStatusNotificationRequest PDU sent by
// the Charging Station to the CSMS."
//
// PublishFirmwareStatusNotificationResponse (section 1.61.2): "This contains
// the field definition of the PublishFirmwareStatusNotificationResponse PDU
// sent by the CSMS to the Charging station in response to a
// PublishFirmwareStatusNotificationRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package publishfirmwarestatusnotification
