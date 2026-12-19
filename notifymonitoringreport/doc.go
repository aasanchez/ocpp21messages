// Package notifymonitoringreport implements the OCPP 2.1 NotifyMonitoringReport
// message (Part 2, Messages, section 1.53): NotifyMonitoringReportRequest and
// NotifyMonitoringReportResponse.
//
// NotifyMonitoringReportRequest (section 1.53.1): "This contains the field
// definition of the NotifyMonitoringRequest PDU sent by the Charging Station to
// the CSMS."
//
// NotifyMonitoringReportResponse (section 1.53.2): "Response to a
// NotifyMonitoringRequest message. No fields are defined."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package notifymonitoringreport
