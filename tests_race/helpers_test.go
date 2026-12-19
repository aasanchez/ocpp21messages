//go:build race

package race

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
)

const (
	// raceWorkers is the number of goroutines of each test.
	raceWorkers = 16
	// raceIterations is the number of iterations of each goroutine.
	raceIterations = 200
	// writerWorker is the worker that changes the fields the caller passed
	// in, while the other workers read the message.
	writerWorker = 0
	// errorBuffer holds the first error of the workers.
	errorBuffer = 1
)

// errChanged reports that a message changed while the caller changed the
// fields it was built from.
var errChanged = errors.New("message changed")

// raceOf returns a test that builds a message from fields, then changes
// the fields (worker 0) while the other workers compare the message with
// a second message built from new fields.
func raceOf[F, M any](
	fields func() F,
	build func(F) (M, error),
) func(*testing.T) {
	return func(t *testing.T) {
		t.Helper()

		input := fields()
		message := mustBuild(t, build, input)
		want := mustBuild(t, build, fields())

		runConcurrent(t, func(worker, _ int) error {
			if worker == writerWorker {
				clearFields(reflect.ValueOf(&input).Elem())

				return nil
			}

			return compare(message, want)
		})
	}
}

// mustBuild returns the message that build returns for fields, and fails
// the test now if build returns an error.
func mustBuild[F, M any]( //nolint:ireturn // M is concrete.
	t *testing.T,
	build func(F) (M, error),
	fields F,
) M {
	t.Helper()

	message, err := build(fields)
	if err != nil {
		t.Fatal(err)
	}

	return message
}

// compare returns errChanged when message is not deeply equal to want.
func compare(message, want any) error {
	if !reflect.DeepEqual(message, want) {
		return fmt.Errorf("%w: %+v, want %+v", errChanged, message, want)
	}

	return nil
}

// clearFields sets to the zero value what each pointer field of the
// struct value points to, and each item of each slice field.
func clearFields(value reflect.Value) {
	for _, field := range value.Fields() {
		clearField(field)
	}
}

// clearField sets to the zero value what a pointer field points to, or
// each item of a slice field. It leaves other fields alone: the message
// holds a copy of them.
func clearField(field reflect.Value) {
	switch field.Kind() { //nolint:exhaustive // Values are not shared.
	case reflect.Pointer:
		if !field.IsNil() {
			field.Elem().SetZero()
		}
	case reflect.Slice:
		for item := range field.Len() {
			field.Index(item).SetZero()
		}
	default:
	}
}

// runConcurrent runs check raceIterations times in each of raceWorkers
// goroutines, and fails t with the first error that check returns.
func runConcurrent(
	t *testing.T,
	check func(worker int, iteration int) error,
) {
	t.Helper()

	var (
		group      sync.WaitGroup
		shouldStop atomic.Bool
	)

	errs := make(chan error, errorBuffer)

	for worker := range raceWorkers {
		group.Go(func() {
			err := runWorker(worker, &shouldStop, check)
			if err != nil {
				shouldStop.Store(true)
				report(errs, err)
			}
		})
	}

	group.Wait()

	select {
	case err := <-errs:
		t.Fatal(err)
	default:
	}
}

// report keeps err when errs has room, and drops it otherwise.
func report(errs chan<- error, err error) {
	select {
	case errs <- err:
	default:
	}
}

// runWorker calls check for each iteration of one worker, until check
// fails or another worker failed.
func runWorker(
	worker int,
	shouldStop *atomic.Bool,
	check func(worker int, iteration int) error,
) error {
	for iteration := range raceIterations {
		if shouldStop.Load() {
			return nil
		}

		err := check(worker, iteration)
		if err != nil {
			return err
		}
	}

	return nil
}
