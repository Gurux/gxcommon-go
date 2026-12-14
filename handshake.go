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
	"fmt"
	"strings"
)

// Handshake selects serial-port flow control. The zero value disables flow control.
type Handshake int

const (
	// HandshakeNone disables flow control.
	HandshakeNone Handshake = iota
	// HandshakeXONXOFF selects software XON/XOFF flow control.
	HandshakeXONXOFF
	// HandshakeRequestToSend selects RTS hardware flow control.
	HandshakeRequestToSend
	// HandshakeRequestToSendXONXOFF combines RTS hardware and software flow control.
	HandshakeRequestToSendXONXOFF
)

// String returns the Java-compatible flow-control name, or empty for an unknown value.
func (h Handshake) String() string {
	switch h {
	case HandshakeNone:
		return "None"
	case HandshakeXONXOFF:
		return "XOnXOff"
	case HandshakeRequestToSend:
		return "RequestToSend"
	case HandshakeRequestToSendXONXOFF:
		return "RequestToSendXOnXOff"
	default:
		return ""
	}
}

// ParseHandshake parses case-insensitive Java flow-control names, including
// XON_XOFF, REQUEST_TO_SEND and REQUEST_TO_SEND_XON_XOFF.
// An unknown name returns an error wrapping ErrUnknownEnum.
func ParseHandshake(value string) (Handshake, error) {
	normalized := strings.ReplaceAll(value, "_", "")
	for _, h := range AllHandshakes() {
		if strings.EqualFold(normalized, h.String()) {
			return h, nil
		}
	}
	return 0, fmt.Errorf("%w: %q", ErrUnknownEnum, value)
}

// AllHandshakes returns all flow-control modes in Java ordinal order.
func AllHandshakes() []Handshake {
	return []Handshake{HandshakeNone, HandshakeXONXOFF, HandshakeRequestToSend, HandshakeRequestToSendXONXOFF}
}
