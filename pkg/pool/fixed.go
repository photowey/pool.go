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

import "github.com/photowey/pool.go/internal/fixed"

// Fixed runs tasks on a bounded goroutine pool. Shutdown drains accepted work.
// Callers can retry Shutdown after a timeout to wait for the remaining workers.
type Fixed = fixed.Fixed

// NewFixed starts size workers. The default queue is unbuffered and admission
// blocks until a worker accepts, the request is canceled or shutdown starts.
func NewFixed(size int, opts ...Option) (*Fixed, error) {
	return fixed.NewFixed(size, opts...)
}
