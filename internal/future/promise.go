// Copyright © 2026-present The Pool.go Authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package future

import "github.com/photowey/pool.go/internal/core"

// Promise owns completion of a Future. Complete, Fail and Cancel race safely.
// Only the call that publishes the result returns true.
type Promise[T any] interface {
	Future() Future[T]
	Complete(value T) bool
	Fail(err error) bool
	Cancel(cause error) bool
}

type promise[T any] struct {
	state *futureState[T]
}

var _ Promise[any] = (*promise[any])(nil)

// NewPromise creates an incomplete promise.
func NewPromise[T any]() Promise[T] {
	return &promise[T]{
		state: newFutureState[T](),
	}
}

// Completed creates a future that already completed successfully.
func Completed[T any](value T) Future[T] {
	promise := NewPromise[T]()
	promise.Complete(value)

	return promise.Future()
}

// Failed creates a future that already completed with err.
func Failed[T any](err error) Future[T] {
	promise := NewPromise[T]()
	promise.Fail(err)

	return promise.Future()
}

// Canceled creates a future that already completed as canceled.
func Canceled[T any](cause error) Future[T] {
	promise := NewPromise[T]()
	promise.Cancel(cause)

	return promise.Future()
}

// Future returns the read-only future view.
func (p *promise[T]) Future() Future[T] {
	return promiseFuture[T]{
		state: p.state,
	}
}

// Complete completes the promise with a value.
func (p *promise[T]) Complete(value T) bool {
	return p.complete(Result[T]{
		Value: value,
	})
}

// Fail completes the promise with an error.
func (p *promise[T]) Fail(err error) bool {
	if err == nil {
		err = core.ErrInvalid
	}

	return p.complete(Result[T]{
		Err: err,
	})
}

// Cancel completes the promise as canceled.
func (p *promise[T]) Cancel(cause error) bool {
	if cause == nil {
		cause = core.ErrCanceled
	}

	return p.complete(Result[T]{
		Err:      cause,
		Canceled: true,
	})
}

func (p *promise[T]) complete(result Result[T]) bool {
	p.state.mu.Lock()
	if p.state.completed {
		p.state.mu.Unlock()
		return false
	}
	p.state.completed = true
	p.state.result = result
	// Detach the registry before unlocking. Concurrent unsubscribe calls
	// can only reach the new, nil registry.
	observers := p.state.observers
	p.state.observers = nil
	close(p.state.done)
	p.state.mu.Unlock()

	// Other observers may own dependent promises. Deliver every notification
	// before propagating the first panic to the completing goroutine.
	var firstPanic any
	for _, observer := range observers {
		if recovered := notifyObserver(observer, result); recovered != nil && firstPanic == nil {
			firstPanic = recovered
		}
	}
	if firstPanic != nil {
		panic(firstPanic)
	}

	return true
}

func notifyObserver[T any](observer Observer[T], result Result[T]) (recovered any) {
	defer func() {
		recovered = recover()
	}()
	observer.OnFutureComplete(result)
	return nil
}
