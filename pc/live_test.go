//go:build linux

package main

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestLivePipe(t *testing.T) {
	for _, spec := range []*Source{{format: "f32le", rate: 48000, layout: "5.1(side)"}, {format: "s16le", rate: 44100, layout: "5.1"}, {format: "s32le", rate: 96000, layout: "5.1(side)"}} {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		source := &Source{format: spec.format, rate: spec.rate, layout: spec.layout}
		out := make(chan []byte, 5)
		fail := make(chan error, 1)
		var drops atomic.Uint32
		pcm, done, e := encodeManaged(ctx, source, out, fail, &drops)
		if e != nil {
			t.Fatal(e)
		}
		bytes := 24
		if spec.format == "s16le" {
			bytes = 12
		}
		packet := make([]byte, bytes*spec.rate/100)
		tick := time.NewTicker(time.Millisecond * 10)
		var prev time.Time
		var count, n int
		var duration, maxGap time.Duration
		for n < 200 {
			select {
			case e := <-fail:
				t.Fatal(e)
			case <-tick.C:
				select {
				case pcm <- packet:
					n++
				default:
					t.Fatal("queue full")
				}
			case b := <-out:
				if !valid(b) {
					t.Fatal("invalid AC3")
				}
				now := time.Now()
				if count > 6 {
					gap := now.Sub(prev)
					duration += gap
					if gap > maxGap {
						maxGap = gap
					}
				}
				prev = now
				count++
			}
		}
		tick.Stop()
		cancel()
		select {
		case <-done: /* encoder process and its writer exited */
		case <-time.After(2 * time.Second):
			t.Fatal("encoder did not stop")
		}
		t.Log(spec.format, spec.rate, "frames", count, "drops", drops.Load(), "mean interval after warmup", duration/time.Duration(max(1, count-7)), "max", maxGap)
		if drops.Load() != 0 || count < 58 || count > 64 {
			t.Fail()
		}
	}
}
