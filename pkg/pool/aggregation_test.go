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
	"errors"
	"testing"
	"time"

	"github.com/photowey/pool.go/pkg/pool"
)

func TestFirstSuccessPreservesCancellationCauseWhenAllInputsFail(t *testing.T) {
	cause := errors.New("request withdrawn")
	canceled := pool.Canceled[int](cause)
	failure := errors.New("connection closed")
	failed := pool.Failed[int](failure)
	for _, combined := range []pool.View{
		pool.Any(canceled, failed),
		pool.AnyOf(failed, canceled),
	} {
		result, ok := combined.ResultAny()
		if !ok || !result.Canceled || !errors.Is(result.Err, cause) || !errors.Is(result.Err, failure) {
			t.Errorf("aggregate = %+v, ready = %t, want cancellation with both causes", result, ok)
		}
	}
}

func TestAnyObserverCanResolveAnotherInput(t *testing.T) {
	for _, name := range []string{"Any", "AnyOf"} {
		t.Run(name, func(t *testing.T) {
			first := pool.NewPromise[int]()
			second := pool.NewPromise[int]()
			var winner pool.View
			if name == "Any" {
				winner = pool.Any(first.Future(), second.Future())
			} else {
				winner = pool.AnyOf(first.Future(), second.Future())
			}

			returned := make(chan struct{})
			winner.ObserveAny(pool.ObserverFunc[any](func(pool.Result[any]) {
				second.Complete(2)
				close(returned)
			}))
			go first.Complete(1)
			select {
			case <-returned:
			case <-time.After(time.Second):
				t.Fatal("winner callback blocked while completing another input")
			}
			if result, ok := winner.ResultAny(); !ok || result.Value != 1 {
				t.Fatalf("winner = %+v, ready = %t", result, ok)
			}
		})
	}
}

func TestAggregateEmptyAndMixedInputs(t *testing.T) {
	values, err := pool.All[int]().Await(t.Context())
	if err != nil || values == nil || len(values) != 0 {
		t.Fatalf("empty All = %#v, %v", values, err)
	}
	if _, err := pool.AllOf().Await(t.Context()); err != nil {
		t.Fatalf("empty AllOf: %v", err)
	}
	for _, empty := range []pool.View{pool.Any[int](), pool.AnyOf()} {
		if result, ok := empty.ResultAny(); !ok || !errors.Is(result.Err, pool.ErrInvalid) {
			t.Fatalf("empty first-success result = %+v, ready = %t", result, ok)
		}
	}

	cause := errors.New("upstream stopped")
	pending := pool.NewPromise[int]()
	failed := pool.Failed[int](cause)
	canceled := pool.Canceled[int](nil)
	all := pool.All(nil, failed, pending.Future(), canceled)
	allOf := pool.AllOf(nil, failed, pending.Future(), canceled, pool.Completed("ready"))
	anyValue := pool.Any(nil, failed, pending.Future(), canceled)
	anyOf := pool.AnyOf(nil, failed, pending.Future(), canceled)
	for _, aggregate := range []pool.View{all, allOf, anyValue, anyOf} {
		if _, ok := aggregate.ResultAny(); ok {
			t.Fatal("aggregate completed before the last pending input")
		}
	}

	pending.Complete(7)
	for _, aggregate := range []pool.View{all, allOf} {
		result, ok := aggregate.ResultAny()
		if !ok || !result.Canceled || !errors.Is(result.Err, cause) ||
			!errors.Is(result.Err, pool.ErrInvalid) || !errors.Is(result.Err, pool.ErrCanceled) {
			t.Fatalf("joined result = %+v, ready = %t", result, ok)
		}
	}
	for _, aggregate := range []pool.View{anyValue, anyOf} {
		if result, ok := aggregate.ResultAny(); !ok || !result.OK() || result.Value != 7 {
			t.Fatalf("first success = %+v, ready = %t", result, ok)
		}
	}
}
