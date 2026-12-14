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

// PropertyChangedEventArgs identifies a media setting whose value changed.
type PropertyChangedEventArgs struct{ propertyName string }

// NewPropertyChangedEventArgs creates a notification for the named property.
func NewPropertyChangedEventArgs(name string) *PropertyChangedEventArgs {
	return &PropertyChangedEventArgs{propertyName: name}
}

// PropertyName returns the name of the changed setting.
func (e *PropertyChangedEventArgs) PropertyName() string { return e.propertyName }

// PropertyChangedEventHandler handles setting changes from a media implementation.
// The implementation chooses the callback goroutine and must not hold its internal locks.
type PropertyChangedEventHandler func(IGXMedia, PropertyChangedEventArgs)
