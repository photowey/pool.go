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

package async

import (
	"context"
	"fmt"

	"github.com/photowey/pool.go/internal/core"
	"github.com/photowey/pool.go/internal/future"
)

// Submit submits a typed task to an executor and returns its typed future.
func Submit[T any](
	ctx context.Context,
	exec core.Executor,
	work core.Executable[T],
	opts ...SubmitOption,
) (future.Future[T], error) {
	task := typedRunnableTask[T]{
		work:    work,
		promise: future.NewPromise[T](),
	}
	if err := task.submit(ctx, exec, opts); err != nil {
		return nil, err
	}
	return task.promise.Future(), nil
}

type typedRunnableTask[T any] struct {
	work    core.Executable[T]
	promise future.Promise[T]
}

var (
	_ core.Runnable         = typedRunnableTask[any]{}
	_ core.QueuedCancelable = typedRunnableTask[any]{}
)

// A continuation already owns its child promise when its parent completes.
// Submit that promise directly so both paths use the same cancellation hook.
func (t typedRunnableTask[T]) submit(ctx context.Context, exec core.Executor, opts []SubmitOption) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if exec == nil {
		return fmt.Errorf("%w: executor is nil", core.ErrInvalid)
	}
	if t.work == nil {
		return fmt.Errorf("%w: task is nil", core.ErrInvalid)
	}

	config := SubmitConfig{}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(&config); err != nil {
			return fmt.Errorf("applying submit option: %w", err)
		}
	}

	return exec.Execute(core.ExecuteRequest{
		Context: ctx,
		Task:    t,
		Name:    config.Name,
	})
}

func (t typedRunnableTask[T]) CancelQueued(cause error) {
	t.promise.Cancel(cause)
}

func (t typedRunnableTask[T]) Run(ctx context.Context) {
	value, err := t.execute(ctx)
	if err != nil {
		t.promise.Fail(err)
		return
	}

	t.promise.Complete(value)
}

// Only a panic from the work itself can fail the promise. Observer panics
// happen after publication and belong to the executor's panic handler.
func (t typedRunnableTask[T]) execute(ctx context.Context) (value T, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("executor: task panic: %v", recovered)
		}
	}()
	return t.work.Execute(ctx)
}
