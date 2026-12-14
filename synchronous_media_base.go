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
	"bytes"
	"context"
	"encoding/binary"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// DefaultReceiveCapacity is the initial capacity of a zero-value receive buffer.
const DefaultReceiveCapacity = 4096

// DefaultMaximumReceiveSize is the default unread byte limit, 16 MiB.
const DefaultMaximumReceiveSize = 16 * 1024 * 1024

// ErrReceiveCapacityExceeded identifies an append that would exceed the unread
// byte limit. Its text uses the package language when formatted.
var ErrReceiveCapacityExceeded error = receiveCapacityError{}

type receiveCapacityError struct{}

func (receiveCapacityError) Error() string { return localizedText(msgReceiveCapacity) }

// SynchronousMediaBase owns bounded receive storage shared by media implementations.
// Its zero value accepts data with the default capacities. All methods are safe
// for concurrent use; do not copy a buffer after first use.
//
// ReceiveContext serializes receives in registration order. Only the active
// reader may inspect or consume bytes. Open, Close and Reset invalidate pending
// receives so they cannot consume data from a later connection generation.
type SynchronousMediaBase struct {
	// mu protects storage, lifecycle state and every pendingReceive field.
	mu sync.Mutex
	// buffer owns unread bytes in [start:start+size]; no views escape the lock.
	buffer     []byte
	start      int
	size       int
	maximum    int
	generation uint64
	closed     bool
	exception  error
	trace      TraceLevel
	// readers retains pending operations in FIFO registration order.
	readers []*pendingReceive
}

// pendingReceive snapshots receive conditions and keeps incremental searches per reader.
// The buffer mutex protects all fields; closing done publishes args and the
// terminal result to the waiting caller through channel synchronization.
type pendingReceive struct {
	ctx        context.Context
	args       *ReceiveParameters
	deadline   time.Time
	done       chan struct{}
	finished   bool
	result     bool
	err        error
	generation uint64
	count      int
	allData    bool
	peek       bool
	patterns   [][]byte
	scanned    []int
	replyType  DataType
}

// NewSynchronousMediaBase creates owned receive storage with explicit capacities.
// It returns an error wrapping ErrArgumentOutOfRange if initial is nonpositive
// or maximum is smaller than initial. The zero value can be used for defaults.
func NewSynchronousMediaBase(initial, maximum int) (*SynchronousMediaBase, error) {
	if initial <= 0 || maximum < initial {
		return nil, argumentError(ErrArgumentOutOfRange, msgInvalidCapacity)
	}
	return &SynchronousMediaBase{buffer: make([]byte, initial), maximum: maximum}, nil
}

// initialize requires mu and supplies zero-value defaults.
func (b *SynchronousMediaBase) initialize() {
	if b.maximum == 0 {
		b.maximum = DefaultMaximumReceiveSize
	}
	if b.buffer == nil {
		b.buffer = make([]byte, min(DefaultReceiveCapacity, b.maximum))
	}
}

// Open starts a connection generation and clears unread bytes and transport errors.
// Pending readers return false without modifying their replies.
func (b *SynchronousMediaBase) Open() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.generation++
	b.closed = false
	b.exception = nil
	b.start = 0
	b.size = 0
	b.process()
}

// Close invalidates pending readers and discards future input until Open.
// Existing unread bytes remain available through Data, but receives return false.
func (b *SynchronousMediaBase) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	b.generation++
	b.process()
}

// Reset clears unread storage and invalidates pending readers without clearing errors.
func (b *SynchronousMediaBase) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.start = 0
	b.size = 0
	b.generation++
	b.process()
}

// Count returns the unread byte count.
func (b *SynchronousMediaBase) Count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.size
}

// Data returns an owned copy of unread bytes without consuming them.
func (b *SynchronousMediaBase) Data() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	return bytes.Clone(b.buffer[b.start : b.start+b.size])
}

// SetException records a transport error and wakes readers. Nil clears the error.
// A receive returns the original error, allowing errors.Is and errors.As checks.
func (b *SynchronousMediaBase) SetException(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.exception = err
	b.process()
}

// Exception returns the currently recorded transport error.
func (b *SynchronousMediaBase) Exception() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.exception
}

// Trace returns the diagnostic trace level retained for media integrations.
func (b *SynchronousMediaBase) Trace() TraceLevel {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.trace
}

// SetTrace stores the diagnostic trace level; buffering itself emits no events.
func (b *SynchronousMediaBase) SetTrace(level TraceLevel) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.trace = level
}

// AppendData copies count bytes beginning at index into owned unread storage.
// Invalid ranges wrap ErrArgumentOutOfRange; exceeding the unread limit returns
// ErrReceiveCapacityExceeded. Both failures leave data unchanged. Empty input
// and input while closed are ignored after range validation.
func (b *SynchronousMediaBase) AppendData(data []byte, index, count int) error {
	if index < 0 || count < 0 || index > len(data) || count > len(data)-index {
		return argumentError(ErrArgumentOutOfRange, msgSourceRange)
	}
	if count == 0 {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil
	}
	b.initialize()
	if count > b.maximum-b.size {
		return ErrReceiveCapacityExceeded
	}
	required := b.size + count
	if required > len(b.buffer) {
		capacity := required
		if len(b.buffer) <= b.maximum/2 {
			capacity = max(capacity, len(b.buffer)*2)
		} else {
			capacity = b.maximum
		}
		next := make([]byte, capacity)
		copy(next, b.buffer[b.start:b.start+b.size])
		b.buffer = next
		b.start = 0
	} else if b.start > len(b.buffer)-required {
		copy(b.buffer, b.buffer[b.start:b.start+b.size])
		b.start = 0
	}
	copy(b.buffer[b.start+b.size:], data[index:index+count])
	b.size = required
	b.process()
	return nil
}

// Receive waits according to args using a noncancelable context.
// Use ReceiveContext for cancellation; do not call on an event-loop goroutine.
func (b *SynchronousMediaBase) Receive(args *ReceiveParameters) (bool, error) {
	return b.ReceiveContext(context.Background(), args)
}

// ReceiveContext waits for a buffered packet in FIFO registration order.
// The caller exclusively owns args until this method returns. Only []byte and
// UTF-8 string replies are supported; an unknown ReplyType is inferred from
// Reply, defaulting to []byte when Reply is nil. Received data appends to Reply.
//
// Count is a minimum packet size when EOP is present. Alternative EOPs choose
// the earliest valid packet end. WaitTime zero polls and -1 waits indefinitely;
// finite waits include time behind other readers. A timeout returns false and
// preserves unread bytes unless the active reader has AllData enabled, in which
// case partial bytes are appended. Peek leaves returned bytes unread. Count is
// reset only when a reply is returned.
//
// Context cancellation returns ctx.Err and preserves bytes even with AllData.
// Lifecycle invalidation returns false without partial data. Transport failures
// return their original errors. Validation and conversion failures wrap
// ErrInvalidArgument or ErrArgumentOutOfRange without consuming storage.
// Context cancellation is observed before selecting a result under the lock;
// once a packet has been selected, a simultaneous cancellation may lose the race.
func (b *SynchronousMediaBase) ReceiveContext(ctx context.Context, args *ReceiveParameters) (bool, error) {
	return b.receive(ctx, args, false)
}

// Concrete media historically supported fixed-width numeric replies. Keep
// that conversion inside the locked transaction so failure consumes nothing.
func (b *SynchronousMediaBase) receive(ctx context.Context, args *ReceiveParameters, numeric bool) (bool, error) {
	began := time.Now()
	reader, err := prepareReceive(args, numeric)
	if err != nil {
		return false, err
	}
	if err = ctx.Err(); err != nil {
		return false, err
	}
	reader.ctx = ctx
	reader.args = args

	var timeout <-chan time.Time
	if args.WaitTime == 0 {
		reader.deadline = began
	} else if args.WaitTime > 0 {
		reader.deadline = began.Add(milliseconds(args.WaitTime))

	}
	b.mu.Lock()
	b.initialize()
	reader.generation = b.generation
	b.readers = append(b.readers, reader)
	b.process()
	if reader.finished {
		b.mu.Unlock()
		return reader.result, reader.err
	}
	// Allocate wait resources only if no result was available immediately.
	// The lock prevents a notification between registration and channel creation.
	reader.done = make(chan struct{})
	b.mu.Unlock()
	if !reader.deadline.IsZero() {
		timer := time.NewTimer(max(0, time.Until(reader.deadline)))
		timeout = timer.C
		defer timer.Stop()
	}
	for {
		select {
		case <-reader.done:
			return reader.result, reader.err
		case <-ctx.Done():
		case <-timeout:
		}
		b.mu.Lock()
		b.process()
		b.mu.Unlock()
	}
}

// milliseconds saturates huge Go int timeouts instead of overflowing a duration.
func milliseconds(value int) time.Duration {
	const maximum = time.Duration(1<<63 - 1)
	if uint64(value) > uint64(maximum/time.Millisecond) {
		return maximum
	}
	return time.Duration(value) * time.Millisecond
}

// finish selects an outcome under the buffer lock. Closing done publishes args
// and the result without invoking user callbacks or waiting for the caller.
func (r *pendingReceive) finish(result bool, err error) {
	r.finished = true
	r.result = result
	r.err = err
	if r.done != nil {
		close(r.done)
	}
}

// process requires mu. Each storage, lifecycle, error, timeout or cancellation
// event atomically selects outcomes and advances the FIFO. Queued timeouts never
// consume partial data. Completed readers are removed before returning.
func (b *SynchronousMediaBase) process() {
	kept := b.readers[:0]
	for index, r := range b.readers {
		expired := !r.deadline.IsZero() && !time.Now().Before(r.deadline)
		switch {
		case r.ctx.Err() != nil:
			r.finish(false, r.ctx.Err())
		case b.closed || r.generation != b.generation:
			r.finish(false, nil)
		case b.exception != nil:
			r.finish(false, b.exception)
		case index > 0 && expired:
			// Its deadline expired before ownership of the reader slot.
			r.finish(false, nil)
		case len(kept) == 0:
			packet := b.findPacket(r)
			satisfied := packet >= 0
			if satisfied || (expired && r.allData && b.size > 0) {
				if r.allData {
					packet = b.size
				}
				reply, err := accumulateReply(b.buffer[b.start:b.start+packet], r.args.Reply, r.replyType)
				if err != nil {
					r.finish(false, err)
				} else {
					if !r.peek {
						b.start += packet
						b.size -= packet
						if b.size == 0 {
							b.start = 0
						}
					}
					r.args.Reply = reply
					r.args.Count = 0
					r.finish(satisfied, nil)
				}
			} else if expired {
				r.finish(false, nil)
			}
		case expired:
			r.finish(false, nil)
		}
		if !r.finished {
			kept = append(kept, r)
		}
	}
	clear(b.readers[len(kept):])
	b.readers = kept
}

// prepareReceive validates immutable conditions and owns the EOP patterns.
func prepareReceive(args *ReceiveParameters, numeric bool) (*pendingReceive, error) {
	if args == nil {
		return nil, argumentError(ErrInvalidArgument, msgReceiveParameters)
	}
	if args.Count < 0 || args.WaitTime < -1 {
		return nil, argumentError(ErrArgumentOutOfRange, msgReceiveCountWait)
	}
	replyType := args.ReplyType
	if replyType == DataTypeUnknown {
		switch args.Reply.(type) {
		case nil, []byte:
			replyType = DataTypeBytes
		case string:
			replyType = DataTypeString
		}
	}
	if replyType != DataTypeBytes && replyType != DataTypeString && (!numeric || replyType < DataTypeUint8 || replyType > DataTypeUint64) {
		return nil, argumentError(ErrInvalidArgument, msgUnsupportedReply)
	}
	patterns, err := receivePatterns(args.EOP)
	if err != nil {
		return nil, err
	}
	if len(patterns) == 0 && args.Count == 0 && !args.AllData {
		return nil, argumentError(ErrInvalidArgument, msgReceiveCondition)
	}
	return &pendingReceive{count: args.Count, allData: args.AllData, peek: args.Peek, patterns: patterns, scanned: make([]int, len(patterns)), replyType: replyType}, nil
}

// receivePatterns treats a byte slice as one pattern and an any slice as alternatives.
func receivePatterns(eop any) ([][]byte, error) {
	if eop == nil {
		return nil, nil
	}
	values, ok := eop.([]any)
	if !ok {
		values = []any{eop}
	}
	patterns := make([][]byte, len(values))
	for i, value := range values {
		data, err := GetAsByteArray(value)
		if err != nil {
			return nil, err
		}
		if len(data) == 0 {
			return nil, argumentError(ErrInvalidArgument, msgEmptyPattern)
		}
		patterns[i] = bytes.Clone(data)
	}
	return patterns, nil
}

// findPacket requires mu and the active reader. Retaining overlap permits fragmented EOPs.
func (b *SynchronousMediaBase) findPacket(reader *pendingReceive) int {
	if len(reader.patterns) == 0 {
		needed := max(1, reader.count)
		if b.size >= needed {
			return needed
		}
		return -1
	}
	packet := -1
	data := b.buffer[b.start : b.start+b.size]
	for i, pattern := range reader.patterns {
		from := max(reader.scanned[i], max(0, reader.count-len(pattern)))
		if from <= len(data) {
			if match := bytes.Index(data[from:], pattern); match >= 0 {
				end := from + match + len(pattern)
				if packet < 0 || end < packet {
					packet = end
				}
			}
		}
		reader.scanned[i] = max(0, b.size-len(pattern)+1)
	}
	return packet
}

// accumulateReply validates before consuming storage and never aliases old reply bytes.
func accumulateReply(data []byte, previous any, replyType DataType) (any, error) {
	if replyType == DataTypeString {
		old, ok := previous.(string)
		if previous != nil && !ok {
			return nil, argumentError(ErrInvalidArgument, msgPreviousReply)
		}
		return old + decodeUTF8(data), nil
	}
	if replyType != DataTypeBytes {
		return BytesToValue(data, replyType, binary.BigEndian)
	}
	old, ok := previous.([]byte)
	if previous != nil && !ok {
		return nil, argumentError(ErrInvalidArgument, msgPreviousReply)
	}
	if len(old) > int(^uint(0)>>1)-len(data) {
		return nil, argumentError(ErrArgumentOutOfRange, msgReceiveCapacity)
	}
	result := make([]byte, len(old)+len(data))
	copy(result, old)
	copy(result[len(old):], data)
	return result, nil
}

// decodeUTF8 follows Java's replacement behavior for malformed packets. Valid
// prefixes of truncated sequences and encoded surrogate values each become one
// replacement character; unrelated invalid starter bytes are replaced separately.
// Each received packet is decoded independently, as in Java's UTF-8 constructor.
func decodeUTF8(data []byte) string {
	var text strings.Builder
	text.Grow(len(data))
	for len(data) > 0 {
		value, size := utf8.DecodeRune(data)
		if value != utf8.RuneError || size != 1 {
			text.WriteRune(value)
			data = data[size:]
			continue
		}
		size = 1
		first := data[0]
		if first >= 0xC2 && first <= 0xF4 {
			expected := 2
			if first >= 0xF0 {
				expected = 4
			} else if first >= 0xE0 {
				expected = 3
			}
			for size < expected && size < len(data) {
				next := data[size]
				if next < 0x80 || next > 0xBF {
					break
				}
				if size == 1 && ((first == 0xE0 && next < 0xA0) ||
					(first == 0xF0 && next < 0x90) || (first == 0xF4 && next > 0x8F)) {
					break
				}
				size++
			}
		}
		text.WriteRune(utf8.RuneError)
		data = data[size:]
	}
	return text.String()
}
