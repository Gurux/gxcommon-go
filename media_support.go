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
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
)

// ValidationError associates a stable diagnostic code and an underlying error
// with a configuration field. Errors.Is follows Cause.
type ValidationError struct {
	PropertyName string
	Code         string
	Cause        error
}

// Error identifies the invalid setting.
func (e ValidationError) Error() string {
	return fmt.Sprintf("%s (%s): %v", e.PropertyName, e.Code, e.Cause)
}

// Unwrap exposes the original validation failure.
func (e ValidationError) Unwrap() error { return e.Cause }

// ConnectionEventArgs describes an incoming peer. Set Accept to false to reject it.
type ConnectionEventArgs struct {
	Address string
	Accept  bool
}

// MediaErrorEventArgs identifies a transport failure and its endpoint.
type MediaErrorEventArgs struct {
	Endpoint string
	Err      error
}

// DecodeSettings unmarshals JSON or a legacy XML fragment into a copy of defaults.
// On failure the caller should discard the returned value.
func DecodeSettings[T any](value string, defaults T, isJSON bool) (T, error) {
	if isJSON {
		if strings.TrimSpace(value) == "null" {
			return defaults, ErrInvalidArgument
		}
		err := json.Unmarshal([]byte(value), &defaults)
		return defaults, err
	}
	err := xml.Unmarshal([]byte("<root>"+value+"</root>"), &defaults)
	return defaults, err
}

// State returns a consistent snapshot of the current lifecycle phase.
func (m *MediaBase) State() MediaState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	switch {
	case m.opening != nil:
		return MediaStateOpening
	case m.closing:
		return MediaStateClosing
	case m.active != nil:
		return MediaStateOpen
	default:
		return MediaStateClosed
	}
}

// Enabled reports whether opening is permitted. The default is true.
func (m *MediaBase) Enabled() bool { m.mu.RLock(); defer m.mu.RUnlock(); return !m.disabled }

// SetEnabled permits or prevents opening a closed medium.
func (m *MediaBase) SetEnabled(enabled bool) error {
	return m.ConfigureClosed(func() { m.disabled = !enabled })
}

// SetReceiveLimit sets the maximum unread bytes per buffer while closed.
func (m *MediaBase) SetReceiveLimit(n int) error {
	if n <= 0 {
		return ErrArgumentOutOfRange
	}
	return m.ConfigureClosed(func() { m.limit = n })
}

// ReceiveLimit returns the configured per-buffer limit in bytes.
func (m *MediaBase) ReceiveLimit() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.limit == 0 {
		return DefaultMaximumReceiveSize
	}
	return m.limit
}

// AddListener registers a comparable listener once. Callbacks run without
// internal locks and may remove themselves. Nil listeners are ignored.
func (m *MediaBase) AddListener(l MediaListener) {
	if l == nil || !reflect.ValueOf(l).Comparable() || reflect.ValueOf(l).Kind() == reflect.Pointer && reflect.ValueOf(l).IsNil() {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !slices.Contains(m.listeners, l) {
		m.listeners = append(m.listeners, l)
	}
}

// RemoveListener excludes l from future notification snapshots.
func (m *MediaBase) RemoveListener(l MediaListener) {
	if !reflect.ValueOf(l).IsValid() || !reflect.ValueOf(l).Comparable() {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if i := slices.Index(m.listeners, l); i >= 0 {
		m.listeners = slices.Delete(m.listeners, i, i+1)
	}
}

func (m *MediaBase) snapshot() []MediaListener {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return slices.Clone(m.listeners)
}

// PropertyChanged notifies listeners after an applied configuration change.
func (m *MediaBase) PropertyChanged(owner Media, name string) {
	for _, l := range m.snapshot() {
		l.OnPropertyChanged(owner, NewPropertyChangedEventArgs(name))
	}
}

// SetOnMediaError installs an endpoint-aware error callback.
func (m *MediaBase) SetOnMediaError(cb func(Media, MediaErrorEventArgs)) {
	m.mu.Lock()
	m.onMediaError = cb
	m.mu.Unlock()
}

// RunReconnect owns the connection until cancellation or an explicit close.
// It retries transport failures after delay. It never resends application data.
// Run it in a caller-owned goroutine and cancel ctx to stop during backoff.
func (m *MediaBase) RunReconnect(ctx context.Context, owner ContextMedia, delay time.Duration) error {
	if delay <= 0 || owner == nil || m.State() != MediaStateClosed {
		return ErrInvalidArgument
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := owner.OpenContext(ctx)
		if err == nil {
			m.mu.RLock()
			s := m.last
			m.mu.RUnlock()
			if s == nil {
				return ErrInvalidArgument
			}
			select {
			case <-ctx.Done():
				return errors.Join(ctx.Err(), owner.Close())
			case <-s.done:
				if !s.failed {
					return nil
				}
			}
		} else if errors.Is(err, ErrInvalidArgument) || errors.Is(err, ErrArgumentOutOfRange) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
}

// Done returns a channel closed after the current transport finishes closing.
// Obtain a new channel after each Open. Before Open it is already closed.
func (m *MediaBase) Done() <-chan struct{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.last != nil {
		return m.last.done
	}
	done := make(chan struct{})
	close(done)
	return done
}
