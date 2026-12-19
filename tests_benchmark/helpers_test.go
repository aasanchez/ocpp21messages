//go:build bench

package benchmark

import "testing"

// benchOf returns a benchmark of build with the fields that fields
// returns.
func benchOf[F, M any](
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
