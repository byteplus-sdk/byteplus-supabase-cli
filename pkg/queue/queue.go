// Copyright (c) 2026 BytePlus Pte. Ltd.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// SPDX-License-Identifier: MIT

package queue

import (
	"sync"

	"github.com/go-errors/errors"
)

// JobQueue implements a background job processor using a single channel and wait group.
//
// The channel is initialised with a maximum number of concurrent workers. Adding a new job
// consumes a worker from the channel. After finishing a job, the worker is added back to
// the channel. When all workers are consumed, adding new job will block.
//
// Example usage:
//
//	jq := NewJobQueue(5)
//	err := jq.Put(func() error {
//		return nil
//	})
//	errors.Join(err, jq.Collect())
type JobQueue struct {
	wg    sync.WaitGroup
	errCh chan error
}

func NewJobQueue(maxConcurrency uint) *JobQueue {
	q := &JobQueue{
		errCh: make(chan error, maxConcurrency),
	}
	for i := 0; i < cap(q.errCh); i++ {
		q.errCh <- nil
	}
	return q
}

// Put runs a job in the background, returning any error from the previous job.
func (q *JobQueue) Put(job func() error) error {
	err := <-q.errCh
	q.wg.Add(1)
	go func() {
		defer q.wg.Done()
		q.errCh <- job()
	}()
	return err
}

// Collect waits for all jobs to finish, returning any errors.
func (q *JobQueue) Collect() error {
	q.wg.Wait()
	var err []error
	for i := 0; i < cap(q.errCh); i++ {
		err = append(err, <-q.errCh)
		q.errCh <- nil
	}
	return errors.Join(err...)
}
