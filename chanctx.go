// chanctx - utils for safely doing chan operations that respect [context.Context].
// Copyright (C) 2026 Iron-E
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated
// documentation files (the "Software"), to deal in the Software without restriction, including without limitation the
// rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to
// permit persons to whom the Software is furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all copies or substantial portions of
// the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO
// THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT,
// TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// Utils for safely doing chan operations that respect [context.Context].
//
// Use [Send] or [Receive] to send/receive on a channel, or [IterReceive] to range over a channel.
package chanctx

import (
	"context"
	"errors"
	"iter"
)

var (
	ErrContextCanceled = errors.New("context canceled")
	ErrChanClosed      = errors.New("channel closed")
)

// Retrieve a value from the channel if there is one ready.
func TryReceive[T any](ch <-chan T) (val T, ok bool) {
	select {
	case val, ok := <-ch:
		return val, ok
	default:
		var zero T
		return zero, false
	}
}

// Try to receive a value from a channel.
//
// Returns one of the following:
//
//   - val, nil: if the value was received
//   - *new(T), [ErrContextCanceled]: if the context is canceled
//   - *new(T), [ErrChanClosed]: if there are no more values, and the channel is closed
//
// In the case of [ErrContextCanceled], the original ctx.Err() is preserved via [errors.Join].
// Use [errors.Is] to detect it if necessary.
func Receive[T any](ctx context.Context, ch <-chan T) (val T, err error) {
	if err := ctx.Err(); err != nil {
		return val, errors.Join(ErrContextCanceled, err)
	}

	select {
	case <-ctx.Done():
		return val, errors.Join(ErrContextCanceled, ctx.Err())
	case val, ok := <-ch:
		if !ok {
			err = ErrChanClosed
		}

		return val, err
	}
}

// Try to send a value over a channel. Returns [ErrContextCanceled] if the context is cancelled.
//
// In the case of [ErrContextCanceled], the original ctx.Err() is preserved via [errors.Join].
// Use [errors.Is] to detect it if necessary.
func Send[T any](ctx context.Context, ch chan<- T, val T) error {
	if err := ctx.Err(); err != nil {
		return errors.Join(ErrContextCanceled, err)
	}

	select {
	case <-ctx.Done():
		return errors.Join(ErrContextCanceled, ctx.Err())
	case ch <- val:
		return nil
	}
}

// Yields all values received from a channel, and stops when either the context is cancelled, or the channel is
// empty and closed.
//
// It is a safer alternative to:
//
//	for val := range ch { /* ... */ }
//
// For context-sensitive operations.
func IterReceive[T any](ctx context.Context, ch <-chan T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for {
			val, err := Receive(ctx, ch)
			if err != nil || !yield(val) {
				return
			}
		}
	}
}
