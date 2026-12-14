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

// StopBits defines stop-bit modes for serial communication.
//
// The zero value is StopBitsNone.
type StopBits int

const (
	// StopBitsNone indicates that no stop bits are used.
	StopBitsNone StopBits = iota
	// StopBitsOne indicates that one stop bit is used.
	StopBitsOne
	// StopBitsTwo indicates that two stop bits are used.
	StopBitsTwo
	// StopBitsOnePointFive indicates that one and a half stop bits are used.
	StopBitsOnePointFive
)

// ParseStopBits converts a stop-bit name to StopBits.
//
// Accepted values are "None", "One", "Two", and "OnePointFive"
// (case-insensitive).
//
// It returns ErrUnknownEnum if value does not match a supported mode.
func ParseStopBits(value string) (StopBits, error) {
	var ret StopBits
	var err error
	switch {
	case strings.EqualFold(value, "None"):
		ret = StopBitsNone
	case strings.EqualFold(value, "One"):
		ret = StopBitsOne
	case strings.EqualFold(value, "Two"):
		ret = StopBitsTwo
	case strings.EqualFold(value, "OnePointFive"):
		ret = StopBitsOnePointFive
	default:
		err = fmt.Errorf("%w: %q", ErrUnknownEnum, value)
	}
	return ret, err
}

// String returns the canonical stop-bit name.
//
// It returns an empty string if g is not a defined StopBits value.
// String satisfies fmt.Stringer.
func (g StopBits) String() string {
	var ret string
	switch g {
	case StopBitsNone:
		ret = "None"
	case StopBitsOne:
		ret = "One"
	case StopBitsTwo:
		ret = "Two"
	case StopBitsOnePointFive:
		ret = "OnePointFive"
	}
	return ret
}

// AllStopBits returns all defined StopBits values in declaration order.
func AllStopBits() []StopBits {
	return []StopBits{
		StopBitsNone,
		StopBitsOne,
		StopBitsTwo,
		StopBitsOnePointFive,
	}
}
