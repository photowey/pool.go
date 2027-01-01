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

package future_test

import (
	"fmt"

	"github.com/photowey/pool.go/internal/future"
)

func ExampleAll() {
	first := future.NewPromise[string]()
	second := future.NewPromise[string]()
	batch := future.All(first.Future(), second.Future())

	second.Complete("second")
	_, ready := batch.Result()
	fmt.Println(ready)

	first.Complete("first")
	result, ready := batch.Result()
	fmt.Println(ready, result.Value)
	// Output:
	// false
	// true [first second]
}
