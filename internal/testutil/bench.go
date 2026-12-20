package testutil

import "testing"

// BenchOf returns a benchmark of build with the fields that fields
// returns.
func BenchOf[F, M any](
	fields func() F,
	build func(F) (M, error),
) func(*testing.B) {
	return func(b *testing.B) {
		b.Helper()

		input := fields()

		b.ReportAllocs()

		for b.Loop() {
			_, err := build(input)
			if err != nil {
				b.Fatal(err)
			}
		}
	}
}
