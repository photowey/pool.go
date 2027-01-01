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

// AllOf waits for every input, joining failures and cancellation causes.
// An empty set of inputs succeeds immediately.
func AllOf(futures ...View) Future[struct{}] {
	if len(futures) == 0 {
		return Completed(struct{}{})
	}

	group := newAggregate[struct{}](futures)
	observe := ObserverFunc[any](func(result Result[any]) {
		group.finishAll(struct{}{}, ResultError(result), result.Canceled)
	})
	for _, item := range futures {
		if item != nil {
			item.ObserveAny(observe)
		}
	}
	return group.promise.Future()
}

// All collects successful results in input order and waits for every input
// before reporting a joined error.
func All[T any](futures ...Future[T]) Future[[]T] {
	values := make([]T, len(futures))
	if len(futures) == 0 {
		return Completed(values)
	}

	group := newAggregate[[]T](futures)
	for index, item := range futures {
		if item == nil {
			continue
		}
		item.Observe(ObserverFunc[T](func(result Result[T]) {
			// Each registration owns one slot. finishAll publishes the slice
			// after every writer has passed through the group's mutex.
			if result.OK() {
				values[index] = result.Value
			}
			group.finishAll(values, ResultError(result), result.Canceled)
		}))
	}
	return group.promise.Future()
}

// AnyOf returns the first successful value across heterogeneous inputs.
func AnyOf(futures ...View) Future[any] {
	group := newAggregate[any](futures)
	observe := ObserverFunc[any](group.firstSuccess)
	for _, item := range futures {
		if item != nil {
			item.ObserveAny(observe)
		}
	}
	return group.promise.Future()
}

// Any returns the first successful value or the joined errors if none succeed.
func Any[T any](futures ...Future[T]) Future[T] {
	group := newAggregate[T](futures)
	observe := ObserverFunc[T](group.firstSuccess)
	for _, item := range futures {
		if item != nil {
			item.Observe(observe)
		}
	}
	return group.promise.Future()
}
