// Package clearcache implements the OCPP 2.1 ClearCache message (Part 2,
// Messages, section 1.10): ClearCacheRequest and ClearCacheResponse.
//
// ClearCacheRequest (section 1.10.1): "This contains the field definition of
// the ClearCacheRequest PDU sent by the CSMS to the Charging Station. No fields
// are defined."
//
// ClearCacheResponse (section 1.10.2): "This contains the field definition of
// the ClearCacheResponse PDU sent by the Charging Station to the CSMS in
// response to a ClearCacheRequest."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package clearcache
