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
	"encoding/binary"
	"io"
	"sync"
	"sync/atomic"
)

// Transport owns one connection. Close must interrupt pending reads and writes
// and be safe concurrently with them. ReadPacket may reuse storage on the next call.
type Transport interface {
	ReadPacket() ([]byte, error)
	WriteContext(context.Context, []byte, string) (int, error)
	Close() error
}

// PacketSource identifies the sender of the last successful ReadPacket.
// A non-nil buffer isolates asynchronous framing for a multiplexed peer.
type PacketSource interface {
	PacketSource() (string, *SynchronousMediaBase)
}

// Keep completion independent of the session so reconnect monitoring does not retain payloads.
type completion struct {
	done   chan struct{}
	failed bool
	err    error
}

type session struct {
	owner     Media
	transport Transport
	buffer    SynchronousMediaBase
	events    SynchronousMediaBase
	writes    chan struct{}
	name      string
	*completion
}

// MediaBase implements shared connection, framing and notification behavior.
// Embed it in a transport and call OpenTransport from OpenContext. The zero value
// is closed. Do not copy after use. Event callbacks run inline outside locks. The Open event precedes the reader,
// so start blocking receives after the callback returns.
type MediaBase struct {
	MediaSync
	mu             sync.RWMutex
	active         *session
	opening        context.CancelFunc
	dialDone       chan struct{}
	closing        bool
	last           *completion
	closingDone    *completion
	limit          int
	disabled       bool
	listeners      []MediaListener
	onMediaError   func(Media, MediaErrorEventArgs)
	sent, received atomic.Uint64
	trace          TraceLevel
	eop            any
	mask           int
	onState        MediaStateHandler
	onReceive      ReceivedEventHandler
	onTrace        TraceEventHandler
	onErr          ErrorEventHandler
}

// OpenTransport acquires a fresh connection with dial. Close cancels a pending
// dial. A successful call transfers connection ownership to the media.
func (m *MediaBase) OpenTransport(ctx context.Context, owner Media, dial func(context.Context) (Transport, error)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if owner == nil || dial == nil {
		return ErrInvalidArgument
	}
	m.mu.Lock()
	if m.active != nil {
		m.mu.Unlock()
		return nil
	}
	if m.disabled || m.opening != nil || m.closing {
		m.mu.Unlock()
		return ErrInvalidArgument
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	m.opening = cancel
	m.mu.Unlock()
	if !m.notify(owner, MediaStateOpening) {
		cancel()
	}
	m.mu.Lock()
	m.dialDone = make(chan struct{})
	m.mu.Unlock()
	var t Transport
	err := ctx.Err()
	if err == nil {
		t, err = dial(ctx)
	}
	s := &session{owner: owner, transport: t, name: owner.GetName(), completion: &completion{done: make(chan struct{})}, writes: make(chan struct{}, 1)}
	s.buffer.maximum = m.ReceiveLimit()
	s.events.maximum = s.buffer.maximum
	if wt, ok := t.(interface{ ConcurrentWrites() bool }); ok && wt.ConcurrentWrites() {
		s.writes = nil
	}
	m.mu.Lock()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err == nil && t == nil {
		err = ErrInvalidArgument
	}
	if err != nil {
		m.mu.Unlock()
		if t != nil {
			_ = t.Close()
		}
		m.mu.Lock()
		m.opening = nil
		close(m.dialDone)
		m.dialDone = nil
		m.mu.Unlock()
		m.notify(owner, MediaStateClosed)
		m.report(owner, err)
		return err
	}
	m.opening = nil
	close(m.dialDone)
	m.dialDone = nil
	m.active = s
	m.last = s.completion
	m.mu.Unlock()
	m.notify(owner, MediaStateOpen)
	go m.read(s)
	return nil
}

// ConfigureClosed runs apply only while no session is opening, active or
// closing. The callback must only assign settings and must not call media methods.
func (m *MediaBase) ConfigureClosed(apply func()) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if apply == nil || m.active != nil || m.opening != nil || m.closing {
		return ErrInvalidArgument
	}
	apply()
	return nil
}

// IsOpen reports whether a session is active.
func (m *MediaBase) IsOpen() bool      { return m.current() != nil }
func (m *MediaBase) current() *session { m.mu.RLock(); defer m.mu.RUnlock(); return m.active }

// Close interrupts outstanding I/O and releases the active transport.
// A reentrant Close during shutdown returns immediately. Use CloseContext
// outside callbacks to wait for an in-progress transport close.
func (m *MediaBase) Close() error {
	return m.closeSession(context.Background(), nil, false)
}

// CloseContext starts mandatory cleanup even when ctx is canceled.
// A canceled caller may return before the transport completes cleanup.
func (m *MediaBase) CloseContext(ctx context.Context) error {
	return m.closeSession(ctx, nil, true)
}

// Only the session that failed may initiate automatic shutdown.
func (m *MediaBase) closeSession(ctx context.Context, failed *session, wait bool) error {
	m.mu.Lock()
	if failed != nil && m.active != failed {
		m.mu.Unlock()
		return nil
	}
	if m.opening != nil {
		m.opening()
		done := m.dialDone
		m.mu.Unlock()
		if done == nil {
			return ctx.Err()
		}
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	s := m.active
	if s == nil {
		pending := m.closingDone
		m.mu.Unlock()
		if pending == nil || !wait {
			return ctx.Err()
		}
		select {
		case <-pending.done:
			return pending.err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	m.active = nil
	m.closing = true
	m.mu.Unlock()
	s.buffer.Close()
	m.notify(s.owner, MediaStateClosing)
	m.mu.Lock()
	m.closingDone = s.completion
	m.mu.Unlock()
	done := make(chan error, 1)
	go func() {
		err := s.transport.Close()
		m.mu.Lock()
		m.closingDone = nil
		s.err = err
		s.failed = failed != nil
		close(s.done)
		m.closing = false
		m.mu.Unlock()
		m.notify(s.owner, MediaStateClosed)
		done <- err
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}

// Send converts data using the existing big-endian media encoding.
func (m *MediaBase) Send(data any, receiver string) error {
	b, err := ToBytes(data, binary.BigEndian)
	if err != nil {
		return err
	}
	return m.SendContext(context.Background(), b, receiver)
}

// SendContext serializes writes and counts only bytes accepted by the transport.
// Cancellation may leave a partial transmission.
func (m *MediaBase) SendContext(ctx context.Context, data []byte, receiver string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s := m.current()
	if s == nil {
		return ErrConnectionClosed
	}
	if s.writes != nil {
		select {
		case s.writes <- struct{}{}:
		case <-ctx.Done():
			return ctx.Err()
		case <-s.done:
			return ErrConnectionClosed
		}
	}
	if m.current() != s {
		if s.writes != nil {
			<-s.writes
		}
		return ErrConnectionClosed
	}
	n, err := s.transport.WriteContext(ctx, data, receiver)
	if s.writes != nil {
		<-s.writes
	}
	if n < 0 || n > len(data) {
		return io.ErrShortWrite
	}
	if n > 0 {
		m.sent.Add(uint64(n))
		m.emit(s.owner, TraceTypeSent, data[:n], receiver)
	}
	if err == nil && n != len(data) {
		return io.ErrShortWrite
	}
	return err
}

// Receive waits for a packet using the timeout in args.
func (m *MediaBase) Receive(args *ReceiveParameters) (bool, error) {
	return m.ReceiveContext(context.Background(), args)
}

// ReceiveContext waits for buffered data. BeginSynchronous must precede the
// request. Cancellation leaves unread bytes in the current session.
func (m *MediaBase) ReceiveContext(ctx context.Context, args *ReceiveParameters) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	s := m.current()
	if s == nil {
		return false, ErrConnectionClosed
	}
	return s.buffer.receive(ctx, args, true)
}

// ResetSynchronousBuffer discards unread bytes and wakes pending readers.
func (m *MediaBase) ResetSynchronousBuffer() {
	if s := m.current(); s != nil {
		s.buffer.Reset()
	}
}

// GetSynchronous enables buffering until the returned function is called.
//
// Deprecated: Use [MediaSync.BeginSynchronous] instead.
func (m *MediaBase) GetSynchronous() func() {
	scope := m.BeginSynchronous()
	return func() { _ = scope.Close() }
}

func (m *MediaBase) read(s *session) {
	for m.current() == s {
		data, err := s.transport.ReadPacket()
		if m.current() != s {
			return
		}
		if len(data) > 0 {
			m.received.Add(uint64(len(data)))
			name, events := s.name, &s.events
			if source, ok := s.transport.(PacketSource); ok {
				name, events = source.PacketSource()
			}
			if e := m.dispatch(s, data, name, events); e != nil {
				if events != nil && events != &s.events && e == ErrReceiveCapacityExceeded {
					events.Reset()
					m.report(s.owner, e)
					continue
				}
				err = e
			}
			m.emit(s.owner, TraceTypeReceived, data, name)
		}
		if err != nil {
			s.buffer.SetException(err)
			if m.current() == s {
				m.report(s.owner, err)
				_ = m.closeSession(context.Background(), s, false)
			}
			return
		}
	}
}

// DeliverPeer delivers a packet from a multiplexed transport. The caller
// serializes reads for each peer. Old connections cannot feed a new session.
// Pass a child for independent synchronous buffering after attachment.
func (m *MediaBase) DeliverPeer(t Transport, data []byte, name string, events *SynchronousMediaBase, child *MediaBase) error {
	s := m.current()
	if s == nil || s.transport != t {
		return ErrConnectionClosed
	}
	m.received.Add(uint64(len(data)))
	if child != nil {
		m = child
		s = m.current()
		if s == nil {
			return ErrConnectionClosed
		}
		events = &s.events
		m.received.Add(uint64(len(data)))
	}
	if err := m.dispatch(s, data, name, events); err != nil {
		m.report(s.owner, err)
		return err
	}
	m.emit(s.owner, TraceTypeReceived, data, name)
	return nil
}

func (m *MediaBase) dispatch(s *session, data []byte, name string, events *SynchronousMediaBase) error {
	if events == nil {
		events = &s.events
	}
	if events == &s.events && m.IsSynchronous() {
		return s.buffer.AppendData(data, 0, len(data))
	}
	m.mu.RLock()
	cb, end := m.onReceive, m.eop
	m.mu.RUnlock()
	listeners := m.snapshot()
	if cb == nil && len(listeners) == 0 {
		return nil
	}
	deliver := func(b []byte) {
		if cb != nil {
			cb(s.owner, *NewReceiveEventArgs(b, name))
		}
		for _, l := range listeners {
			l.OnReceived(s.owner, NewReceiveEventArgs(b, name))
		}
	}
	if end == nil {
		deliver(append([]byte(nil), data...))
		return nil
	}
	if err := events.AppendData(data, 0, len(data)); err != nil {
		return err
	}
	for m.current() == s {
		p := NewReceiveParameters[[]byte]()
		p.EOP = end
		p.WaitTime = 0
		ok, err := events.Receive(p)
		if !ok || err != nil {
			return err
		}
		deliver(p.Reply.([]byte))
	}
	return nil
}

func (m *MediaBase) notify(owner Media, state MediaState) bool {
	m.mu.RLock()
	cb := m.onState
	m.mu.RUnlock()
	if cb != nil {
		cb(owner, *NewMediaStateEventArgs(state))
	}
	args := NewMediaStateEventArgs(state)
	for _, l := range m.snapshot() {
		l.OnMediaStateChange(owner, args)
	}
	m.emit(owner, TraceTypeInfo, state, "")
	return args.Accepted()
}

func (m *MediaBase) report(owner Media, err error) {
	m.mu.RLock()
	cb, detail := m.onErr, m.onMediaError
	m.mu.RUnlock()
	m.emit(owner, TraceTypeError, err, "")
	if cb != nil {
		cb(owner, err)
	}
	if detail != nil {
		detail(owner, MediaErrorEventArgs{Endpoint: owner.GetName(), Err: err})
	}
	for _, l := range m.snapshot() {
		l.OnError(owner, err)
	}
}

func (m *MediaBase) emit(owner Media, kind TraceType, data any, address string) {
	m.mu.RLock()
	cb, level := m.onTrace, m.trace
	m.mu.RUnlock()
	if level == TraceLevelOff || kind == TraceTypeInfo && level < TraceLevelInfo {
		return
	}
	if b, ok := data.([]byte); ok {
		if level < TraceLevelVerbose {
			return
		}
		data = append([]byte(nil), b...)
	}
	if cb != nil {
		cb(owner, *NewTraceEventArgs(kind, data, address))
	}
	for _, l := range m.snapshot() {
		l.OnTrace(owner, NewTraceEventArgs(kind, data, address))
	}
}

// SetOnReceived replaces the handler for incoming packets. Pass nil to disable it.
func (m *MediaBase) SetOnReceived(cb ReceivedEventHandler) {
	m.mu.Lock()
	m.onReceive = cb
	m.mu.Unlock()
}

// SetOnError replaces the handler for transport errors. Pass nil to disable it.
func (m *MediaBase) SetOnError(cb ErrorEventHandler) { m.mu.Lock(); m.onErr = cb; m.mu.Unlock() }

// SetOnMediaStateChange replaces the handler for lifecycle changes. Pass nil to disable it.
func (m *MediaBase) SetOnMediaStateChange(cb MediaStateHandler) {
	m.mu.Lock()
	m.onState = cb
	m.mu.Unlock()
}

// SetOnTrace replaces the handler for trace events. Pass nil to disable it.
func (m *MediaBase) SetOnTrace(cb TraceEventHandler) { m.mu.Lock(); m.onTrace = cb; m.mu.Unlock() }

// BytesReceived returns the number of bytes read since the last reset.
func (m *MediaBase) BytesReceived() uint64 { return m.received.Load() }

// BytesSent returns the number of bytes written since the last reset.
func (m *MediaBase) BytesSent() uint64 { return m.sent.Load() }

// ResetByteCounters clears both traffic counters.
func (m *MediaBase) ResetByteCounters() { m.sent.Store(0); m.received.Store(0) }

// Trace returns the trace threshold.
func (m *MediaBase) Trace() TraceLevel { m.mu.RLock(); defer m.mu.RUnlock(); return m.trace }

// SetTrace changes the trace threshold.
func (m *MediaBase) SetTrace(v TraceLevel) error { m.mu.Lock(); m.trace = v; m.mu.Unlock(); return nil }

// SetEOP changes the asynchronous packet delimiter and discards incomplete events.
// The caller must keep the delimiter immutable. Nil delivers individual reads.
func (m *MediaBase) SetEOP(v any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.eop = v
	if m.active != nil {
		m.active.events.Reset()
	}
}

// EOP returns the configured asynchronous delimiter.
func (m *MediaBase) EOP() any { m.mu.RLock(); defer m.mu.RUnlock(); return m.eop }

// SetEop changes the asynchronous delimiter.
//
// Deprecated: Use [MediaBase.SetEOP] instead.
func (m *MediaBase) SetEop(v any) { m.SetEOP(v) }

// GetEop returns the asynchronous delimiter.
//
// Deprecated: Use [MediaBase.EOP] instead.
func (m *MediaBase) GetEop() any { return m.EOP() }

// ConfigurableSettings returns the enabled settings mask, initially -1.
func (m *MediaBase) ConfigurableSettings() int { m.mu.RLock(); defer m.mu.RUnlock(); return ^m.mask }

// SetConfigurableSettings changes the enabled settings mask.
func (m *MediaBase) SetConfigurableSettings(v int) { m.mu.Lock(); m.mask = ^v; m.mu.Unlock() }

// GetTrace calls [MediaBase.Trace].
//
// Deprecated: Use [MediaBase.Trace] instead.
func (m *MediaBase) GetTrace() TraceLevel { return m.Trace() }

// GetBytesSent calls [MediaBase.BytesSent].
//
// Deprecated: Use [MediaBase.BytesSent] instead.
func (m *MediaBase) GetBytesSent() uint64 { return m.BytesSent() }

// GetBytesReceived calls [MediaBase.BytesReceived].
//
// Deprecated: Use [MediaBase.BytesReceived] instead.
func (m *MediaBase) GetBytesReceived() uint64 { return m.BytesReceived() }
