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

package pool_test

import (
	"context"
	"errors"
	"testing"

	"github.com/photowey/pool.go/pkg/pool"
)

func TestContinuationOwnsRegisteredOptions(t *testing.T) {
	parent := pool.NewPromise[int]()
	opts := []pool.SubmitOption{pool.WithTaskName("original")}
	next, err := pool.ThenApply(t.Context(), newTestExecutor(t), parent.Future(), addValueTask{
		delta: 1,
	}, opts...)
	if err != nil {
		t.Fatal(err)
	}

	// The caller can reuse the variadic slice as soon as registration returns.
	opts[0] = pool.WithTaskName("")
	parent.Complete(7)
	if got, err := next.Await(t.Context()); err != nil || got != 8 {
		t.Fatalf("continuation = %d, %v", got, err)
	}
}

func TestContinuationPropagatesFailureAndCancellation(t *testing.T) {
	exec := newTestExecutor(t)
	cause := errors.New("upstream canceled")
	canceled := pool.Canceled[int](cause)
	next, err := pool.ThenApply(t.Context(), exec, canceled, addValueTask{})
	if err != nil {
		t.Fatal(err)
	}
	if result, ok := next.Result(); !ok || !result.Canceled || !errors.Is(result.Err, cause) {
		t.Fatalf("propagated result = %+v, ready = %t", result, ok)
	}

	work := pool.ComposeTaskFunc[int, string](func(context.Context, int) (pool.Future[string], error) {
		return nil, nil
	})
	composed, err := pool.ThenCompose(t.Context(), exec, pool.Completed(1), work)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := composed.Await(t.Context()); !errors.Is(err, pool.ErrInvalid) {
		t.Fatalf("nil nested future error = %v", err)
	}

	if err := exec.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
	rejected, err := pool.ThenApply(t.Context(), exec, pool.Completed(1), addValueTask{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rejected.Await(t.Context()); !errors.Is(err, pool.ErrClosed) {
		t.Fatalf("rejection error = %v", err)
	}
}

func TestThenComposeObservesDeferredInnerFuture(t *testing.T) {
	inner := pool.NewPromise[string]()
	work := pool.ComposeTaskFunc[int, string](func(context.Context, int) (pool.Future[string], error) {
		return inner.Future(), nil
	})
	exec := newTestExecutor(t)
	next, err := pool.ThenCompose(t.Context(), exec, pool.Completed(1), work)
	if err != nil {
		t.Fatal(err)
	}
	if err := exec.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, ok := next.Result(); ok {
		t.Fatal("continuation completed before its inner future")
	}

	inner.Cancel(nil)
	if result, ok := next.Result(); !ok || !result.Canceled || !errors.Is(result.Err, pool.ErrCanceled) {
		t.Fatalf("inner cancellation = %+v, ready = %t", result, ok)
	}
}
