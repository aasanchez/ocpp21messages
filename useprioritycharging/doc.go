// Package useprioritycharging implements the OCPP 2.1 UsePriorityCharging
// message (Part 2, Messages, section 1.90): UsePriorityChargingRequest and
// UsePriorityChargingResponse.
//
// UsePriorityChargingRequest (section 1.90.1): "(2.1) Message sent by CSMS to
// tell Charging Station to switch to the priority charging profile, that allows
// for the maximum possible current or power under current circumstances.
// Message contains a transactionId, because it only applies to the transaction
// in progress."
//
// UsePriorityChargingResponse (section 1.90.2): "(2.1) Status of the
// UsePriorityChargingRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package useprioritycharging
