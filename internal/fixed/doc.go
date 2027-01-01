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

// Package fixed implements a bounded executor over a single request queue.
// Each worker checks the request context before invoking the task. A request
// canceled in the queue can release its resources through QueuedCancelable.
//
// Shutdown wakes blocked submitters before closing the queue. Workers drain
// accepted requests and notify all waiters when the last worker exits.
// Hook calls run synchronously outside the queue lock. A worker callback
// must avoid waiting for its own executor to drain.
package fixed
