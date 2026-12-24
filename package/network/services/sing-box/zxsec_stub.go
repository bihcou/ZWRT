// Copyright 2026
// SPDX-License-Identifier: BSD-3-Clause
//go:build !(linux && arm64 && !purego)

package gcm

type zxSecState struct{}

func newZXSecState(*GCM) *zxSecState { return nil }

func (*zxSecState) crypt(*GCM, []byte, []byte, []byte, []byte, bool) (bool, bool) {
	return false, false
}
