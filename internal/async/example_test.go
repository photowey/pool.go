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

package async_test

import (
	"context"
	"fmt"

	"github.com/photowey/pool.go/internal/async"
	"github.com/photowey/pool.go/internal/fixed"
	"github.com/photowey/pool.go/internal/future"
)

func ExampleThenApply() {
	ctx := context.Background()
	exec, err := fixed.NewFixed(1)
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := exec.Shutdown(ctx); err != nil {
			panic(err)
		}
	}()

	price := future.NewPromise[int]()
	double := async.ApplyTaskFunc[int, int](func(_ context.Context, cents int) (int, error) {
		return 2 * cents, nil
	})
	total, err := async.ThenApply(ctx, exec, price.Future(), double)
	if err != nil {
		panic(err)
	}
	price.Complete(125)
	value, err := total.Await(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println(value)
	// Output: 250
}
