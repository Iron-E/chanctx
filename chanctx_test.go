package chanctx_test

import (
	"context"
	"errors"
	"math/rand"
	"reflect"
	"testing"

	"github.com/Iron-E/chanctx"
)

func TestReceive(t *testing.T) {
	t.Parallel()

	t.Run("succeeds", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		ch := make(chan int, 1)

		expected := rand.Int()
		ch <- expected

		got, err := chanctx.Receive(ctx, ch)
		if err != nil {
			t.Errorf("Expected no error, but got: %#v\n", err)
		}

		if got != expected {
			t.Errorf("Expected %d, got %d\n", expected, got)
		}
	})

	t.Run("errors-when-closed", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		ch := make(chan int)
		close(ch)

		expected := chanctx.ErrChanClosed

		got, err := chanctx.Receive(ctx, ch)
		if !errors.Is(err, expected) {
			t.Errorf("Expected err=%#v, but got=%#v err=%#v\n", expected, got, err)
		}
	})

	t.Run("errors-when-cancelled", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		ch := make(chan int)

		expected := chanctx.ErrContextCanceled

		got, err := chanctx.Receive(ctx, ch)
		if !errors.Is(err, expected) {
			t.Errorf("Expected err=%#v, but got=%#v err=%#v\n", expected, got, err)
		}

		expected = ctx.Err()
		if !errors.Is(err, expected) {
			t.Errorf("Expected err=%#v, but got=%#v err=%#v\n", expected, got, err)
		}
	})
}

func TestSend(t *testing.T) {
	t.Parallel()

	t.Run("succeeds", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		ch := make(chan int, 1)

		expected := rand.Int()

		if err := chanctx.Send(ctx, ch, expected); err != nil {
			t.Errorf("Expected no error, but got: %#v\n", err)
		}

		if got := <-ch; got != expected {
			t.Errorf("Expected %d, got %d\n", expected, got)
		}
	})

	t.Run("panics-when-closed", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		ch := make(chan int)
		close(ch)

		sent := rand.Int()
		var got int
		var err error

		defer func() {
			if r := recover(); r == nil {
				t.Errorf("Did not panic with sent=%#v; got=%#v, err=%#v\n", sent, got, err)
			}
		}()

		err = chanctx.Send(ctx, ch, sent) // should panic
		got = <-ch
	})

	t.Run("errors-when-cancelled", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		ch := make(chan int)
		sent := rand.Int()

		expected := chanctx.ErrContextCanceled

		err := chanctx.Send(ctx, ch, sent)
		if !errors.Is(err, expected) {
			t.Errorf("Expected err=%#v with sent=%#v, but err=%#v\n", expected, sent, err)
		}

		expected = ctx.Err()
		if !errors.Is(err, expected) {
			t.Errorf("Expected err=%#v with sent=%#v, but err=%#v\n", expected, sent, err)
		}
	})
}

func TestIterReceive(t *testing.T) {
	t.Parallel()

	t.Run("break-no-panic", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		ch := make(chan int, 1)
		ch <- rand.Int()

		for val := range chanctx.IterReceive(ctx, ch) {
			t.Logf("got %d\n", val)
			break
		}
	})

	t.Run("stops-when-closed", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()

		ch := make(chan int, 5)

		expected := randomArr()
		for _, val := range expected {
			ch <- val
		}

		close(ch)

		i := 0
		var got [5]int
		for val := range chanctx.IterReceive(ctx, ch) {
			got[i] = val
			i++
		}

		if !reflect.DeepEqual(expected, got) {
			t.Errorf("Expected %#v, got %#v\n", expected, got)
		}
	})

	t.Run("stops-when-cancelled", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(context.Background())

		expected := randomArr()
		expectedReps := rand.Intn(5)

		ch := make(chan int)
		go func() {
			for rep := range expectedReps {
				ch <- expected[rep]
			}

			cancel()
		}()

		i := 0
		for val := range chanctx.IterReceive(ctx, ch) {
			if val != expected[i] {
				t.Errorf("expected[i]=%#v, got %#v\n", expected[i], val)
			}

			i++
		}

		if i != expectedReps {
			t.Errorf("Expected %d values got %d values\n", expectedReps, i)
		}
	})
}

func randomArr() (expected [5]int) {
	for i := range expected {
		expected[i] = rand.Int()
	}

	return expected
}
