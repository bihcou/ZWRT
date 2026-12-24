// Copyright 2026
// SPDX-License-Identifier: BSD-3-Clause
//go:build linux && arm64 && !purego

package gcm

import (
	"bytes"
	"crypto/internal/fips140"
	"crypto/internal/fips140/aes"
	"crypto/internal/fips140deps/cpu"
	"encoding/binary"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

const (
	zxSecDevPath     = "/dev/zx279133-sec"
	zxSecIOCInitAren = 0xc0085a02 // _IOWR('Z', 0x02, struct zx_sec_arena_req)
	zxSecIOCAllocSes = 0xc0505a03 // _IOWR('Z', 0x03, struct zx_sec_sess_req)
	zxSecIOCFreeSes  = 0x40045a04 // _IOW('Z', 0x04, __u32)
	zxSecIOCSubOne   = 0xc0405a06 // _IOWR('Z', 0x06, struct zx_sec_op)
	zxSecIOCGetInfo  = 0x80285a01 // _IOR('Z', 0x01, struct zx_sec_info)

	zxSecAlgAES128GCM = 1
	zxSecAlgAES256GCM = 2
	zxSecAlgAES192GCM = 12

	zxSecDirEncrypt = 0
	zxSecDirDecrypt = 1

	zxSecArenaSplitDst = 1 << 0
	zxSecOpCachedDst   = 1 << 1

	zxSecArenaSize   = 2 * 1024 * 1024 // 2 MiB WC mmap arena
	zxSecSlotCount   = 32
	zxSecSlotStride  = zxSecArenaSize / zxSecSlotCount // 64 KiB
	zxSecAADOff      = 0
	zxSecDataOff     = 256
	zxSecMaxAAD      = 128
	zxSecMinPayload  = 256
	zxSecMaxPayload  = 32768
	zxSecMaxSessions = 240
)

var (
	zxSecDetected   sync.Once
	zxSecAllowed    bool
	zxSecDevOnce    sync.Once
	zxSecGlobalDev  *zxSecDevice
	zxSecActiveSess   atomic.Int32
	zxSecSelftestOnce sync.Once
	zxSecSelftestOK   atomic.Bool
	zxSecNotice       sync.Once
)

type zxSecDevice struct {
	fd    int
	arena []byte
	dst   []byte // optional read-only cached dst arena (split mode)
	slots chan uint32
}

func zxSecCompatible(data []byte) bool {
	if len(data) == 0 || data[len(data)-1] != 0 {
		return false
	}
	for _, s := range bytes.Split(data, []byte{0}) {
		switch string(s) {
		case "zte,zx279133", "zte,zx279132":
			return true
		}
	}
	return false
}

func zxSecEnabled() bool {
	zxSecDetected.Do(func() {
		if fips140.Enabled || cpu.ARM64HasAES || os.Getenv("ZXSEC") == "off" || os.Getenv("SINGBOX_NO_HW_SEC") == "1" || os.Getenv("PRISM_NO_HW_SEC") == "1" {
			return
		}
		if _, err := os.Stat(zxSecDevPath); err != nil {
			return
		}
		for _, path := range []string{"/sys/firmware/devicetree/base/compatible", "/proc/device-tree/compatible"} {
			b, err := os.ReadFile(path)
			if err == nil {
				zxSecAllowed = zxSecCompatible(b)
				return
			}
		}
	})
	return zxSecAllowed
}

func zxSecGetDevice() *zxSecDevice {
	zxSecDevOnce.Do(func() {
		fd, err := syscall.Open(zxSecDevPath, syscall.O_RDWR|syscall.O_CLOEXEC, 0)
		if err != nil {
			return
		}
		// Check ABI version == 1 and AES-128-GCM bit (1 << 1)
		var info [40]byte
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), zxSecIOCGetInfo, uintptr(unsafe.Pointer(&info[0])))
		if errno != 0 {
			syscall.Close(fd)
			return
		}
		abi := binary.LittleEndian.Uint32(info[0:4])
		algMask := binary.LittleEndian.Uint64(info[32:40])
		if abi != 1 || (algMask&(1<<zxSecAlgAES128GCM)) == 0 {
			syscall.Close(fd)
			return
		}
		var areq [8]byte
		binary.LittleEndian.PutUint32(areq[0:4], zxSecArenaSize)
		binary.LittleEndian.PutUint32(areq[4:8], zxSecArenaSplitDst)
		split := true
		_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), zxSecIOCInitAren, uintptr(unsafe.Pointer(&areq[0])))
		if errno == syscall.EINVAL {
			// Older kernel without ZX_SEC_ARENA_F_SPLIT_DST: fall back to single WC arena.
			split = false
			binary.LittleEndian.PutUint32(areq[0:4], zxSecArenaSize)
			binary.LittleEndian.PutUint32(areq[4:8], 0)
			_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), zxSecIOCInitAren, uintptr(unsafe.Pointer(&areq[0])))
		}
		if errno != 0 {
			syscall.Close(fd)
			return
		}
		size := int(binary.LittleEndian.Uint32(areq[0:4]))
		if size < zxSecArenaSize {
			syscall.Close(fd)
			return
		}
		arena, err := syscall.Mmap(fd, 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
		if err != nil {
			syscall.Close(fd)
			return
		}
		var dst []byte
		if split {
			dst, err = syscall.Mmap(fd, int64(size), size, syscall.PROT_READ, syscall.MAP_SHARED)
			if err != nil {
				dst = nil
			}
		}
		slots := make(chan uint32, zxSecSlotCount)
		for i := uint32(0); i < zxSecSlotCount; i++ {
			slots <- i
		}
		zxSecGlobalDev = &zxSecDevice{fd: fd, arena: arena, dst: dst, slots: slots}
	})
	return zxSecGlobalDev
}

type zxSecState struct {
	mu       sync.RWMutex
	key      [32]byte
	keyLen   int
	alg      uint32
	sessID   uint32
	hasSess  bool
	disabled bool
	dev      *zxSecDevice
}

func newZXSecState(g *GCM) *zxSecState {
	if g.nonceSize != 12 || g.tagSize != 16 || !zxSecEnabled() {
		return nil
	}
	schedule := aes.EncryptionKeySchedule(&g.cipher)
	keyLen := (len(schedule)/4 - 7) * 4
	var alg uint32
	switch keyLen {
	case 16:
		alg = zxSecAlgAES128GCM
	case 24:
		alg = zxSecAlgAES192GCM
	case 32:
		alg = zxSecAlgAES256GCM
	default:
		return nil
	}
	s := &zxSecState{keyLen: keyLen, alg: alg}
	for i := 0; i < keyLen/4; i++ {
		binary.BigEndian.PutUint32(s.key[i*4:], schedule[i])
	}
	runtime.SetFinalizer(s, func(s *zxSecState) {
		s.close()
		clear(s.key[:])
	})
	return s
}

func (s *zxSecState) close() {
	if s.hasSess && s.dev != nil {
		id := s.sessID
		syscall.Syscall(syscall.SYS_IOCTL, uintptr(s.dev.fd), zxSecIOCFreeSes, uintptr(unsafe.Pointer(&id)))
		s.hasSess = false
		zxSecActiveSess.Add(-1)
	}
}

func (s *zxSecState) ensureSession(g *GCM) bool {
	if s.hasSess {
		return true
	}
	if s.disabled {
		return false
	}
	dev := zxSecGetDevice()
	if dev == nil {
		s.disabled = true
		clear(s.key[:])
		return false
	}
	if zxSecActiveSess.Add(1) > zxSecMaxSessions {
		zxSecActiveSess.Add(-1)
		s.disabled = true
		clear(s.key[:])
		return false
	}
	var req [80]byte
	binary.LittleEndian.PutUint32(req[0:4], s.alg)
	binary.LittleEndian.PutUint32(req[4:8], uint32(s.keyLen))
	copy(req[16:16+s.keyLen], s.key[:s.keyLen])
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(dev.fd), zxSecIOCAllocSes, uintptr(unsafe.Pointer(&req[0])))
	clear(req[16:])
	clear(s.key[:])
	if errno != 0 {
		zxSecActiveSess.Add(-1)
		s.disabled = true
		return false
	}
	s.dev = dev
	s.sessID = binary.LittleEndian.Uint32(req[8:12])
	s.hasSess = true
	zxSecSelftestOnce.Do(func() {
		zxSecSelftestOK.Store(s.selftest(g))
	})
	if !zxSecSelftestOK.Load() {
		s.close()
		s.disabled = true
		return false
	}
	zxSecNotice.Do(func() {
		if dev.dst != nil {
			println("sing-box ZXSEC: ZX279133 /dev/zx279133-sec hardware AES-GCM enabled (split cached-dst)")
		} else {
			println("sing-box ZXSEC: ZX279133 /dev/zx279133-sec hardware AES-GCM enabled (WC arena)")
		}
	})
	return true
}

func (s *zxSecState) submit(nonce, src, aad []byte, decrypt bool, out []byte) (errCode int32, ok bool) {
	slot := <-s.dev.slots
	defer func() { s.dev.slots <- slot }()

	base := int(slot) * zxSecSlotStride
	if len(aad) > 0 {
		copy(s.dev.arena[base+zxSecAADOff:], aad)
	}
	copy(s.dev.arena[base+zxSecDataOff:], src)

	payLen := len(src)
	if decrypt {
		payLen -= 16
	}
	var op [64]byte
	binary.LittleEndian.PutUint32(op[0:4], s.sessID)
	if decrypt {
		op[4] = zxSecDirDecrypt
	} else {
		op[4] = zxSecDirEncrypt
	}
	op[5] = 16
	binary.LittleEndian.PutUint16(op[6:8], uint16(len(aad)))
	binary.LittleEndian.PutUint32(op[8:12], uint32(base+zxSecDataOff))
	binary.LittleEndian.PutUint32(op[16:20], uint32(base+zxSecAADOff))
	binary.LittleEndian.PutUint32(op[20:24], uint32(payLen))
	outBuf := s.dev.arena
	if s.dev.dst != nil {
		binary.LittleEndian.PutUint32(op[12:16], uint32(base+zxSecDataOff))
		binary.LittleEndian.PutUint32(op[24:28], zxSecOpCachedDst)
		outBuf = s.dev.dst
	}
	copy(op[32:44], nonce)

	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(s.dev.fd), zxSecIOCSubOne, uintptr(unsafe.Pointer(&op[0])))
	if errno != 0 {
		return -int32(errno), false
	}
	status := int32(binary.LittleEndian.Uint32(op[28:32]))
	if status != 0 {
		return status, false
	}
	if decrypt {
		copy(out, outBuf[base+zxSecDataOff:base+zxSecDataOff+payLen])
	} else {
		copy(out, outBuf[base+zxSecDataOff:base+zxSecDataOff+payLen+16])
	}
	return 0, true
}

func (s *zxSecState) selftest(g *GCM) bool {
	var nonce [12]byte
	n, _, errno := syscall.Syscall(syscall.SYS_GETRANDOM, uintptr(unsafe.Pointer(&nonce[0])), uintptr(len(nonce)), 0)
	if errno != 0 || n != uintptr(len(nonce)) {
		return false
	}
	aad := []byte("ZXSEC selftest")
	plain := make([]byte, 257)
	for i := range plain {
		plain[i] = byte(i * 7)
	}
	expected := make([]byte, len(plain)+16)
	sealGeneric(expected, g, nonce[:], plain, aad)
	got := make([]byte, len(expected))
	if _, ok := s.submit(nonce[:], plain, aad, false, got); !ok || !bytes.Equal(got, expected) {
		return false
	}
	dec := make([]byte, len(plain))
	if _, ok := s.submit(nonce[:], expected, aad, true, dec); !ok || !bytes.Equal(dec, plain) {
		return false
	}
	expected[len(expected)-1] ^= 1
	st, ok := s.submit(nonce[:], expected, aad, true, dec)
	return !ok && st == -int32(syscall.EBADMSG)
}

func (s *zxSecState) crypt(g *GCM, out, nonce, src, aad []byte, decrypt bool) (handled, valid bool) {
	payLen := len(src)
	if decrypt {
		payLen -= 16
	}
	if payLen < zxSecMinPayload || payLen > zxSecMaxPayload || len(aad) > zxSecMaxAAD || len(nonce) != 12 {
		return false, false
	}
	s.mu.RLock()
	if !s.hasSess {
		s.mu.RUnlock()
		s.mu.Lock()
		if !s.hasSess && !s.ensureSession(g) {
			s.mu.Unlock()
			return false, false
		}
		s.mu.Unlock()
		s.mu.RLock()
	}
	if !s.hasSess {
		s.mu.RUnlock()
		return false, false
	}
	defer runtime.KeepAlive(s)

	st, ok := s.submit(nonce, src, aad, decrypt, out)
	s.mu.RUnlock()
	if ok {
		return true, true
	}
	if decrypt && st == -int32(syscall.EBADMSG) {
		return true, false
	}
	s.mu.Lock()
	s.close()
	s.disabled = true
	s.mu.Unlock()
	return false, false
}
