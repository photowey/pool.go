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

package pool_test

import (
	"context"
	"fmt"

	"github.com/photowey/pool.go/pkg/pool"
)

func Example() {
	ctx := context.Background()
	exec, err := pool.NewFixed(2, pool.WithQueueSize(4))
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := exec.Shutdown(ctx); err != nil {
			panic(err)
		}
	}()

	items := []int{120, 75, 50}
	sum := pool.Func[int](func(context.Context) (int, error) {
		var total int
		for _, price := range items {
			total += price
		}
		return total, nil
	})
	receipt, err := pool.Submit(ctx, exec, sum, pool.WithTaskName("subtotal"))
	if err != nil {
		panic(err)
	}
	subtotal, err := receipt.Await(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println(subtotal)
	// Output: 245
}
