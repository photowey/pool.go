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

// Package async adapts typed work to the executor's Runnable contract.
// Submit reports admission failures to its caller. After acceptance, the
// runnable resolves its promise on return, panic or cancellation in the queue.
//
// A continuation registers an observer on its parent. The observer submits
// work to the caller's executor and forwards any admission failure to the
// child promise. Queue policy therefore applies on the completing goroutine.
package async
