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
	"encoding/hex"
	"strings"
	"unicode"
)

// HighByte returns the high nibble of a byte-sized value, as in the Java helper.
func HighByte(value int) byte { return byte(uint32(value) >> 4) }

// LowByte returns the low nibble of value.
func LowByte(value int) byte { return byte(value & 0x0F) }

// BytesToHex formats bytes as uppercase hexadecimal separated by spaces.
// It is equivalent to ToHex, including an empty result for nil input.
func BytesToHex(value []byte) string { return ToHex(value) }

// HexToBytes decodes pairs of hexadecimal digits, ignoring whitespace.
// Malformed or odd-length input returns an error wrapping ErrInvalidArgument;
// unlike the legacy Java parser, malformed input is never silently truncated.
func HexToBytes(value string) ([]byte, error) {
	compact := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, value)
	data, err := hex.DecodeString(compact)
	if err != nil {
		return nil, argumentError(ErrInvalidArgument, msgInvalidHex)
	}
	return data, nil
}

// GetAsByteArray converts a value using the Java helper's big-endian byte order.
// Strings are UTF-8; numeric widths follow their Go types through ToBytes.
// Byte slices are returned directly and remain owned by the caller.
func GetAsByteArray(value any) ([]byte, error) {
	return ToBytes(value, binary.BigEndian)
}

// ByteArrayToObject converts the leading bytes to target using big-endian order
// and reports the number of bytes converted, matching Java's conversion helper.
// String and byte-slice targets consume all bytes; returned slices are owned copies.
// Numeric targets use their fixed widths. On failure the converted byte count
// is zero; errors are the same as BytesToValue.
func ByteArrayToObject(data []byte, target DataType) (any, int, error) {
	value, err := BytesToValue(data, target, binary.BigEndian)
	if err != nil {
		return nil, 0, err
	}
	count := len(data)
	switch target {
	case DataTypeUint8, DataTypeInt8:
		count = 1
	case DataTypeInt16, DataTypeUint16:
		count = 2
	case DataTypeInt32, DataTypeUint32:
		count = 4
	case DataTypeInt64, DataTypeUint64:
		count = 8
	}
	return value, count, nil
}

// IndexOf finds the first complete pattern in data[index:end].
// End is an exclusive offset, matching Java's indexOf contract rather than a
// length. A start beyond end yields -1. Empty patterns wrap ErrInvalidArgument;
// negative offsets or an end beyond data wrap ErrArgumentOutOfRange.
func IndexOf(data, pattern []byte, index, end int) (int, error) {
	if len(pattern) == 0 {
		return -1, argumentError(ErrInvalidArgument, msgEmptyPattern)
	}
	if index < 0 || end < 0 || end > len(data) {
		return -1, argumentError(ErrArgumentOutOfRange, msgInvalidSearch)
	}
	if index > end {
		return -1, nil
	}
	found := bytes.Index(data[index:end], pattern)
	if found >= 0 {
		found += index
	}
	return found, nil
}
