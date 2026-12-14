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

// BaudRateParse is the compatibility form of ParseBaudRate.
//
// Deprecated: Use [ParseBaudRate] instead.
func BaudRateParse(value string) (BaudRate, error) { return ParseBaudRate(value) }

// ParityParse is the compatibility form of ParseParity.
//
// Deprecated: Use [ParseParity] instead.
func ParityParse(value string) (Parity, error) { return ParseParity(value) }

// StopBitsParse is the compatibility form of ParseStopBits.
//
// Deprecated: Use [ParseStopBits] instead.
func StopBitsParse(value string) (StopBits, error) { return ParseStopBits(value) }

// MediaStateParse is the compatibility form of ParseMediaState.
//
// Deprecated: Use [ParseMediaState] instead.
func MediaStateParse(value string) (MediaState, error) { return ParseMediaState(value) }

// TraceLevelParse is the compatibility form of ParseTraceLevel.
//
// Deprecated: Use [ParseTraceLevel] instead.
func TraceLevelParse(value string) (TraceLevel, error) { return ParseTraceLevel(value) }

// TraceTypesParse is the compatibility form of ParseTraceType.
//
// Deprecated: Use [ParseTraceType] instead.
func TraceTypesParse(value string) (TraceType, error) { return ParseTraceType(value) }

// Media is the idiomatic name for the existing shared media interface.
// This alias preserves type identity and all existing interface method names.
type Media = IGXMedia

// TraceType is the singular name for a trace event category.
// It aliases TraceTypes to preserve reflection names and existing type identity.
type TraceType = TraceTypes

const (
	// TraceTypeSent identifies transmitted data.
	TraceTypeSent = TraceTypesSent
	// TraceTypeReceived identifies received data.
	TraceTypeReceived = TraceTypesReceived
	// TraceTypeError identifies an error.
	TraceTypeError = TraceTypesError
	// TraceTypeWarning identifies a warning.
	TraceTypeWarning = TraceTypesWarning
	// TraceTypeInfo identifies an informational event.
	TraceTypeInfo = TraceTypesInfo
)

// AllBaudrate is the compatibility form of AllBaudRates.
//
// Deprecated: Use [AllBaudRates] instead.
func AllBaudrate() []BaudRate { return AllBaudRates() }

// AllParity is the compatibility form of AllParities.
//
// Deprecated: Use [AllParities] instead.
func AllParity() []Parity { return AllParities() }

// AllMediaState is the compatibility form of AllMediaStates.
//
// Deprecated: Use [AllMediaStates] instead.
func AllMediaState() []MediaState { return AllMediaStates() }

// AllTraceLevel is the compatibility form of AllTraceLevels.
//
// Deprecated: Use [AllTraceLevels] instead.
func AllTraceLevel() []TraceLevel { return AllTraceLevels() }
