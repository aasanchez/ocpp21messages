// Package clone copies the pointers and slices that a message stores or
// returns, so a message never shares memory with the caller. The values of
// ocpp21types are immutable, so a shallow copy is enough.
//
// It is internal, so it is not part of the public API.
package clone

// Pointer returns a pointer to a copy of *value, or nil if value is nil.
func Pointer[T any](value *T) *T {
	if value == nil {
		return nil
	}

	copied := *value

	return &copied
}

// Slice returns a copy of values. It returns nil if values is nil, and an
// empty slice if values is empty, so nil and empty stay different.
func Slice[S ~[]E, E any](values S) S { //nolint:ireturn // S is a slice.
	if values == nil {
		return nil
	}

	copied := make(S, len(values))
	copy(copied, values)

	return copied
}
