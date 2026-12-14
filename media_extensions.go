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

import "context"

// ContextMedia optionally extends IGXMedia with cancelable operations, the Go
// counterpart of Java IGXAsyncMedia. Calls run synchronously in the caller's
// goroutine; applications can use owned goroutines when asynchronous execution
// is needed. Existing IGXMedia implementations need not implement this interface.
//
// Implementations serialize lifecycle changes, make repeated opens/closes safe,
// reject concurrent opens, and close partial resources after a failed open.
// Closing cancels an in-progress open and finishes background connection work.
// State callbacks run outside lifecycle locks: Opening then Open on success,
// Closing then Closed on shutdown, and Closed after an open failure.
type ContextMedia interface {
	IGXMedia
	// OpenContext opens the connection and connects cancellation to actual I/O.
	// Opening an already open connection succeeds without acquiring resources.
	OpenContext(ctx context.Context) error
	// CloseContext closes the connection and waits for resource cleanup.
	// Cancellation may stop waiting but must not interrupt required cleanup.
	// Implementations remain responsible for finishing that cleanup.
	CloseContext(ctx context.Context) error
	// SendContext transmits caller-owned bytes without waiting for a reply.
	// Do not mutate data until return. Cancellation may leave a partial send.
	SendContext(ctx context.Context, data []byte, receiver string) error
	// ReceiveContext receives a buffered packet according to args.
	// Starting on closed media returns ErrConnectionClosed; closing a pending
	// receive returns false. Cancellation preserves unread bytes.
	// Only byte slices and UTF-8 strings are required reply types.
	ReceiveContext(ctx context.Context, args *ReceiveParameters) (bool, error)
	// BeginSynchronous enables buffering before a send and through the complete
	// request/reply exchange. Close the returned scope explicitly.
	BeginSynchronous() *SynchronousScope
}

// MediaTiming optionally exposes the delayed/unsolicited-message settings of
// Java IGXMedia2 without enlarging the shared IGXMedia interface.
type MediaTiming interface {
	IGXMedia
	// ReceiveDelay returns the delay in milliseconds before handling received data.
	ReceiveDelay() int
	// SetReceiveDelay changes the delay before handling received data.
	SetReceiveDelay(milliseconds int)
	// AsyncWaitTime returns the unsolicited-message wait time in milliseconds.
	AsyncWaitTime() int
	// SetAsyncWaitTime changes the unsolicited-message wait time.
	SetAsyncWaitTime(milliseconds int)
	// AsyncWaitHandle returns an implementation-specific wait handle, or nil.
	// The media owns its lifecycle; callers must not close it.
	AsyncWaitHandle() any
}

// ConfigurableMedia optionally exposes Java's configurable-settings bitmask.
// Concrete media define individual bits; -1 conventionally enables all settings.
type ConfigurableMedia interface {
	IGXMedia
	// ConfigurableSettings returns the media-specific settings mask.
	ConfigurableSettings() int
	// SetConfigurableSettings changes the available settings mask.
	SetConfigurableSettings(mask int)
}

// MediaListener receives data, errors, state, trace and property notifications.
// Concrete media choose callback goroutines and invoke listeners outside their
// internal locks. A listener must synchronize its own state when callbacks may overlap.
type MediaListener interface {
	// OnError handles a transport failure from sender.
	OnError(sender IGXMedia, err error)
	// OnReceived handles asynchronous received data.
	OnReceived(sender IGXMedia, args *ReceiveEventArgs)
	// OnMediaStateChange handles a lifecycle transition. Pointer arguments allow
	// listeners to reject an event through SetAccepted, as in Java.
	OnMediaStateChange(sender IGXMedia, args *MediaStateEventArgs)
	// OnTrace handles a diagnostic event.
	OnTrace(sender IGXMedia, args *TraceEventArgs)
	// OnPropertyChanged handles a changed media setting.
	OnPropertyChanged(sender IGXMedia, args *PropertyChangedEventArgs)
}

// ObservableMedia optionally supports multiple Java-style media listeners.
// The existing single-callback setter API on IGXMedia remains unchanged.
type ObservableMedia interface {
	IGXMedia
	// AddListener registers a listener. Implementations define duplicate handling.
	AddListener(listener MediaListener)
	// RemoveListener removes a registered listener safely during notification.
	RemoveListener(listener MediaListener)
}
