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

// BaudRate represents the communication speed of a serial port
// in bits per second (bps).
// The underlying value of BaudRate is the numeric bits-per-second value.
type BaudRate int

const (
	// BaudRate50 is 50 bps.
	BaudRate50 BaudRate = 50
	// BaudRate75 is 75 bps.
	BaudRate75 BaudRate = 75
	// BaudRate110 is 110 bps.
	BaudRate110 BaudRate = 110
	// BaudRate134 is 134 bps.
	BaudRate134 BaudRate = 134
	// BaudRate150 is 150 bps.
	BaudRate150 BaudRate = 150
	// BaudRate200 is 200 bps.
	BaudRate200 BaudRate = 200
	// BaudRate300 is 300 bps.
	BaudRate300 BaudRate = 300
	// BaudRate600 is 600 bps.
	BaudRate600 BaudRate = 600
	// BaudRate1200 is 1200 bps.
	BaudRate1200 BaudRate = 1200
	// BaudRate1800 is 1800 bps.
	BaudRate1800 BaudRate = 1800
	// BaudRate2400 is 2400 bps.
	BaudRate2400 BaudRate = 2400
	// BaudRate4800 is 4800 bps.
	BaudRate4800 BaudRate = 4800
	// BaudRate9600 is 9600 bps.
	BaudRate9600 BaudRate = 9600
	// BaudRate19200 is 19200 bps.
	BaudRate19200 BaudRate = 19200
	// BaudRate38400 is 38400 bps.
	BaudRate38400 BaudRate = 38400
	// BaudRate57600 is 57600 bps.
	BaudRate57600 BaudRate = 57600
	// BaudRate115200 is 115200 bps.
	BaudRate115200 BaudRate = 115200
	// BaudRate230400 is 230400 bps.
	BaudRate230400 BaudRate = 230400
	// BaudRate460800 is 460800 bps.
	BaudRate460800 BaudRate = 460800
	// BaudRate921600 is 921600 bps.
	BaudRate921600 BaudRate = 921600
)

// ParseBaudRate converts the given string into a Baudrate value.
//
// It returns the corresponding BaudRate constant if the string matches
// a known level name, or an error if the input is invalid.
func ParseBaudRate(value string) (BaudRate, error) {
	var ret BaudRate
	var err error
	switch {
	case strings.EqualFold(value, "50"):
		ret = BaudRate50
	case strings.EqualFold(value, "75"):
		ret = BaudRate75
	case strings.EqualFold(value, "110"):
		ret = BaudRate110
	case strings.EqualFold(value, "134"):
		ret = BaudRate134
	case strings.EqualFold(value, "150"):
		ret = BaudRate150
	case strings.EqualFold(value, "200"):
		ret = BaudRate200
	case strings.EqualFold(value, "300"):
		ret = BaudRate300
	case strings.EqualFold(value, "600"):
		ret = BaudRate600
	case strings.EqualFold(value, "1200"):
		ret = BaudRate1200
	case strings.EqualFold(value, "1800"):
		ret = BaudRate1800
	case strings.EqualFold(value, "2400"):
		ret = BaudRate2400
	case strings.EqualFold(value, "4800"):
		ret = BaudRate4800
	case strings.EqualFold(value, "9600"):
		ret = BaudRate9600
	case strings.EqualFold(value, "19200"):
		ret = BaudRate19200
	case strings.EqualFold(value, "38400"):
		ret = BaudRate38400
	case strings.EqualFold(value, "57600"):
		ret = BaudRate57600
	case strings.EqualFold(value, "115200"):
		ret = BaudRate115200
	case strings.EqualFold(value, "230400"):
		ret = BaudRate230400
	case strings.EqualFold(value, "460800"):
		ret = BaudRate460800
	case strings.EqualFold(value, "921600"):
		ret = BaudRate921600
	default:
		err = fmt.Errorf("%w: %q", ErrUnknownEnum, value)
	}
	return ret, err
}

// String returns the decimal baud value.
// It satisfies fmt.Stringer.
func (g BaudRate) String() string {
	var ret string
	switch g {
	case BaudRate50:
		ret = "50"
	case BaudRate75:
		ret = "75"
	case BaudRate110:
		ret = "110"
	case BaudRate134:
		ret = "134"
	case BaudRate150:
		ret = "150"
	case BaudRate200:
		ret = "200"
	case BaudRate300:
		ret = "300"
	case BaudRate600:
		ret = "600"
	case BaudRate1200:
		ret = "1200"
	case BaudRate1800:
		ret = "1800"
	case BaudRate2400:
		ret = "2400"
	case BaudRate4800:
		ret = "4800"
	case BaudRate9600:
		ret = "9600"
	case BaudRate19200:
		ret = "19200"
	case BaudRate38400:
		ret = "38400"
	case BaudRate57600:
		ret = "57600"
	case BaudRate115200:
		ret = "115200"
	case BaudRate230400:
		ret = "230400"
	case BaudRate460800:
		ret = "460800"
	case BaudRate921600:
		ret = "921600"
	}
	return ret
}

// AllBaudRates returns all defined BaudRate values.
func AllBaudRates() []BaudRate {
	return []BaudRate{
		BaudRate50,
		BaudRate75,
		BaudRate110,
		BaudRate134,
		BaudRate150,
		BaudRate200,
		BaudRate300,
		BaudRate600,
		BaudRate1200,
		BaudRate1800,
		BaudRate2400,
		BaudRate4800,
		BaudRate9600,
		BaudRate19200,
		BaudRate38400,
		BaudRate57600,
		BaudRate115200,
		BaudRate230400,
		BaudRate460800,
		BaudRate921600,
	}
}
