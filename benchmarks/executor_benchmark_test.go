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
	"time"

	"github.com/photowey/pool.go/pkg/pool"
)

func BenchmarkExecutorExecuteFixed(b *testing.B) {
	executor := newBenchmarkExecutor(b)
	done := make(chan struct{}, 1)
	request := pool.ExecuteRequest{
		Context: context.Background(),
		Task: pool.RunnableFunc(func(context.Context) {
			done <- struct{}{}
		}),
	}

	b.ReportAllocs()
	for b.Loop() {
		if err := executor.Execute(request); err != nil {
			b.Fatalf("execute: %v", err)
		}
		<-done
	}
}

func BenchmarkExecutorSubmitFixed(b *testing.B) {
	executor := newBenchmarkExecutor(b)
	ctx := context.Background()
	task := pool.Func[int](func(context.Context) (int, error) {
		return 42, nil
	})

	b.ReportAllocs()
	for b.Loop() {
		submitted, err := pool.Submit(ctx, executor, task)
		if err != nil {
			b.Fatalf("submit: %v", err)
		}
		value, err := submitted.Await(ctx)
		if err != nil || value != 42 {
			b.Fatalf("await = (%d, %v), want (42, nil)", value, err)
		}
	}
}

func newBenchmarkExecutor(b *testing.B) *pool.Fixed {
	b.Helper()

	executor, err := pool.NewFixed(2, pool.WithQueueSize(1024))
	if err != nil {
		b.Fatalf("new fixed pool: %v", err)
	}
	b.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := executor.Shutdown(ctx); err != nil {
			b.Errorf("shutdown fixed pool: %v", err)
		}
	})

	return executor
}
