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

// Parity defines parity checking modes for serial communication.
//
// The zero value is ParityNone.
type Parity int

const (
	// ParityNone indicates that no parity bit is used.
	ParityNone Parity = iota
	// ParityOdd indicates that the parity bit is set to 1 if the number of 1 bits in the data is odd, and 0 otherwise.
	ParityOdd
	// ParityEven indicates that the parity bit is set to 1 if the number of 1 bits in the data is even, and 0 otherwise.
	ParityEven
	// ParityMark indicates that the parity bit is always set to 1.
	ParityMark
	// ParitySpace indicates that the parity bit is always set to 0.
	ParitySpace
)

// ParseParity converts a parity name to Parity.
//
// Accepted values are "None", "Odd", "Even", "Mark", and "Space"
// (case-insensitive).
//
// It returns ErrUnknownEnum if value does not match a supported mode.
func ParseParity(value string) (Parity, error) {
	var ret Parity
	var err error
	switch {
	case strings.EqualFold(value, "None"):
		ret = ParityNone
	case strings.EqualFold(value, "Odd"):
		ret = ParityOdd
	case strings.EqualFold(value, "Even"):
		ret = ParityEven
	case strings.EqualFold(value, "Mark"):
		ret = ParityMark
	case strings.EqualFold(value, "Space"):
		ret = ParitySpace
	default:
		err = fmt.Errorf("%w: %q", ErrUnknownEnum, value)
	}
	return ret, err
}

// String returns the canonical parity name.
//
// It returns an empty string if g is not a defined Parity value.
// String satisfies fmt.Stringer.
func (g Parity) String() string {
	var ret string
	switch g {
	case ParityNone:
		ret = "None"
	case ParityOdd:
		ret = "Odd"
	case ParityEven:
		ret = "Even"
	case ParityMark:
		ret = "Mark"
	case ParitySpace:
		ret = "Space"
	}
	return ret
}

// AllParities returns all defined Parity values in declaration order.
func AllParities() []Parity {
	return []Parity{
		ParityNone,
		ParityOdd,
		ParityEven,
		ParityMark,
		ParitySpace,
	}
}
