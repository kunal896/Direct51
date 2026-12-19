//go:build windows

package main

import (
	"bytes"
	"os"
	"testing"
)

func TestWindowsProtectedPair(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	key := bytes.Repeat([]byte{0x5a}, 16)
	if e := savePair("192.168.1.2", key); e != nil {
		t.Fatal(e)
	}
	ip, k := loadPair()
	if ip != "192.168.1.2" || !bytes.Equal(key, k) {
		t.Fatal("could not reload")
	}
	raw, e := os.ReadFile(saved())
	if e != nil || bytes.Contains(raw, key) {
		t.Fatal("pairing was not protected", e)
	}
	key2 := bytes.Repeat([]byte{0x1f}, 16)
	if e := savePair("192.168.1.3", key2); e != nil {
		t.Fatal(e)
	}
	ip, k = loadPair()
	if ip != "192.168.1.3" || !bytes.Equal(key2, k) {
		t.Fatal("could not replace saved pairing")
	}
}
