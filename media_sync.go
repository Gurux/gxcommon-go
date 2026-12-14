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
	"sync"
	"sync/atomic"
)

// MediaSync counts explicit buffered-receive scopes. Its zero value is ready
// for use. It is concurrency-safe but does not serialize request/reply exchanges;
// applications sharing a protocol connection must serialize those themselves.
// Do not copy a MediaSync after first use.
type MediaSync struct{ count atomic.Int64 }

// SynchronousScope keeps buffering enabled until Close. It can be closed from
// any goroutine; repeated Close calls release the scope only once.
// Unlike Java MediaSync, scope release never depends on garbage collection.
type SynchronousScope struct {
	once  sync.Once
	owner *MediaSync
}

// BeginSynchronous enters buffered-receive mode. Call before sending a request
// and defer the returned scope's Close until the request/reply exchange is done.
func (m *MediaSync) BeginSynchronous() *SynchronousScope {
	m.count.Add(1)
	return &SynchronousScope{owner: m}
}

// Count returns the number of currently retained scopes.
func (m *MediaSync) Count() int64 { return m.count.Load() }

// IsSynchronous reports whether any buffered-receive scope is active.
func (m *MediaSync) IsSynchronous() bool { return m.Count() != 0 }

// Close releases this scope once. A zero-value scope closes safely.
// It always returns nil and implements io.Closer.
func (s *SynchronousScope) Close() error {
	s.once.Do(func() {
		if s.owner != nil {
			s.owner.count.Add(-1)
		}
	})
	return nil
}
