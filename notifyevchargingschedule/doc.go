// Package notifyevchargingschedule implements the OCPP 2.1
// NotifyEVChargingSchedule message (Part 2, Messages, section 1.51):
// NotifyEVChargingScheduleRequest and NotifyEVChargingScheduleResponse.
//
// NotifyEVChargingScheduleRequest (section 1.51.1): "The Charging Station uses
// this message to communicate the charging schedule as calculated by the EV to
// the CSMS."
//
// NotifyEVChargingScheduleResponse (section 1.51.2): "Response to a
// NotifyEVChargingScheduleRequest message."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package notifyevchargingschedule
