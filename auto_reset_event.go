// --------------------------------------------------------------------------
// Gurux Ltd
//
// Copyright (c) Gurux Ltd.
//
// This file is part of Gurux Device Framework.
//
// Commit: $Format:%H$
// Date:   $Format:%cI$
//
// This software is available under either of the following licenses:
//
// 1. GNU General Public License, version 2 only (GPL-2.0-only).
//    See the LICENSE file included with this distribution.
//
// 2. A commercial license granted by Gurux Ltd under a separate written
//    agreement. Use under this option requires a valid commercial license
//    and is governed by the terms of that agreement.
//
// If you have not obtained a commercial license from Gurux Ltd,
// use of this software is governed by GPL-2.0-only.
//
// Commercial licensing: https://www.gurux.fi/
//
// SPDX-License-Identifier: GPL-2.0-only OR LicenseRef-Gurux-Commercial
// --------------------------------------------------------------------------

package gxcommon

import (
	"context"
	"sync"
	"time"
)

// AutoResetEvent stores at most one pending signal. A successful wait consumes
// that signal, waking only one waiter. Its zero value is unsignaled.
// All methods are concurrency-safe; do not copy an event after first use.
type AutoResetEvent struct {
	mu     sync.Mutex
	signal chan struct{}
}

// initialize requires mu and makes the zero value ready for use.
func (e *AutoResetEvent) initialize() {
	if e.signal == nil {
		e.signal = make(chan struct{}, 1)
	}
}

// NewAutoResetEvent creates an event with the requested initial signal state.
func NewAutoResetEvent(signaled bool) *AutoResetEvent {
	e := &AutoResetEvent{signal: make(chan struct{}, 1)}
	if signaled {
		e.Set()
	}
	return e
}

// Set retains one signal or releases one waiting goroutine.
// Repeated calls while already signaled coalesce.
func (e *AutoResetEvent) Set() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.initialize()
	select {
	case e.signal <- struct{}{}:
	default:
	}
}

// Reset removes an unconsumed signal.
func (e *AutoResetEvent) Reset() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.initialize()
	select {
	case <-e.signal:
	default:
	}
}

// WaitContext consumes a signal or waits for cancellation or timeout.
// waitTime is milliseconds: zero polls and -1 waits indefinitely, consistently
// with ReceiveParameters (Java's waitOne(0) instead means infinite wait).
// Timeout returns false, nil; cancellation returns ctx.Err; values below -1
// return an error wrapping ErrArgumentOutOfRange.
func (e *AutoResetEvent) WaitContext(ctx context.Context, waitTime int) (bool, error) {
	if waitTime < -1 {
		return false, argumentError(ErrArgumentOutOfRange, msgWaitTime)
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	e.mu.Lock()
	e.initialize()
	signal := e.signal
	e.mu.Unlock()
	// Prefer an already retained signal even for a zero-duration poll.
	select {
	case <-signal:
		return true, nil
	default:
	}
	if waitTime == 0 {
		return false, nil
	}
	var timeout <-chan time.Time
	if waitTime > 0 {
		timer := time.NewTimer(milliseconds(waitTime))
		defer timer.Stop()
		timeout = timer.C
	}
	select {
	case <-signal:
		return true, nil
	case <-ctx.Done():
		return false, ctx.Err()
	case <-timeout:
		return false, nil
	}
}
