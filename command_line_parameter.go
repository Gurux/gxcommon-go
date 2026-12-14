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

import "strings"

// CommandLineParameter represents a parsed short command-line option.
type CommandLineParameter struct {
	// Tag is the option character following '-' or '/'.
	Tag rune
	// Value is nil for a flag; a nonnil pointer may contain an empty argument.
	Value *string
	// Missing reports a required value absent at the end of the argument list.
	Missing bool
}

// String returns the tag, tag=value, or a localized missing-value message.
func (p CommandLineParameter) String() string {
	if p.Missing {
		return localizedText(msgMissingParameter, p.Tag)
	}
	if p.Value == nil {
		return string(p.Tag)
	}
	return string(p.Tag) + "=" + *p.Value
}

// GetParameters parses Java-style short options prefixed by '-' or '/'.
// optionString lists allowed tags; a colon after a tag requires the next
// argument as its value, even if that argument starts with an option prefix.
// As in Java, the first character after the prefix is the tag; subsequent
// characters in the same token do not form additional flags or an inline value.
// An absent required value sets Missing instead of reproducing Java's indexing
// exception. Unknown tags and malformed tokens wrap ErrInvalidArgument.
func GetParameters(args []string, optionString string) ([]CommandLineParameter, error) {
	options := []rune(optionString)
	result := make([]CommandLineParameter, 0, len(args))
	for i := 0; i < len(args); i++ {
		token := []rune(args[i])
		if len(token) < 2 || (token[0] != '-' && token[0] != '/') || token[1] == ':' {
			return nil, argumentError(ErrInvalidArgument, msgInvalidParameter, args[i])
		}
		position := strings.IndexRune(optionString, token[1])
		if position < 0 {
			return nil, argumentError(ErrInvalidArgument, msgInvalidParameter, args[i])
		}
		// Work in runes so non-ASCII option tags are not split by byte offsets.
		optionIndex := 0
		for options[optionIndex] != token[1] {
			optionIndex++
		}
		parameter := CommandLineParameter{Tag: token[1]}
		if optionIndex+1 < len(options) && options[optionIndex+1] == ':' {
			if i+1 == len(args) {
				parameter.Missing = true
			} else {
				i++
				value := args[i]
				parameter.Value = &value
			}
		}
		result = append(result, parameter)
	}
	return result, nil
}
