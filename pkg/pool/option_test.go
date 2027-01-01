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
	"sync"
	"testing"

	"github.com/photowey/pool.go/pkg/pool"
)

func TestNameOptionsSupportConcurrentReuse(t *testing.T) {
	executorName := pool.WithName(" orders ")
	taskName := pool.WithTaskName(" receipt ")
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			var config pool.Config
			if err := executorName(&config); err != nil || config.Name != "orders" {
				t.Errorf("executor name = %q, err = %v", config.Name, err)
			}
			var submit pool.SubmitConfig
			if err := taskName(&submit); err != nil || submit.Name != "receipt" {
				t.Errorf("task name = %q, err = %v", submit.Name, err)
			}
		})
	}
	wg.Wait()
}
