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

// Package pool runs tasks on caller-owned executors and exposes typed results
// through futures. NewFixed starts a bounded set of workers. By default a
// submission waits for a worker to accept it. WithQueueSize adds buffering
// and WithRejectPolicy selects how to handle a full queue.
//
// Use Executor.Execute for a Runnable or Submit for an Executable that
// produces a value. Keep a Promise with its producer and share its Future
// with readers. Canceling an Await context releases only that waiter.
//
// Observers run synchronously. ThenApply, ThenCompose and Exceptionally
// submit work to the supplied executor from an observer. Give continuations
// room to enter the queue or use RejectPolicyReject when a submitting worker
// could otherwise block its own progress.
//
// The owner calls Shutdown to stop admission and drain accepted work.
// A shutdown deadline bounds the wait. Running tasks observe their own
// request contexts, and later Shutdown calls can wait for the same drain.
package pool
