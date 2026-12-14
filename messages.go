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
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// English catalog identifiers also provide readable fallback text for unsupported locales.
const (
	msgReceiveCapacity   = "The unread receive buffer capacity was exceeded."
	msgInvalidCapacity   = "The initial receive capacity must be positive and must not exceed the maximum."
	msgSourceRange       = "The source byte range is invalid."
	msgReceiveParameters = "Receive parameters must not be nil."
	msgReceiveCountWait  = "The receive count must be nonnegative and the wait time must be at least -1."
	msgReceiveCondition  = "A receive count, end-of-packet marker, or all-data condition is required."
	msgEmptyPattern      = "An end-of-packet or search pattern must not be empty."
	msgUnsupportedReply  = "Only byte slices and UTF-8 strings are supported as receive replies."
	msgPreviousReply     = "The previous reply does not match the requested reply type."
	msgInvalidParameter  = "Invalid command line parameter: %s."
	msgMissingParameter  = "Missing command line parameter: %c."
	msgInvalidHex        = "The hexadecimal input is invalid."
	msgUnsupportedValue  = "The data type %T is not supported."
	msgShortValue        = "The byte buffer is too short for the requested value."
	msgInvalidSearch     = "The byte search range is invalid."
	msgWaitTime          = "The wait time must be at least -1."
)

func init() {
	translations := map[string]string{
		msgReceiveCapacity:   "Lukemattoman vastaanottopuskurin enimmäiskoko ylittyi.",
		msgInvalidCapacity:   "Vastaanottopuskurin alkukoon on oltava positiivinen ja enintään enimmäiskoko.",
		msgSourceRange:       "Lähdetavujen alue on virheellinen.",
		msgReceiveParameters: "Vastaanottoparametrit eivät saa olla nil.",
		msgReceiveCountWait:  "Vastaanottomäärän on oltava vähintään nolla ja odotusajan vähintään -1.",
		msgReceiveCondition:  "Vastaanotto edellyttää tavumäärää, paketin lopetusmerkkiä tai kaiken datan ehtoa.",
		msgEmptyPattern:      "Paketin lopetusmerkki tai hakumalli ei saa olla tyhjä.",
		msgUnsupportedReply:  "Vastaanoton vastauksena tuetaan vain tavujonoja ja UTF-8-merkkijonoja.",
		msgPreviousReply:     "Aiempi vastaus ei vastaa pyydettyä vastaustyyppiä.",
		msgInvalidParameter:  "Virheellinen komentoriviparametri: %s.",
		msgMissingParameter:  "Puuttuva komentoriviparametri: %c.",
		msgInvalidHex:        "Heksadesimaalinen syöte on virheellinen.",
		msgUnsupportedValue:  "Tietotyyppiä %T ei tueta.",
		msgShortValue:        "Tavupuskuri on liian lyhyt pyydetylle arvolle.",
		msgInvalidSearch:     "Tavuhaun alue on virheellinen.",
		msgWaitTime:          "Odotusajan on oltava vähintään -1.",
	}
	for english, finnish := range translations {
		if err := message.SetString(language.Finnish, english, finnish); err != nil {
			panic(err)
		}
	}
}

// localizedText uses the existing package locale; English resource identifiers are the fallback.
func localizedText(resource string, args ...any) string {
	return message.NewPrinter(Language()).Sprintf(resource, args...)
}

// argumentError preserves error identity while localizing the complete explanatory message.
func argumentError(cause error, resource string, args ...any) error {
	return &localizedDiagnostic{cause: cause, resource: resource, args: args}
}

// localizedDiagnostic keeps error identity separate from its full translated
// sentence, avoiding an untranslated sentinel prefix in user-visible text.
type localizedDiagnostic struct {
	cause    error
	resource string
	args     []any
}

func (e *localizedDiagnostic) Error() string { return localizedText(e.resource, e.args...) }
func (e *localizedDiagnostic) Unwrap() error { return e.cause }
