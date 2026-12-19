// Package afrrsignal implements the OCPP 2.1 AFRRSignal message (Part 2,
// Messages, section 1.2): AFRRSignalRequest and AFRRSignalResponse.
//
// AFRRSignalRequest (section 1.2.1): "(2.1) This message passes an aFRR signal
// on to the charging station. Charging station uses the value of signal to
// select a matching power value from the v2xSignalWattCurve in the
// ChargingSchedulePeriod."
//
// AFRRSignalResponse (section 1.2.2): "(2.1) Response stating whether signal
// was accepted. Response will be Accepted if a v2xSignalWattCurve_ element
// exists in the ChargingSchedulePeriodType for that point in time."
//
// # Messages
//
// Build the request with [NewRequest] and [RequestFields], and the response
// with [NewResponse] and [ResponseFields]. Each message is an immutable value:
// its fields are unexported, and each field has an accessor with the spec name.
// An optional field is a pointer, and nil means that the message does not have
// the field. The constructors copy pointers and slices, and the accessors
// return copies.
package afrrsignal
