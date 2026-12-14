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
	"context"
	"sync"
)

// OpenLink opens a closed medium in buffered mode and transfers ownership to
// a Transport. Use this to layer a protocol on a dedicated byte stream.
func OpenLink(ctx context.Context, m ContextMedia) (Transport, error) {
	if m == nil || m.IsOpen() {
		return nil, ErrInvalidArgument
	}
	scope := m.BeginSynchronous()
	if err := m.OpenContext(ctx); err != nil {
		_ = scope.Close()
		return nil, err
	}
	return &mediaLink{media: m, scope: scope}, nil
}

type mediaLink struct {
	media ContextMedia
	scope *SynchronousScope
	once  sync.Once
	err   error
}

func (l *mediaLink) ReadPacket() ([]byte, error) {
	p := NewReceiveParameters[[]byte]()
	p.Count = 1
	p.AllData = true
	ok, err := l.media.Receive(p)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrConnectionClosed
	}
	return p.Reply.([]byte), nil
}
func (l *mediaLink) WriteContext(ctx context.Context, data []byte, receiver string) (int, error) {
	if err := l.media.SendContext(ctx, data, receiver); err != nil {
		return 0, err
	}
	return len(data), nil
}
func (l *mediaLink) Close() error {
	l.once.Do(func() { l.err = l.media.Close(); _ = l.scope.Close() })
	return l.err
}
