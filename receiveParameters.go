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

// ReceiveParameters defines options for buffered receive operations.
// The caller must not modify it until Receive or ReceiveContext returns.
// SynchronousMediaBase supports byte slices and UTF-8 strings; other media may
// support additional ReplyType values.
type ReceiveParameters struct {
	// Peek returns bytes from the buffer without consuming them.
	Peek bool

	// EOP is the end-of-packet marker to wait for.
	// It can be, for example, a single byte, a string, or a byte slice.
	// A byte slice is one pattern; []any contains alternative patterns.
	// SynchronousMediaBase chooses the earliest valid end, including the marker.
	EOP any

	// Count is the number of bytes to read without EOP, or the minimum packet
	// length including EOP. It is reset to zero when reply data is returned.
	Count int

	// WaitTime is the maximum wait time in milliseconds.
	// A value of -1 means infinite wait.
	// Zero polls. Time spent queued behind another reader counts toward the wait.
	WaitTime int

	// AllData returns all unread bytes when conditions are met. On timeout,
	// an active reader may return partial data with a false result.
	// Cancellation and lifecycle invalidation never return partial data.
	AllData bool

	// Reply contains accumulated received data. New packets append to it.
	// Peek appends a copy without consuming the corresponding unread bytes.
	Reply any

	// ReplyType is the expected reply data type.
	// Supported types are string, []byte, uint8, rune, int16, int32, int64,
	// uint16, uint32, and uint64. If ReplyType is DataTypeUnknown, the type
	// is inferred from Reply.
	// SynchronousMediaBase accepts only DataTypeBytes and DataTypeString,
	// and defaults to bytes when both ReplyType and Reply are unset.
	ReplyType DataType
}

// NewReceiveParameters returns a new ReceiveParameters initialized with
// defaults for synchronous reads.
//
// Default values are Peek=false and WaitTime=-1 (infinite wait).
func NewReceiveParameters[T any]() *ReceiveParameters {
	ret := &ReceiveParameters{
		Peek:     false,
		WaitTime: -1,
	}
	ret.ReplyType = TypeOf[T]()
	return ret
}
