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

// Package gxcommon provides reusable helpers, configuration types, and
// interfaces that underpin the Gurux media libraries.
//
// The package is intentionally lightweight and exposes:
//
//   - the IGXMedia interface and associated event argument types used by all
//     media implementations (serial, TCP, USB, etc.)
//   - common serial-port enums (BaudRate, Parity, StopBits, Handshake) with parsing and
//     String helpers
//   - tracing and state enums (TraceLevel, TraceTypes, MediaState) plus
//     utilities for working with them
//   - data conversion helpers (ToBytes, ToString, GetType) and a small set of
//     errors used throughout the framework
//   - simple language subscription helpers used for localized messages
//   - bounded FIFO receive storage with context cancellation, packet
//     terminators, peek, partial replies and isolated connection generations
//   - portable Java Common counterparts, including command-line parsing,
//     explicit synchronous scopes and optional context-based media contracts
//
// The package is documented with examples so that `go doc` or `pkg.go.dev` can
// show concrete usage.
package gxcommon
