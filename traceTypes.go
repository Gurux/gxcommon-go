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

// TraceTypes is an enumerated value that selects which traces are emitted.
//
// Deprecated: Use [TraceType] instead.
type TraceTypes int

const (
	// TraceTypesSent indicates data was sent.
	//
	// Deprecated: Use [TraceTypeSent] instead.
	TraceTypesSent TraceTypes = 0x1

	// TraceTypesReceived indicates data was received.
	//
	// Deprecated: Use [TraceTypeReceived] instead.
	TraceTypesReceived TraceTypes = 0x2

	// TraceTypesError indicates an error occurred.
	//
	// Deprecated: Use [TraceTypeError] instead.
	TraceTypesError TraceTypes = 0x4

	// TraceTypesWarning indicates a warning was issued.
	//
	// Deprecated: Use [TraceTypeWarning] instead.
	TraceTypesWarning TraceTypes = 0x8

	// TraceTypesInfo indicates an informational message (e.g., media state notifications).
	//
	// Deprecated: Use [TraceTypeInfo] instead.
	TraceTypesInfo TraceTypes = 0x10
)

// ParseTraceType parses a string value into a TraceTypes.
//
// It returns ErrUnknownEnum if value does not match a supported trace type.
func ParseTraceType(value string) (TraceTypes, error) {
	var ret TraceTypes
	var err error
	switch {
	case strings.EqualFold(value, "Sent"):
		ret = TraceTypesSent
	case strings.EqualFold(value, "Received"):
		ret = TraceTypesReceived
	case strings.EqualFold(value, "Error"):
		ret = TraceTypesError
	case strings.EqualFold(value, "Warning"):
		ret = TraceTypesWarning
	case strings.EqualFold(value, "Info"):
		ret = TraceTypesInfo
	default:
		err = fmt.Errorf("%w: %q", ErrUnknownEnum, value)
	}
	return ret, err
}

// String returns the canonical trace type name.
// It satisfies fmt.Stringer.
func (g TraceTypes) String() string {
	var ret string
	switch g {
	case TraceTypesSent:
		ret = "Sent"
	case TraceTypesReceived:
		ret = "Received"
	case TraceTypesError:
		ret = "Error"
	case TraceTypesWarning:
		ret = "Warning"
	case TraceTypesInfo:
		ret = "Info"
	}
	return ret
}

// AllTraceTypes returns all defined TraceTypes values.
func AllTraceTypes() []TraceTypes {
	return []TraceTypes{
		TraceTypesSent,
		TraceTypesReceived,
		TraceTypesError,
		TraceTypesWarning,
		TraceTypesInfo,
	}
}
