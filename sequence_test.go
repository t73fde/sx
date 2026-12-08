//-----------------------------------------------------------------------------
// Copyright (c) 2026-present Detlef Stern
//
// This file is part of sx.
//
// sx is licensed under the latest version of the EUPL // (European Union
// Public License). Please see file LICENSE.txt for your rights and obligations
// under this license.
//
// SPDX-License-Identifier: EUPL-1.2
// SPDX-FileCopyrightText: 2026-present Detlef Stern
//-----------------------------------------------------------------------------

package sx_test

import (
	"testing"

	"t73f.de/r/sx"
)

func TestGetSequence(t *testing.T) {
	p := sx.Nil()
	seq, isSequence := sx.GetSequence(p)
	if !isSequence {
		t.Error("nil pair should be a sequence")
	} else if !sx.IsNil(seq) {
		t.Error("nil pair should be nil sequence")
	} else if seq != p {
		t.Error("nil pair should be a nil sequence pair")
	}

	list := sx.MakeList(sx.Int64(3), sx.Int64(5), sx.Int64(11))

	testcases := []struct {
		name   string
		obj    sx.Object
		expOK  bool
		expSeq sx.Sequence
		expLen int
	}{
		{name: "untyped-nil", obj: nil, expOK: true, expSeq: sx.Nil(), expLen: 0},
		{name: "Nil()", obj: sx.Nil(), expOK: true, expSeq: sx.Nil(), expLen: 0},
		{name: "list", obj: list, expOK: true, expSeq: list, expLen: 3},
		{name: "non-sequence", obj: sx.Int64(7), expOK: false, expSeq: nil},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			seq, ok := sx.GetSequence(tc.obj)
			if ok != tc.expOK {
				t.Errorf("ok = %v, want %v", ok, tc.expOK)
				return
			}
			if seq != tc.expSeq {
				t.Errorf("seq = %#v, want %#v", seq, tc.expSeq)
				return
			}
			if !ok {
				return
			}
			if seq == nil {
				t.Errorf("seq is a nil interface; method calls would panic")
			} else if got := seq.Length(); got != tc.expLen {
				t.Errorf("Length() = %d, want %d", got, tc.expLen)
			}
		})
	}
}
