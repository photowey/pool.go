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

package core

import "context"

// Runnable is the unit an executor can run without knowing its result type.
type Runnable interface {
	Run(ctx context.Context)
}

// QueuedCancelable lets a task release resources or cancel a promised result
// when its context expires before execution. In that case Fixed skips Run.
type QueuedCancelable interface {
	CancelQueued(cause error)
}

// RunnableFunc adapts a context-aware function to Runnable.
type RunnableFunc func(ctx context.Context)

var (
	_ Runnable = RunnableFunc(nil)
	_ Runnable = Noop{}
)

// Run calls fn if present.
func (fn RunnableFunc) Run(ctx context.Context) {
	if fn != nil {
		fn(ctx)
	}
}

// Noop satisfies Runnable without performing work.
type Noop struct{}

// Run returns immediately.
func (Noop) Run(context.Context) {}
