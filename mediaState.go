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

// MediaState enumerates the lifecycle states of a media/connection.
type MediaState int

const (
	// MediaStateClosed indicates the media is closed.
	MediaStateClosed MediaState = 1
	// MediaStateOpen indicates the media is open.
	MediaStateOpen MediaState = 2
	// MediaStateOpening indicates the media is in the process of opening.
	MediaStateOpening MediaState = 3
	// MediaStateClosing indicates the media is in the process of closing.
	MediaStateClosing MediaState = 4
	// MediaStateChanged indicates the media type or configuration has changed.
	MediaStateChanged MediaState = 5
)

// ParseMediaState parses a string value into a MediaState.
//
// It returns ErrUnknownEnum if value does not match a supported media state.
func ParseMediaState(value string) (MediaState, error) {
	var ret MediaState
	var err error
	switch {
	case strings.EqualFold(value, "Closed"):
		ret = MediaStateClosed
	case strings.EqualFold(value, "Open"):
		ret = MediaStateOpen
	case strings.EqualFold(value, "Opening"):
		ret = MediaStateOpening
	case strings.EqualFold(value, "Closing"):
		ret = MediaStateClosing
	case strings.EqualFold(value, "Changed"):
		ret = MediaStateChanged
	default:
		err = fmt.Errorf("%w: %q", ErrUnknownEnum, value)
	}
	return ret, err
}

// String returns the canonical media state name.
// It satisfies fmt.Stringer.
func (g MediaState) String() string {
	var ret string
	switch g {
	case MediaStateClosed:
		ret = "Closed"
	case MediaStateOpen:
		ret = "Open"
	case MediaStateOpening:
		ret = "Opening"
	case MediaStateClosing:
		ret = "Closing"
	case MediaStateChanged:
		ret = "Changed"
	}
	return ret
}

// AllMediaStates returns all defined MediaState values.
func AllMediaStates() []MediaState {
	return []MediaState{
		MediaStateClosed,
		MediaStateOpen,
		MediaStateOpening,
		MediaStateClosing,
		MediaStateChanged,
	}
}
