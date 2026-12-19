// Package setmonitoringbase implements the OCPP 2.1 SetMonitoringBase message
// (Part 2, Messages, section 1.77): SetMonitoringBaseRequest and
// SetMonitoringBaseResponse.
//
// SetMonitoringBaseRequest (section 1.77.1): "This contains the field
// definition of the SetMonitoringBaseRequest PDU sent by the CSMS to the
// Charging Station."
//
// SetMonitoringBaseResponse (section 1.77.2): "This contains the field
// definition of the SetMonitoringBaseResponse PDU sent by the Charging Station
// to the CSMS in response to a SetMonitoringBaseRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package setmonitoringbase
