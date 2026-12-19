// Package updatedynamicschedule implements the OCPP 2.1 UpdateDynamicSchedule
// message (Part 2, Messages, section 1.88): UpdateDynamicScheduleRequest and
// UpdateDynamicScheduleResponse.
//
// UpdateDynamicScheduleRequest (section 1.88.1): "(2.1) This message is used to
// update a setpoint or limit in a dynamic charging profile. Id of dynamic
// charging profile to update."
//
// UpdateDynamicScheduleResponse (section 1.88.2): "(2.1) Returns whether the
// Charging Station has been able to process the message successfully."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package updatedynamicschedule
