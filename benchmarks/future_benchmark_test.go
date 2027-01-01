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

package benchmarks

import (
	"context"
	"testing"

	"github.com/photowey/pool.go/pkg/pool"
)

func BenchmarkFutureAwaitCompleted(b *testing.B) {
	ctx := context.Background()
	completed := pool.Completed(42)

	b.ReportAllocs()
	for b.Loop() {
		value, err := completed.Await(ctx)
		if err != nil || value != 42 {
			b.Fatalf("await = (%d, %v), want (42, nil)", value, err)
		}
	}
}

func BenchmarkPromiseComplete(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		promise := pool.NewPromise[int]()
		if !promise.Complete(42) {
			b.Fatal("first completion failed")
		}
	}
}

func BenchmarkFutureAllOf(b *testing.B) {
	ctx := context.Background()
	first := pool.Completed(1)
	second := pool.Completed(2)

	b.ReportAllocs()
	for b.Loop() {
		if _, err := pool.AllOf(first, second).Await(ctx); err != nil {
			b.Fatalf("await all of: %v", err)
		}
	}
}

func BenchmarkFutureAll(b *testing.B) {
	ctx := context.Background()
	first := pool.Completed(1)
	second := pool.Completed(2)

	b.ReportAllocs()
	for b.Loop() {
		values, err := pool.All(first, second).Await(ctx)
		if err != nil || len(values) != 2 || values[0] != 1 || values[1] != 2 {
			b.Fatalf("await all = (%v, %v), want ([1 2], nil)", values, err)
		}
	}
}
