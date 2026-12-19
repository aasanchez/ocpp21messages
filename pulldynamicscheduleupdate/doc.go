// Package pulldynamicscheduleupdate implements the OCPP 2.1
// PullDynamicScheduleUpdate message (Part 2, Messages, section 1.62):
// PullDynamicScheduleUpdateRequest and PullDynamicScheduleUpdateResponse.
//
// PullDynamicScheduleUpdateRequest (section 1.62.1): "(2.1) This message is
// sent by a Charging Station to request an update of setpoints and/or limits of
// the charging profile with given chargingProfileId."
//
// PullDynamicScheduleUpdateResponse (section 1.62.2): "(2.1) If no data can be
// provided by CSMS, then the response will only contain status."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package pulldynamicscheduleupdate
