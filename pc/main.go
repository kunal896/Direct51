package main

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed channels.ac3
var clip []byte

//go:embed silent.ac3
var silence []byte
var input = bufio.NewReader(os.Stdin)

func ask(q string) string {
	fmt.Print(q)
	s, e := input.ReadString('\n')
	if e != nil && s == "" {
		os.Exit(0)
	}
	return strings.TrimSpace(s)
}
func main() {
	runtime.LockOSThread()
	fmt.Println("\n  DIRECT 5.1 v1.1.1   /   PC to optical audio\n  Local network only    48 kHz    Dolby Digital 448 kbps")
	if len(os.Args) > 1 && os.Args[1] == "--self-test" {
		if e := self(); e != nil {
			fmt.Println(e)
			os.Exit(1)
		}
		return
	}
	for {
		fmt.Println("  1   Speaker check   /   loop six generated speaker tones\n  2   Live audio      /   capture a Windows 5.1 output\n  3   Local check     /   verify audio files and encoder\n  4   Install FFmpeg (optional download for live audio)\n  5   Change saved receiver\n  Q   Quit")
		mode := ask("\nChoose: ")
		if strings.EqualFold(mode, "q") {
			return
		}
		if mode == "4" {
			if e := installEncoder(); e != nil {
				fmt.Println(e)
			}
			continue
		}
		if mode == "5" {
			ip, key, e := enterPair()
			if e == nil {
				var l *Link
				l, e = connect(ip, key)
				if e == nil {
					l.conn.Close()
					e = savePair(ip, key)
					if e == nil {
						fmt.Println("Receiver saved.")
					}
				}
			}
			if e != nil {
				fmt.Println("Could not change receiver:", e)
			}
			continue
		}
		if mode == "3" {
			if e := self(); e != nil {
				fmt.Println(e)
			}
			continue
		}
		if mode != "1" && mode != "2" {
			continue
		}
		if e := start(mode); e != nil {
			fmt.Println("\nStopped:", e)
		}
	}
}
func start(mode string) error {
	var source *Source
	var err error
	if mode == "2" {
		source, err = selectSource()
		if err != nil {
			return err
		}
		defer source.Close()
	}
	ip, key, err := pair()
	if err != nil {
		return err
	}
	fmt.Printf("Contacting %s ...\n", ip)
	l, err := connect(ip, key)
	if err != nil {
		return fmt.Errorf("%w. For a changed IP or key, choose option 5", err)
	}
	defer func() { l.conn.Close() }()
	if err = savePair(ip, key); err != nil {
		fmt.Println("Paired, but could not save receiver:", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	frames := make(chan []byte, 5)
	failure := make(chan error, 1)
	var drops atomic.Uint32
	if source != nil {
		if err = source.Begin(ctx, frames, failure, &drops); err != nil {
			return err
		}
	}
	fmt.Println("Paired. Press Enter to stop. Keep the receiver and its HDMI display connected.")
	stop := make(chan struct{})
	go func() { input.ReadString('\n'); close(stop) }()
	e := stream(ctx, &l, ip, key, source, frames, failure, stop, &drops)
	cancel()
	if e != nil {
		fmt.Println("\n", e, "\nPress Enter to return.")
		<-stop
	}
	fmt.Println("\nSession ended.")
	return nil
}
func drain(ch chan []byte) {
	for {
		select {
		case <-ch:
		default:
			return
		}
	}
}
func stream(ctx context.Context, lp **Link, ip string, key []byte, source *Source, frames chan []byte, failure chan error, stop chan struct{}, drops *atomic.Uint32) error {
	count := 0
	t := time.NewTicker(32 * time.Millisecond)
	defer t.Stop()
	status := time.Now()
	lastPCM := time.Now()
	lastProbe := time.Now()
	for {
		var f []byte
		select {
		case <-stop:
			return nil
		case <-ctx.Done():
			return nil
		case e := <-failure:
			return e
		case f = <-frames:
			lastPCM = time.Now()
		case <-t.C:
			if source == nil {
				off := (count % (len(clip) / size)) * size
				f = clip[off : off+size]
			} else if time.Since(lastPCM) >= 96*time.Millisecond {
				// Keep the optical stream alive while WASAPI or its encoder is unavailable.
				f = silence
			}
		}
		l := *lp
		var err error
		if f != nil {
			err = l.send(f)
			count++
		}
		now := time.Now()
		if now.Sub(lastProbe) >= 2*time.Second && now.UnixMilli()-l.lastWrite.Load() > 3000 {
			l.probe()
			lastProbe = now
		}
		if err != nil || l.reset.Load() || now.UnixMilli()-l.last.Load() > 8000 {
			fmt.Println("\nReceiver unavailable. Reconnecting automatically (Enter to stop)...")
			l.conn.Close()
			for {
				select {
				case <-stop:
					return nil
				case <-ctx.Done():
					return nil
				case e := <-failure:
					return e
				default:
				}
				next, e := connect(ip, key)
				if e == nil {
					*lp = next
					l = next
					lastProbe = time.Now()
					drain(frames)
					fmt.Println("Receiver connected again.")
					break
				}
				select {
				case <-stop:
					return nil
				case <-ctx.Done():
					return nil
				case <-time.After(time.Second):
				}
			}
		}
		if time.Since(status) > time.Second {
			status = time.Now()
			peak := ""
			if source != nil {
				peak = fmt.Sprintf("  PCM peak %3d%%", source.peak.Swap(0))
			}
			state := ""
			if status.UnixMilli()-l.lastWrite.Load() > 3000 {
				state = "  |  Waiting for receiver audio output"
			}
			fmt.Printf("\rSent %d  |  Box wrote through %d  |  Missing %d  |  PC drops %d%s%s      ", l.seq, l.ack.Load(), l.lost.Load(), drops.Load(), peak, state)
		}
	}
}
func pair() (string, []byte, error) { return choosePair(loadPair, enterPair) }
func choosePair(load func() (string, []byte), enter func() (string, []byte, error)) (string, []byte, error) {
	ip, k := load()
	if ip != "" && len(k) == 16 {
		fmt.Println("Using saved receiver", ip, "(option 5 to change).")
		return ip, k, nil
	}
	return enter()
}
func enterPair() (string, []byte, error) {
	ip := ask("Receiver IPv4 address: ")
	s := strings.NewReplacer("-", "", " ", "").Replace(ask("Receiver key (32 hex digits, keep private): "))
	k, e := hex.DecodeString(s)
	if e != nil || len(k) != 16 {
		return "", nil, errors.New("expected 32 hexadecimal digits")
	}
	return ip, k, nil
}
func exeDir() string { p, _ := os.Executable(); return filepath.Dir(p) }
func encoder() (string, error) {
	for _, name := range []string{"ffmpeg.exe", "ffmpeg"} {
		p := filepath.Join(exeDir(), name)
		if _, e := os.Stat(p); e == nil {
			return p, nil
		}
	}
	if p, e := exec.LookPath("ffmpeg"); e == nil {
		return p, nil
	}
	return "", errors.New("FFmpeg missing. Choose 4 or place ffmpeg.exe beside Direct51.exe")
}

// Give the WAV demuxer a small, sample-aligned read size. FFmpeg 7 groups
// raw PCM into 4096-sample reads (~85 ms at 48 kHz) without this.
func waveHeader(format string, rate int, layout string) []byte {
	var b bytes.Buffer
	put := func(x any) { binary.Write(&b, binary.LittleEndian, x) }
	bits, tag, mask := uint16(32), uint32(1), uint32(0x3f)
	if format == "f32le" {
		tag = 3
	}
	if format == "s16le" {
		bits = 16
	}
	if layout == "5.1(side)" {
		mask = 0x60f
	}
	align := bits / 8 * 6
	b.WriteString("RIFF")
	put(uint32(0xffffffff))
	b.WriteString("WAVEfmt ")
	put(uint32(40))
	put(uint16(0xfffe))
	put(uint16(6))
	put(uint32(rate))
	put(uint32(rate) * uint32(align))
	put(align)
	put(bits)
	put(uint16(22))
	put(bits)
	put(mask)
	put(tag)
	b.Write([]byte{0, 0, 16, 0, 128, 0, 0, 170, 0, 56, 155, 113})
	b.WriteString("data")
	put(uint32(0xffffffff))
	return b.Bytes()
}
func encoderArgs() []string {
	return []string{"-hide_banner", "-loglevel", "error", "-nostdin", "-probesize", "32", "-analyzeduration", "0", "-f", "wav", "-ignore_length", "1", "-max_size", "6144", "-i", "pipe:0", "-filter_threads", "1", "-c:a", "ac3", "-b:a", "448k", "-ar", "48000", "-flush_packets", "1", "-f", "ac3", "pipe:1"}
}
func self() error {
	if !valid(silence) || len(clip)%size != 0 {
		return errors.New("invalid test assets")
	}
	for i := 0; i < len(clip); i += size {
		if !valid(clip[i : i+size]) {
			return fmt.Errorf("bad frame %d", i/size)
		}
	}
	fmt.Printf("Verified %d complete AC3 frames.\n", len(clip)/size)
	exe, e := encoder()
	if e != nil {
		return e
	}
	c := exec.Command(exe, encoderArgs()...)
	c.Stdin = bytes.NewReader(append(waveHeader("f32le", 48000, "5.1(side)"), make([]byte, 1536*24*4)...))
	c.Stderr = os.Stderr
	b, e := c.Output()
	if e != nil {
		return e
	}
	if len(b) != 4*size || !valid(b[:size]) {
		return fmt.Errorf("unexpected encoded size or format %d", len(b))
	}
	fmt.Println("FFmpeg passed the six-channel encoding check.")
	return nil
}
func encode(ctx context.Context, source *Source, frames chan []byte, fail chan error, drops *atomic.Uint32) (chan []byte, error) {
	pcm, _, e := encodeManaged(ctx, source, frames, fail, drops)
	return pcm, e
}
func encodeManaged(ctx context.Context, source *Source, frames chan []byte, fail chan error, drops *atomic.Uint32) (chan []byte, <-chan struct{}, error) {
	path, e := encoder()
	if e != nil {
		return nil, nil, e
	}
	c := exec.CommandContext(ctx, path, encoderArgs()...)
	c.Stderr = os.Stderr
	w, e := c.StdinPipe()
	if e != nil {
		return nil, nil, e
	}
	r, e := c.StdoutPipe()
	if e != nil {
		return nil, nil, e
	}
	if e = c.Start(); e != nil {
		return nil, nil, e
	}
	pcm := make(chan []byte, 8)
	done := make(chan struct{})
	writerDone := make(chan struct{})
	header := waveHeader(source.format, source.rate, source.layout)
	go func() {
		defer close(writerDone)
		defer w.Close()
		if _, err := w.Write(header); err != nil {
			return
		}
		for {
			select {
			case b := <-pcm:
				if _, e := w.Write(b); e != nil {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		defer close(done)
		defer func() { c.Wait(); <-writerDone }()
		for {
			b := make([]byte, size)
			_, e := io.ReadFull(r, b)
			if e != nil {
				select {
				case fail <- fmt.Errorf("encoder stopped: %w", e):
				default:
				}
				return
			}
			select {
			case <-ctx.Done():
				return
			case frames <- b:
			default:
				drops.Add(1)
			}
		}
	}()
	return pcm, done, nil
}
