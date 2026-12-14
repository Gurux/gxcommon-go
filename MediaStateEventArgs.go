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

// MediaStateEventArgs contains data for a media state change event.
type MediaStateEventArgs struct {
	// state is the current media state.
	state MediaState

	// accept reports whether the state change is accepted.
	accept bool
}

// NewMediaStateEventArgs creates a MediaStateEventArgs with the given state.
// The event is accepted by default.
func NewMediaStateEventArgs(state MediaState) *MediaStateEventArgs {
	return &MediaStateEventArgs{accept: true, state: state}
}

// State returns the media state associated with this event.
func (e *MediaStateEventArgs) State() MediaState {
	return e.state
}

// SetState replaces the event's media state.
// Callers must synchronize mutation when sharing an event across goroutines.
func (e *MediaStateEventArgs) SetState(state MediaState) {
	e.state = state
}

// Accepted reports whether the event is accepted.
func (e *MediaStateEventArgs) Accepted() bool {
	return e.accept
}

// SetAccepted sets whether the event is accepted.
func (e *MediaStateEventArgs) SetAccepted(v bool) {
	e.accept = v
}
