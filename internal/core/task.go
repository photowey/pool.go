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

import (
	"context"
	"fmt"
)

// Executable returns either a value or an error for a typed submission.
// Once execution starts the task owns cooperation with context cancellation.
type Executable[T any] interface {
	Execute(ctx context.Context) (T, error)
}

// Func adapts a context-aware function to Executable.
type Func[T any] func(ctx context.Context) (T, error)

var _ Executable[any] = Func[any](nil)

// Execute invokes fn or returns an error wrapping ErrInvalid for a nil function.
func (fn Func[T]) Execute(ctx context.Context) (T, error) {
	if fn == nil {
		var zero T

		return zero, fmt.Errorf("%w: task func is nil", ErrInvalid)
	}

	return fn(ctx)
}
