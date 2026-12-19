// Package sendlocallist implements the OCPP 2.1 SendLocalList message (Part 2,
// Messages, section 1.72): SendLocalListRequest and SendLocalListResponse.
//
// SendLocalListRequest (section 1.72.1): "This contains the field definition of
// the SendLocalListRequest PDU sent by the CSMS to the Charging Station. If no
// (empty) localAuthorizationList is given and the updateType is Full, all
// IdTokens are removed from the list. Requesting a Differential update without
// or with empty localAuthorizationList will have no effect on the list. All
// IdTokens in the localAuthorizationList MUST be unique, no duplicate values
// are allowed."
//
// SendLocalListResponse (section 1.72.2): "This contains the field definition
// of the SendLocalListResponse PDU sent by the Charging Station to the CSMS in
// response to SendLocalListRequest PDU."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package sendlocallist
