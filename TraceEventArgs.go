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
	"bytes"
	"fmt"
	"time"
)

// TraceEventArgs carries information about a trace event.
// It includes the event timestamp, trace type (direction/category),
// optional payload, and receiver metadata.
type TraceEventArgs struct {
	// timestamp is the time when the event occurred.
	timestamp time.Time

	// traceType tells whether data was sent or received and the trace category.
	traceType TraceTypes

	// data is the received/sent payload (optional).
	data any

	// Receiver is media-dependent metadata about the receiver (optional),
	// e.g., a remote address for TCP.
	Receiver string
}

// Timestamp returns the time when the event occurred.
func (e *TraceEventArgs) Timestamp() time.Time { return e.timestamp }

// Type returns the trace category/direction.
func (e *TraceEventArgs) Type() TraceTypes { return e.traceType }

// Data returns the optional payload associated with the event.
func (e *TraceEventArgs) Data() any { return e.data }

// SetTimestamp replaces the time associated with this event.
// Event mutation requires synchronization when shared between goroutines.
func (e *TraceEventArgs) SetTimestamp(value time.Time) { e.timestamp = value }

// SetType replaces the event category.
func (e *TraceEventArgs) SetType(value TraceTypes) { e.traceType = value }

// SetData replaces the payload reference without copying it.
func (e *TraceEventArgs) SetData(value any) { e.data = value }

// DataToString formats byte payloads as hexadecimal or ASCII.
// ASCII mode replaces every non-ASCII byte with the Unicode replacement
// character, matching Java's US-ASCII decoder. Nil data produces an empty string.
func (e *TraceEventArgs) DataToString(ascii bool) string {
	if e.data == nil {
		return ""
	}
	if data, ok := e.data.([]byte); ok {
		if !ascii {
			return ToHex(data)
		}
		text := make([]rune, len(data))
		for i, value := range data {
			if value < 128 {
				text[i] = rune(value)
			} else {
				text[i] = '\uFFFD'
			}
		}
		return string(text)
	}
	return fmt.Sprint(e.data)
}

// NewTraceEventArgs creates a TraceEventArgs with the given trace type,
// optional payload, and receiver metadata. The timestamp is set to time.Now()
// at the moment of construction.
func NewTraceEventArgs(traceType TraceTypes, data any, receiver string) *TraceEventArgs {
	return &TraceEventArgs{
		timestamp: time.Now(),
		traceType: traceType,
		data:      data,
		Receiver:  receiver,
	}
}

// NewTraceEventArgsRange creates a trace event with an owned copy of count bytes
// beginning at index. Invalid source ranges wrap ErrArgumentOutOfRange.
func NewTraceEventArgsRange(traceType TraceType, data []byte, index, count int, receiver string) (*TraceEventArgs, error) {
	if index < 0 || count < 0 || index > len(data) || count > len(data)-index {
		return nil, argumentError(ErrArgumentOutOfRange, msgSourceRange)
	}
	return NewTraceEventArgs(traceType, bytes.Clone(data[index:index+count]), receiver), nil
}

// String returns a tab-separated string with timestamp, trace type, and data.
func (e *TraceEventArgs) String() string {
	str, _ := ToString(e.data)
	return fmt.Sprintf("%s\t%s\t%s", e.timestamp.Format("15:04:05.000"), e.traceType.String(), str)
}
