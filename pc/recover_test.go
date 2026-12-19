package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRecovery(t *testing.T) {
	transient := errors.New("device invalidated")
	permanent := errors.New("bad format")
	attempts, reports := 0, 0
	var previous context.Context
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	e := recoverCapture(ctx, time.Millisecond, func(c context.Context) error {
		if previous != nil && previous.Err() == nil {
			t.Fatal("previous capture not cancelled")
		}
		previous = c
		attempts++
		if attempts <= 2 {
			return transient
		}
		return permanent
	}, func(e error) bool { return errors.Is(e, transient) }, func(e error) { reports++ })
	if e != permanent || attempts != 3 || reports != 2 {
		t.Fatal(e, attempts, reports)
	}
	cancelCtx, stop := context.WithCancel(context.Background())
	e = recoverCapture(cancelCtx, time.Hour, func(c context.Context) error { return transient }, func(e error) bool { return true }, func(e error) { stop() })
	if e != nil {
		t.Fatal(e)
	}
	for _, hr := range []uint32{0x88890004, 0x88890026, 0x88890010, 0x8889000a} {
		if !recoverableHRESULT(hr) {
			t.Fatal(hr)
		}
	}
	if recoverableHRESULT(0x88890008) {
		t.Fatal("unsupported format retried")
	}
}
func TestSavedPair(t *testing.T) {
	key := make([]byte, 16)
	ip, k, e := choosePair(func() (string, []byte) { return "192.168.1.8", key }, func() (string, []byte, error) { t.Fatal("saved pairing prompted"); return "", nil, nil })
	if e != nil || ip != "192.168.1.8" || len(k) != 16 {
		t.Fatal(ip, e)
	}
	called := false
	_, _, e = choosePair(func() (string, []byte) { return "", nil }, func() (string, []byte, error) { called = true; return "192.168.1.8", key, nil })
	if e != nil || !called {
		t.Fatal("first pairing skipped", e)
	}
}
