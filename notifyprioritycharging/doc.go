// Package notifyprioritycharging implements the OCPP 2.1 NotifyPriorityCharging
// message (Part 2, Messages, section 1.55): NotifyPriorityChargingRequest and
// NotifyPriorityChargingResponse.
//
// NotifyPriorityChargingRequest (section 1.55.1): "(2.1) Message sent by
// Charging Station to notify CSMS that it has switched to the priority charging
// profile, that allows for the maximum possible current or power under current
// circumstances. Message contains a transactionId, because it only applies to
// the transaction in progress."
//
// NotifyPriorityChargingResponse (section 1.55.2): "(2.1) This response message
// has an empty body."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package notifyprioritycharging
