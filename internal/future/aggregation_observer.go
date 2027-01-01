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

import (
	"errors"
	"fmt"
	"sync"

	"github.com/photowey/pool.go/internal/core"
)

// An aggregate owns one countdown. Only the observer that reaches zero may
// publish a result. Publication invokes user code, so it must happen unlocked.
type aggregate[T any] struct {
	promise Promise[T]

	mu        sync.Mutex
	remaining int
	joined    error
	canceled  bool
}

func newAggregate[T any, F View](inputs []F) *aggregate[T] {
	group := &aggregate[T]{
		promise:   NewPromise[T](),
		remaining: len(inputs),
	}
	// Validate before registering observers, which can fire synchronously.
	for _, input := range inputs {
		if any(input) == nil {
			group.joined = errors.Join(group.joined, fmt.Errorf("%w: future is nil", core.ErrInvalid))
			group.remaining--
		}
	}
	if len(inputs) == 0 {
		group.promise.Fail(fmt.Errorf("%w: no futures", core.ErrInvalid))
	} else if group.remaining == 0 {
		group.promise.Fail(group.joined)
	}
	return group
}

func (g *aggregate[T]) finishAll(value T, err error, canceled bool) {
	g.mu.Lock()
	if err != nil {
		g.joined = errors.Join(g.joined, err)
	}
	g.canceled = g.canceled || canceled
	g.remaining--
	last := g.remaining == 0
	g.mu.Unlock()

	if !last {
		return
	}
	switch {
	case g.canceled:
		g.promise.Cancel(g.joined)
	case g.joined != nil:
		g.promise.Fail(g.joined)
	default:
		g.promise.Complete(value)
	}
}

func (g *aggregate[T]) firstSuccess(result Result[T]) {
	g.mu.Lock()
	if g.remaining == 0 {
		g.mu.Unlock()
		return
	}
	if result.OK() {
		g.remaining = 0
		g.joined = nil
		g.mu.Unlock()
		g.promise.Complete(result.Value)
		return
	}

	g.joined = errors.Join(g.joined, ResultError(result))
	g.canceled = g.canceled || result.Canceled
	g.remaining--
	last := g.remaining == 0
	g.mu.Unlock()

	if !last {
		return
	}
	if g.canceled || errors.Is(g.joined, core.ErrCanceled) {
		g.promise.Cancel(g.joined)
		return
	}
	g.promise.Fail(g.joined)
}
