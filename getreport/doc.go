// Package getreport implements the OCPP 2.1 GetReport message (Part 2,
// Messages, section 1.36): GetReportRequest and GetReportResponse.
//
// GetReportRequest (section 1.36.1): "This contains the field definition of the
// GetReportRequest PDU sent by the CSMS to the Charging Station."
//
// GetReportResponse (section 1.36.2): "The response to a GetReportRequest, sent
// by the Charging Station to the CSMS."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package getreport
