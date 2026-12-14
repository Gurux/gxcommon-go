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
	"encoding/hex"
	"fmt"
	"strings"
)

// ReceiveEventArgs encapsulates data received from a media source.
// It carries the raw payload and optional sender-specific metadata.
type ReceiveEventArgs struct {
	// data is the raw payload received from the device.
	data []byte

	// senderInfo holds media-dependent metadata about the sender
	// (e.g., the remote address for TCP).
	senderInfo string
}

// NewReceiveEventArgs creates a ReceiveEventArgs with the given payload and
// sender information.
func NewReceiveEventArgs(data []byte, senderInfo string) *ReceiveEventArgs {
	return &ReceiveEventArgs{data: data, senderInfo: senderInfo}
}

// Data returns the received payload.
func (e *ReceiveEventArgs) Data() []byte {
	return e.data
}

// SenderInfo returns metadata about the sender endpoint.
func (e *ReceiveEventArgs) SenderInfo() string {
	return e.senderInfo
}

// SetData replaces the received payload without copying it.
// Callers must coordinate mutation and access when sharing an event.
func (e *ReceiveEventArgs) SetData(data []byte) {
	e.data = data
}

// SetSenderInfo replaces the media-specific sender metadata.
func (e *ReceiveEventArgs) SetSenderInfo(value string) {
	e.senderInfo = value
}

// String returns a tab-separated string with sender info and payload.
func (e *ReceiveEventArgs) String() string {
	str, _ := ToString(e.data)
	return fmt.Sprintf("%s\t%s", e.senderInfo, str)
}

// ToHex converts a byte slice to an uppercase, space-separated hex string.
func ToHex(value []byte) string {
	if len(value) == 0 {
		return ""
	}
	out := make([]byte, len(value)*3-1)
	hex.Encode(out[0:2], value[0:1])
	for i := 1; i < len(value); i++ {
		out[i*3-1] = ' '
		hex.Encode(out[i*3:i*3+2], value[i:i+1])
	}
	return strings.ToUpper(string(out))
}
