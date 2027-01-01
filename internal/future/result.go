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

// Result is the immutable completion value of a future.
type Result[T any] struct {
	Value    T
	Err      error
	Canceled bool
}

// OK reports whether the result completed successfully.
func (r Result[T]) OK() bool {
	return r.Err == nil && !r.Canceled
}

// ResultError supplies a cause when a custom future reports cancellation
// through the flag alone. A caller-supplied cause always takes precedence.
func ResultError[T any](result Result[T]) error {
	if result.Canceled && result.Err == nil {
		return core.ErrCanceled
	}
	return result.Err
}

func (r Result[T]) untyped() Result[any] {
	return Result[any]{
		Value:    r.Value,
		Err:      r.Err,
		Canceled: r.Canceled,
	}
}
