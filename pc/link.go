package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

const port = 45151
const size = 2560

var order = binary.BigEndian

func mac(key []byte, parts ...[]byte) []byte {
	m := hmac.New(sha256.New, key)
	for _, p := range parts {
		m.Write(p)
	}
	return m.Sum(nil)
}

type Link struct {
	conn           *net.UDPConn
	salt, key      []byte
	pairing, epoch []byte
	probeLock      sync.Mutex
	pending        []byte
	reset          atomic.Bool
	lastWrite      atomic.Int64
	box            cipher.AEAD
	seq            uint32
	last           atomic.Int64
	ack            atomic.Uint32
	lost           atomic.Uint32
}

func connect(ip string, key []byte) (*Link, error) {
	a := net.ParseIP(ip)
	if a == nil || a.To4() == nil || !(a.IsPrivate() || a.IsLoopback()) {
		return nil, errors.New("enter a private LAN IPv4 address")
	}
	c, e := net.DialUDP("udp4", nil, &net.UDPAddr{IP: a, Port: port})
	if e != nil {
		return nil, e
	}
	l := &Link{conn: c, salt: make([]byte, 16), pairing: append([]byte(nil), key...)}
	if _, e = rand.Read(l.salt); e != nil {
		c.Close()
		return nil, e
	}
	b := make([]byte, 128)
	for i := 0; i < 4; i++ {
		c.SetReadDeadline(time.Now().Add(750 * time.Millisecond))
		c.Write(append([]byte("D51?"), l.salt...))
		n, e := c.Read(b)
		if e != nil || n != 52 || string(b[:4]) != "D51!" || !hmac.Equal(b[20:52], mac(key, b[:20], l.salt)) {
			continue
		}
		l.epoch = append([]byte(nil), b[4:20]...)
		l.key = mac(key, []byte("link"), l.epoch, l.salt)
		block, _ := aes.NewCipher(l.key)
		l.box, _ = cipher.NewGCM(block)
		c.SetReadDeadline(time.Time{})
		l.last.Store(time.Now().UnixMilli())
		l.lastWrite.Store(time.Now().UnixMilli())
		go l.feedback()
		return l, nil
	}
	c.Close()
	return nil, errors.New("pairing failed. Check receiver Start, IP, code and LAN access")
}
func (l *Link) probe() {
	nonce := make([]byte, 16)
	if _, e := rand.Read(nonce); e != nil {
		return
	}
	l.probeLock.Lock()
	l.pending = nonce
	l.probeLock.Unlock()
	l.conn.Write(append([]byte("D51?"), nonce...))
}
func (l *Link) feedback() {
	b := make([]byte, 128)
	for {
		n, e := l.conn.Read(b)
		if e != nil {
			return
		}
		if n == 52 && string(b[:4]) == "D51!" {
			l.probeLock.Lock()
			if l.pending != nil && hmac.Equal(b[20:52], mac(l.pairing, b[:20], l.pending)) {
				l.pending = nil
				l.last.Store(time.Now().UnixMilli())
				if !bytes.Equal(b[4:20], l.epoch) {
					l.reset.Store(true)
				}
			}
			l.probeLock.Unlock()
			continue
		}
		if n != 44 || string(b[:4]) != "D51+" || !hmac.Equal(b[12:n], mac(l.key, b[:12])) {
			continue
		}
		seq := order.Uint32(b[4:8])
		if seq <= l.ack.Load() {
			continue
		}
		l.ack.Store(seq)
		l.lost.Store(order.Uint32(b[8:12]))
		l.lastWrite.Store(time.Now().UnixMilli())
		l.last.Store(time.Now().UnixMilli())
	}
}
func valid(b []byte) bool {
	return len(b) == size && bytes.Equal(b[:2], []byte{11, 119}) && b[4] == 36 && b[6]&0xe1 == 0xe1
}
func (l *Link) send(b []byte) error {
	if !valid(b) {
		return fmt.Errorf("invalid AC3 frame, expected 48 kHz 5.1 at 640 kbps")
	}
	if l.seq >= 0x3fffffff {
		return errors.New("restart session")
	}
	for i := 0; i < 2; i++ {
		p := make([]byte, 20, 1316)
		copy(p, l.salt)
		order.PutUint32(p[16:], 2*l.seq+uint32(i))
		nonce := make([]byte, 12)
		copy(nonce[8:], p[16:])
		p = l.box.Seal(p, nonce, b[i*1280:(i+1)*1280], p[:20])
		if _, e := l.conn.Write(p); e != nil {
			return e
		}
	}
	l.seq++
	return nil
}
