// Package getbasereport implements the OCPP 2.1 GetBaseReport message (Part 2,
// Messages, section 1.24): GetBaseReportRequest and GetBaseReportResponse.
//
// GetBaseReportRequest (section 1.24.1): "This contains the field definition of
// the GetBaseReportRequest PDU sent by the CSMS to the Charging Station."
//
// GetBaseReportResponse (section 1.24.2): "This contains the field definition
// of the GetBaseReportResponse PDU sent by the Charging Station to the CSMS."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package getbasereport
