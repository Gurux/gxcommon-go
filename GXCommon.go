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
	"encoding/binary"
	"fmt"
	"io"
	"sync"
	"sync/atomic"

	"golang.org/x/text/language"
)

// DataType specifies a supported value type for conversion helpers.
// It is used by the generic conversion utilities to indicate the kind of
// data being handled.
type DataType int

const (
	// DataTypeUnknown is an unknown type.
	DataTypeUnknown DataType = iota
	// DataTypeString represents string values.
	DataTypeString
	// DataTypeBytes represents a byte slice ([]byte).
	DataTypeBytes
	// DataTypeUint8 represents uint8 (byte).
	DataTypeUint8
	// DataTypeInt8 represents int8.
	DataTypeInt8
	// DataTypeInt16 represents int16.
	DataTypeInt16
	// DataTypeInt32 represents int32.
	DataTypeInt32
	// DataTypeInt64 represents int64.
	DataTypeInt64
	// DataTypeUint16 represents uint16.
	DataTypeUint16
	// DataTypeUint32 represents uint32.
	DataTypeUint32
	// DataTypeUint64 represents uint64.
	DataTypeUint64
)

var currentLang atomic.Value
var (
	mu   sync.RWMutex
	subs = map[chan language.Tag]struct{}{}
)

// String provides a human-readable name for the DataType.
// It satisfies fmt.Stringer and is primarily used in logging/examples.
func (dt DataType) String() string {
	switch dt {
	case DataTypeUnknown:
		return "Unknown"
	case DataTypeString:
		return "String"
	case DataTypeBytes:
		return "Bytes"
	case DataTypeUint8:
		return "Uint8"
	case DataTypeInt8:
		return "Int8"
	case DataTypeInt16:
		return "Int16"
	case DataTypeInt32:
		return "Int32"
	case DataTypeInt64:
		return "Int64"
	case DataTypeUint16:
		return "Uint16"
	case DataTypeUint32:
		return "Uint32"
	case DataTypeUint64:
		return "Uint64"
	default:
		return "Unknown"
	}
}

// AllDataTypes returns the list of all defined DataType values.
// It is mainly useful for validation and documentation purposes.
func AllDataTypes() []DataType {
	return []DataType{
		DataTypeUnknown,
		DataTypeString,
		DataTypeBytes,
		DataTypeUint8,
		DataTypeInt8,
		DataTypeInt16,
		DataTypeInt32,
		DataTypeInt64,
		DataTypeUint16,
		DataTypeUint32,
		DataTypeUint64,
	}
}

// TypeOf returns the DataType that corresponds to T.
// Unsupported Go types return DataTypeUnknown.
func TypeOf[T any]() DataType {
	var zero T
	switch any(zero).(type) {
	case string:
		return DataTypeString
	case []byte:
		return DataTypeBytes
	case uint8:
		return DataTypeUint8
	case int8:
		return DataTypeInt8
	case int16:
		return DataTypeInt16
	case int32:
		return DataTypeInt32
	case int64:
		return DataTypeInt64
	case uint16:
		return DataTypeUint16
	case uint32:
		return DataTypeUint32
	case uint64:
		return DataTypeUint64
	default:
		return DataTypeUnknown
	}
}

// GetType returns the DataType that corresponds to T.
//
// Deprecated: Use [TypeOf] instead.
func GetType[T any]() DataType { return TypeOf[T]() }

// ToString converts a supported value to a string.
//
// Byte slices are returned as space-separated uppercase hex.
func ToString(value any) (string, error) {
	var str string
	switch x := value.(type) {
	case []byte:
		str = ToHex(x)
	default:
		str = fmt.Sprint(value)
	}
	return str, nil
}

// BytesToValue converts b to the specified DataType using order for numbers.
// Byte slices are copied. Insufficient input returns io.ErrUnexpectedEOF for
// multi-byte numbers or an error wrapping ErrBufferTooSmall for single bytes.
// Unsupported types return ErrInvalidArgument.
func BytesToValue(b []byte, t DataType, order binary.ByteOrder) (any, error) {
	switch t {
	case DataTypeString:
		return BytesToAny[string](b, order)
	case DataTypeBytes:
		return BytesToAny[[]byte](b, order)
	case DataTypeUint8:
		return BytesToAny[uint8](b, order)
	case DataTypeInt8:
		return BytesToAny[int8](b, order)
	case DataTypeInt16:
		return BytesToAny[int16](b, order)
	case DataTypeInt32:
		return BytesToAny[int32](b, order)
	case DataTypeInt64:
		return BytesToAny[int64](b, order)
	case DataTypeUint16:
		return BytesToAny[uint16](b, order)
	case DataTypeUint32:
		return BytesToAny[uint32](b, order)
	case DataTypeUint64:
		return BytesToAny[uint64](b, order)
	default:
		return nil, ErrInvalidArgument
	}
}

// BytesToAny2 converts b to a value of the given DataType.
//
// Deprecated: Use [BytesToValue] instead.
func BytesToAny2(b []byte, t DataType, order binary.ByteOrder) (any, error) {
	return BytesToValue(b, t, order)
}

// BytesToAny converts b to type T using the given byte order.
// Strings preserve UTF-8 bytes and byte slices are copied. Short numeric input
// returns io.ErrUnexpectedEOF for multi-byte values or wraps ErrBufferTooSmall
// for single-byte values. Unsupported types wrap ErrInvalidArgument.
func BytesToAny[T any](b []byte, order binary.ByteOrder) (T, error) {
	var zero T

	switch any(zero).(type) {
	case string:
		return any(string(b)).(T), nil

	case []byte:
		cp := make([]byte, len(b))
		copy(cp, b)
		return any(cp).(T), nil

	case uint8:
		if len(b) < 1 {
			return zero, argumentError(ErrBufferTooSmall, msgShortValue)
		}
		return any(b[0]).(T), nil
	case int8:
		if len(b) < 1 {
			return zero, argumentError(ErrBufferTooSmall, msgShortValue)
		}
		return any(int8(b[0])).(T), nil
	case int16:
		var v int16
		if err := readFixed(b, order, &v); err != nil {
			return zero, err
		}
		return any(v).(T), nil
	case int32:
		var v int32
		if err := readFixed(b, order, &v); err != nil {
			return zero, err
		}
		return any(v).(T), nil
	case int64:
		var v int64
		if err := readFixed(b, order, &v); err != nil {
			return zero, err
		}
		return any(v).(T), nil

	case uint16:
		var v uint16
		if err := readFixed(b, order, &v); err != nil {
			return zero, err
		}
		return any(v).(T), nil
	case uint32:
		var v uint32
		if err := readFixed(b, order, &v); err != nil {
			return zero, err
		}
		return any(v).(T), nil
	case uint64:
		var v uint64
		if err := readFixed(b, order, &v); err != nil {
			return zero, err
		}
		return any(v).(T), nil
	}

	return zero, argumentError(ErrInvalidArgument, msgUnsupportedValue, zero)
}

// readFixed is used to read value to the output.
func readFixed(b []byte, order binary.ByteOrder, out any) error {
	var need int
	switch out.(type) {
	case *int16, *uint16:
		need = 2
	case *int32, *uint32:
		need = 4
	case *int64, *uint64:
		need = 8
	default:
		return argumentError(ErrInvalidArgument, msgUnsupportedValue, out)
	}
	if len(b) < need {
		return io.ErrUnexpectedEOF
	}
	return binary.Read(bytes.NewReader(b[:need]), order, out)
}

// ToBytes converts a supported value to bytes using the given byte order.
// Strings use UTF-8 and byte slices are returned directly without copying.
// Integer widths follow their Go types; int and uint use eight bytes.
// Unsupported types return an error wrapping ErrInvalidArgument.
func ToBytes(v any, order binary.ByteOrder) ([]byte, error) {
	if v == nil {
		return []byte{}, nil
	}
	switch x := v.(type) {
	case []byte:
		return x, nil
	case string:
		return []byte(x), nil
	case uint8:
		return []byte{any(x).(byte)}, nil
	case int8:
		return []byte{byte(x)}, nil
	case int16:
		return writeFixed(order, x)
	case int32:
		return writeFixed(order, x)
	case int64:
		return writeFixed(order, x)
	case int:
		return writeFixed(order, int64(x))
	case uint16:
		return writeFixed(order, x)
	case uint32:
		return writeFixed(order, x)
	case uint64:
		return writeFixed(order, x)
	case uint:
		return writeFixed(order, uint64(x))
	}
	return nil, argumentError(ErrInvalidArgument, msgUnsupportedValue, v)
}

func writeFixed[T any](order binary.ByteOrder, x T) ([]byte, error) {
	var buf bytes.Buffer
	if err := binary.Write(&buf, order, x); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// SetLanguage sets the package-wide language used by internal status and error
// messages.
//
// The value is stored atomically and is safe to update concurrently. If a
// translation for the selected language is not available, message lookups use
// the default catalog fallback behavior.
func SetLanguage(lang language.Tag) {
	prev := Language()
	if prev == lang {
		return
	}

	currentLang.Store(lang)
	notify(lang)
}

// Language returns the currently configured package-wide language.
//
// If no language has been configured with SetLanguage, Language returns
// language.AmericanEnglish.
func Language() language.Tag {
	v := currentLang.Load()
	if v == nil {
		return language.AmericanEnglish
	}
	return v.(language.Tag)
}

// Subscribe registers a listener for package-wide language changes.
//
// The returned buffered channel immediately receives the current language and
// then receives future values when SetLanguage changes the language.
// Slow listeners may miss changes because delivery is nonblocking.
// Callers must not send to or close the channel; use Unsubscribe to release it.
func Subscribe() chan language.Tag {
	ch := make(chan language.Tag, 1)
	mu.Lock()
	subs[ch] = struct{}{}
	ch <- Language()
	mu.Unlock()
	return ch
}

// Unsubscribe removes a language listener created by Subscribe and closes it.
//
// Calling Unsubscribe for a channel that is not subscribed is a no-op.
func Unsubscribe(ch chan language.Tag) {
	mu.Lock()
	if _, ok := subs[ch]; ok {
		delete(subs, ch)
		close(ch)
	}
	mu.Unlock()
}

// notify holds the subscriber read lock during nonblocking delivery so that
// Unsubscribe cannot close a channel between lookup and send.
func notify(lang language.Tag) {
	mu.RLock()
	defer mu.RUnlock()
	for ch := range subs {
		select {
		case ch <- lang:
		default:
		}
	}
}
