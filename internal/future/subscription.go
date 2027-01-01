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

// Subscription revokes a pending registration. Completion may already have
// claimed the observer when Unsubscribe runs.
type Subscription interface {
	Unsubscribe() bool
}

type futureSubscription[T any] struct {
	state *futureState[T]
}

var (
	_ Subscription = (*futureSubscription[any])(nil)
	_ Subscription = noopSubscription{}
)

func (s *futureSubscription[T]) Unsubscribe() bool {
	s.state.mu.Lock()
	delete(s.state.observers, s)
	s.state.mu.Unlock()
	return true
}

type noopSubscription struct{}

func (noopSubscription) Unsubscribe() bool {
	return false
}
