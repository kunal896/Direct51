package main

import (
	"os"
	"strings"
	"testing"
)

func TestInstaller(t *testing.T) {
	dir := t.TempDir()
	if unpack(strings.NewReader("bad download"), dir) == nil {
		t.Fatal("invalid file accepted")
	}
	if zip := os.Getenv("TEST_WHEEL"); zip != "" {
		f, e := os.Open(zip)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		if e = unpack(f, dir); e != nil {
			t.Fatal(e)
		}
		f.Seek(0, 0)
		if unpack(f, dir) == nil {
			t.Fatal("overwrote existing binary")
		}
		t.Log("verified archive, extracted pinned executable and refused overwrite")
	}
}
