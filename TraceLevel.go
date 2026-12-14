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

// TraceLevel enumerates trace verbosity levels.
// Higher levels typically include all lower-severity messages.
type TraceLevel int

const (
	// TraceLevelOff disables tracing.
	TraceLevelOff TraceLevel = iota
	// TraceLevelError reports errors only.
	TraceLevelError
	// TraceLevelWarning reports warnings and errors.
	TraceLevelWarning
	// TraceLevelInfo reports informational messages, warnings, and errors.
	TraceLevelInfo
	// TraceLevelVerbose enables verbose/debug output (includes info, warnings, errors).
	TraceLevelVerbose
)

// ParseTraceLevel parses a string value into a TraceLevel.
//
// It returns ErrUnknownEnum if value does not match a supported trace level.
func ParseTraceLevel(value string) (TraceLevel, error) {
	var ret TraceLevel
	var err error
	switch strings.ToUpper(value) {
	case "OFF":
		ret = TraceLevelOff
	case "ERROR":
		ret = TraceLevelError
	case "WARNING":
		ret = TraceLevelWarning
	case "INFO":
		ret = TraceLevelInfo
	case "VERBOSE":
		ret = TraceLevelVerbose
	default:
		err = fmt.Errorf("%w: %q", ErrUnknownEnum, value)
	}
	return ret, err
}

// String returns the canonical trace level name.
// It satisfies fmt.Stringer.
func (value TraceLevel) String() string {
	var ret string
	switch value {
	case TraceLevelOff:
		ret = "OFF"
	case TraceLevelError:
		ret = "ERROR"
	case TraceLevelWarning:
		ret = "WARNING"
	case TraceLevelInfo:
		ret = "INFO"
	case TraceLevelVerbose:
		ret = "VERBOSE"
	default:
	}
	return ret
}

// AllTraceLevels returns all defined TraceLevel values.
func AllTraceLevels() []TraceLevel {
	return []TraceLevel{
		TraceLevelOff,
		TraceLevelError,
		TraceLevelWarning,
		TraceLevelInfo,
		TraceLevelVerbose,
	}
}
