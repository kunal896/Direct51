package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"net"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

// A local simulated audio receiver that can change its epoch and withhold
// playback confirmations independently of the network.
func TestIdleReconnect(t *testing.T) {
	if os.Getenv("PEER") != "" {
		t.Skip("Java receiver owns the test port")
	}
	c, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	key := make([]byte, 16)
	var epoch atomic.Uint32
	epoch.Store(1)
	var silences, real, hellos, noACK atomic.Uint32
	ready := make(chan struct{})
	go func() {
		defer close(ready)
		buf := make([]byte, 1500)
		for {
			n, addr, e := c.ReadFromUDP(buf)
			if e != nil {
				return
			}
			ep := make([]byte, 16)
			order.PutUint32(ep, epoch.Load())
			if n == 20 && string(buf[:4]) == "D51?" {
				h := append([]byte("D51!"), ep...)
				c.WriteToUDP(append(h, mac(key, h, buf[4:20])...), addr)
				hellos.Add(1)
				continue
			}
			if n != 1316 {
				continue
			}
			session := mac(key, []byte("link"), ep, buf[:16])
			block, _ := aes.NewCipher(session)
			gcm, _ := cipher.NewGCM(block)
			nonce := make([]byte, 12)
			copy(nonce[8:], buf[16:20])
			data, e := gcm.Open(nil, nonce, buf[20:n], buf[:20])
			if e != nil {
				continue
			}
			seq := order.Uint32(buf[16:20])
			if seq%2 == 0 {
				if bytes.Equal(data, silence[:1280]) {
					silences.Add(1)
				} else if bytes.Equal(data, clip[:1280]) {
					real.Add(1)
				}
			}
			if noACK.Load() == 0 {
				h := make([]byte, 12)
				copy(h, "D51+")
				order.PutUint32(h[4:], seq/2+1)
				c.WriteToUDP(append(h, mac(session, h)...), addr)
			}
		}
	}()
	l, e := connect("127.0.0.1", key)
	if e != nil {
		t.Fatal(e)
	}

	stop := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())

	frames := make(chan []byte, 5)
	fail := make(chan error, 1)
	var drops atomic.Uint32
	source := &Source{}
	result := make(chan error, 1)
	streamDone := make(chan struct{})
	go func() {
		defer close(streamDone)
		result <- stream(ctx, &l, "127.0.0.1", key, source, frames, fail, stop, &drops)
	}()
	defer func() { cancel(); <-streamDone; l.conn.Close(); c.Close(); <-ready }()
	wait := func(pred func() bool, d time.Duration) {
		deadline := time.Now().Add(d)
		for !pred() {
			if time.Now().After(deadline) {
				t.Fatal("timed out")
			}
			time.Sleep(time.Millisecond * 25)
		}
	}
	wait(func() bool { return silences.Load() >= 5 }, time.Second)
	frames <- clip[:size]
	wait(func() bool { return real.Load() >= 1 }, time.Second)
	// No writes: fresh challenge proves receiver is still listening.
	noACK.Store(1)
	oldHello := hellos.Load()
	wait(func() bool { return hellos.Load() > oldHello }, 6*time.Second)
	time.Sleep(200 * time.Millisecond)
	// Rotate receiver epoch: probe forces a new authenticated session.
	epoch.Store(2)
	noACK.Store(0)
	oldSilence := silences.Load()
	wait(func() bool { return hellos.Load() >= oldHello+2 && silences.Load() > oldSilence+4 }, 8*time.Second)
	close(stop)
	select {
	case e := <-result:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("stop did not finish")
	}
}
