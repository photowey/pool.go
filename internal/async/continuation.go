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
	"slices"

	"github.com/photowey/pool.go/internal/core"
	"github.com/photowey/pool.go/internal/future"
)

// ThenApply submits work after a successful parent. Admission errors belong
// to the child, since registration may return before the parent completes.
func ThenApply[T, R any](
	ctx context.Context,
	exec core.Executor,
	parent future.Future[T],
	work ApplyTask[T, R],
	opts ...SubmitOption,
) (future.Future[R], error) {
	if parent == nil {
		return nil, fmt.Errorf("%w: parent future is nil", core.ErrInvalid)
	}

	promise := future.NewPromise[R]()
	opts = slices.Clone(opts)
	onSuccess(parent, promise, func(value T) {
		task := core.Func[R](func(ctx context.Context) (R, error) {
			return work.Apply(ctx, value)
		})
		submitContinuation(ctx, exec, task, promise, opts)
	})
	return promise.Future(), nil
}

// ThenCompose submits work after a successful parent, then observes the
// returned future so the worker can be released while that future is pending.
func ThenCompose[T, R any](
	ctx context.Context,
	exec core.Executor,
	parent future.Future[T],
	work ComposeTask[T, R],
	opts ...SubmitOption,
) (future.Future[R], error) {
	compose := ApplyTaskFunc[T, future.Future[R]](func(ctx context.Context, value T) (future.Future[R], error) {
		return work.Compose(ctx, value)
	})
	nested, err := ThenApply(ctx, exec, parent, compose, opts...)
	if err != nil {
		return nil, err
	}

	promise := future.NewPromise[R]()
	onSuccess(nested, promise, func(inner future.Future[R]) {
		if inner == nil {
			promise.Fail(fmt.Errorf("%w: future is nil", core.ErrInvalid))
			return
		}
		onSuccess(inner, promise, func(value R) {
			promise.Complete(value)
		})
	})
	return promise.Future(), nil
}

// Exceptionally passes successful values through and submits recovery work
// for both failed and canceled parents.
func Exceptionally[T any](
	ctx context.Context,
	exec core.Executor,
	parent future.Future[T],
	work RecoverTask[T],
	opts ...SubmitOption,
) (future.Future[T], error) {
	if parent == nil {
		return nil, fmt.Errorf("%w: parent future is nil", core.ErrInvalid)
	}

	promise := future.NewPromise[T]()
	opts = slices.Clone(opts)
	parent.Observe(future.ObserverFunc[T](func(result future.Result[T]) {
		if result.OK() {
			promise.Complete(result.Value)
			return
		}
		cause := future.ResultError(result)
		task := core.Func[T](func(ctx context.Context) (T, error) {
			return work.Recover(ctx, cause)
		})
		submitContinuation(ctx, exec, task, promise, opts)
	}))
	return promise.Future(), nil
}

type successHandler[T any] = func(value T)

// onSuccess forwards failures directly, including cancellation with a custom cause.
func onSuccess[T, R any](
	parent future.Future[T],
	child future.Promise[R],
	handle successHandler[T],
) {
	parent.Observe(future.ObserverFunc[T](func(result future.Result[T]) {
		switch {
		case result.Canceled:
			child.Cancel(future.ResultError(result))
		case result.Err != nil:
			child.Fail(result.Err)
		default:
			handle(result.Value)
		}
	}))
}

func submitContinuation[T any](
	ctx context.Context,
	exec core.Executor,
	work core.Executable[T],
	promise future.Promise[T],
	opts []SubmitOption,
) {
	task := typedRunnableTask[T]{
		work:    work,
		promise: promise,
	}
	if err := task.submit(ctx, exec, opts); err != nil {
		promise.Fail(err)
	}
}
