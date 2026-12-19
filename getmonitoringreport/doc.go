// Package getmonitoringreport implements the OCPP 2.1 GetMonitoringReport
// message (Part 2, Messages, section 1.34): GetMonitoringReportRequest and
// GetMonitoringReportResponse.
//
// GetMonitoringReportRequest (section 1.34.1): "This contains the field
// definition of the GetMonitoringReportRequest PDU sent by the CSMS to the
// Charging Station."
//
// GetMonitoringReportResponse (section 1.34.2): "This contains the field
// definition of the GetMonitoringReportResponse PDU sent by the Charging
// Station to the CSMS."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package getmonitoringreport
