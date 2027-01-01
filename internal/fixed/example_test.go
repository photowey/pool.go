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

package fixed_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/photowey/pool.go/internal/core"
	"github.com/photowey/pool.go/internal/fixed"
)

func ExampleNewFixed() {
	exec, err := fixed.NewFixed(1, core.WithQueueSize(1))
	if err != nil {
		panic(err)
	}

	var processed int
	request := core.ExecuteRequest{
		Task: core.RunnableFunc(func(context.Context) {
			processed++
		}),
	}
	if err := exec.Execute(request); err != nil {
		panic(err)
	}
	if err := exec.Shutdown(context.Background()); err != nil {
		panic(err)
	}
	fmt.Println(processed)
	fmt.Println(errors.Is(exec.Execute(request), core.ErrClosed))
	// Output:
	// 1
	// true
}
