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

package pool

import (
	"context"

	internalasync "github.com/photowey/pool.go/internal/async"
)

// Submit returns an admission error directly. After acceptance, the future
// reports the task's value, error, recovered panic or queued cancellation.
func Submit[T any](
	ctx context.Context,
	exec Executor,
	work Executable[T],
	opts ...SubmitOption,
) (Future[T], error) {
	return internalasync.Submit(ctx, exec, work, opts...)
}

// ThenApply submits work to exec after parent succeeds. A nil parent returns
// ErrInvalid. Later admission failures complete the returned future with an error.
func ThenApply[T, R any](
	ctx context.Context,
	exec Executor,
	parent Future[T],
	work ApplyTask[T, R],
	opts ...SubmitOption,
) (Future[R], error) {
	return internalasync.ThenApply(ctx, exec, parent, work, opts...)
}

// ThenCompose submits work after parent succeeds and forwards the result of
// the returned future. A worker is free to run other tasks while it is pending.
func ThenCompose[T, R any](
	ctx context.Context,
	exec Executor,
	parent Future[T],
	work ComposeTask[T, R],
	opts ...SubmitOption,
) (Future[R], error) {
	return internalasync.ThenCompose(ctx, exec, parent, work, opts...)
}

// Exceptionally passes through a successful value. For a failed or canceled
// parent it submits recovery work to exec with the original cause.
func Exceptionally[T any](
	ctx context.Context,
	exec Executor,
	parent Future[T],
	work RecoverTask[T],
	opts ...SubmitOption,
) (Future[T], error) {
	return internalasync.Exceptionally(ctx, exec, parent, work, opts...)
}
