package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestEncoderAndAsset(t *testing.T) {
	if err := self(); err != nil {
		t.Fatal(err)
	}
	// Channel-order regression test. Isolate each channel, encode+decode and check dominant output.
	exe, _ := encoder()
	for _, layout := range []string{"5.1", "5.1(side)"} {
		var pcm bytes.Buffer
		for c := 0; c < 6; c++ {
			for i := 0; i < 1536*8; i++ {
				for j := 0; j < 6; j++ {
					var val float32
					if j == c {
						hz := 440.
						if c == 3 {
							hz = 60
						}
						val = float32(.25 * math.Sin(2*math.Pi*hz*float64(i)/48000))
					}
					binary.Write(&pcm, binary.LittleEndian, val)
				}
			}
		}
		enc := exec.Command(exe, encoderArgs()...)
		enc.Stdin = bytes.NewReader(append(waveHeader("f32le", 48000, layout), pcm.Bytes()...))
		ac, e := enc.Output()
		if e != nil {
			t.Fatal(e)
		}
		dec := exec.Command(exe, "-v", "error", "-f", "ac3", "-i", "pipe:0", "-f", "f32le", "pipe:1")
		dec.Stdin = bytes.NewReader(ac)
		raw, e := dec.Output()
		if e != nil {
			t.Fatal(e)
		}
		for c := 0; c < 6; c++ {
			var p [6]float64
			for i := (8*c + 2) * 1536; i < (8*c+7)*1536; i++ {
				for ch := 0; ch < 6; ch++ {
					v := float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[(6*i+ch)*4:])))
					p[ch] += v * v
				}
			}
			for ch := 0; ch < 6; ch++ {
				if p[c] < 1 || ch != c && p[ch] > .01*p[c] {
					t.Fatal(c, p)
				}
			}
		}
		t.Log(layout, "all 6 channels isolated")
	}
}
func TestPeer(t *testing.T) {
	if os.Getenv("PEER") == "" {
		t.Skip("run via tests/check.sh")
	}
	key := make([]byte, 16)
	key[0] = 1
	if l, e := connect("127.0.0.1", key); e == nil {
		l.conn.Close()
		t.Fatal("accepted wrong key")
	}
	key[0] = 0
	l, e := connect("127.0.0.1", key)
	if e != nil {
		t.Fatal(e)
	}
	defer l.conn.Close()
	// First sample arrives in reverse fragment order, with a tampered copy, a duplicate and an incomplete next frame.
	packet := func(counter uint32) []byte {
		p := make([]byte, 20, 1316)
		copy(p, l.salt)
		order.PutUint32(p[16:], counter)
		nonce := make([]byte, 12)
		copy(nonce[8:], p[16:])
		off := int(counter%2) * 1280
		return l.box.Seal(p, nonce, clip[off:off+1280], p[:20])
	}
	bad := packet(1)
	bad[23] ^= 1
	l.conn.Write(bad)
	l.conn.Write(packet(1))
	l.conn.Write(packet(1))
	l.conn.Write(packet(0))
	l.conn.Write(packet(2))
	l.seq = 2
	step := 32 * time.Millisecond
	if os.Getenv("FAST") != "" {
		step = 4 * time.Millisecond
	}
	tick := time.NewTicker(step)
	defer tick.Stop()
	for i := size; i < len(clip); i += size {
		<-tick.C
		if e := l.send(clip[i : i+size]); e != nil {
			t.Fatal(e)
		}
	}
	time.Sleep(100 * time.Millisecond)
	if l.ack.Load() < uint32(len(clip)/size-16) || l.lost.Load() != 1 {
		t.Fatal(l.ack.Load(), l.lost.Load())
	}
	t.Log("authenticated response through", l.ack.Load())
}
