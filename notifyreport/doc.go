// Package notifyreport implements the OCPP 2.1 NotifyReport message (Part 2,
// Messages, section 1.56): NotifyReportRequest and NotifyReportResponse.
//
// NotifyReportRequest (section 1.56.1): "This contains the field definition of
// the NotifyReportRequest PDU sent by the Charging Station to the CSMS."
//
// NotifyReportResponse (section 1.56.2): "Response to a NotifyReportRequest
// message. No fields are defined."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package notifyreport
