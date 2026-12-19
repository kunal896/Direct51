package main

import (
	"context"
	"errors"
	"sync/atomic"
)

type Source struct {
	format, layout string
	rate           int
	peak           atomic.Uint32
}

func (s *Source) Close()             {}
func selectSource() (*Source, error) { return nil, errors.New("live capture requires Windows") }
func (s *Source) Begin(context.Context, chan []byte, chan error, *atomic.Uint32) error {
	return errors.New("live capture requires Windows")
}
func loadPair() (string, []byte)    { return "", nil }
func savePair(string, []byte) error { return nil }
