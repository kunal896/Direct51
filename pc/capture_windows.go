package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-ole/go-ole"
	"github.com/moutend/go-wca/pkg/wca"
	"golang.org/x/sys/windows"
	"math"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

type Source struct {
	format, layout string
	rate           int
	peak           atomic.Uint32
	id             string
	done           chan struct{}
}

func (s *Source) Close() {
	if s.done != nil {
		<-s.done
	}
}
func saved() string {
	dir := os.Getenv("LOCALAPPDATA")
	if dir == "" {
		dir, _ = os.UserConfigDir()
	}
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "Direct51", "pair.bin")
}
func protect(p []byte, store bool) ([]byte, error) {
	if len(p) == 0 {
		return nil, errors.New("empty pairing")
	}
	in := windows.DataBlob{Size: uint32(len(p)), Data: &p[0]}
	var out windows.DataBlob
	var err error
	if store {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	}
	runtime.KeepAlive(p)
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, int(out.Size))...), nil
}
func loadPair() (string, []byte) {
	path := saved()
	if path == "" {
		return "", nil
	}
	b, e := os.ReadFile(path)
	if errors.Is(e, os.ErrNotExist) {
		return "", nil
	}
	if e != nil {
		fmt.Println("Cannot read saved receiver:", e)
		return "", nil
	}
	b, e = protect(b, false)
	if e != nil || len(b) < 17 {
		fmt.Println("Cannot decrypt saved receiver. Pair once again.")
		return "", nil
	}
	ip := string(b[16:])
	if a := net.ParseIP(ip); a == nil || a.To4() == nil || !(a.IsPrivate() || a.IsLoopback()) {
		return "", nil
	}
	return ip, b[:16]
}
func savePair(ip string, k []byte) error {
	path := saved()
	if path == "" {
		return errors.New("Windows user data directory unavailable")
	}
	b, e := protect(append(append([]byte{}, k...), ip...), true)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), "pair-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func enumerate() (*wca.IMMDeviceCollection, uint32, error) {
	var en *wca.IMMDeviceEnumerator
	var col *wca.IMMDeviceCollection
	var n uint32
	if e := wca.CoCreateInstance(wca.CLSID_MMDeviceEnumerator, 0, wca.CLSCTX_ALL, wca.IID_IMMDeviceEnumerator, &en); e != nil {
		return nil, 0, e
	}
	defer en.Release()
	if e := en.EnumAudioEndpoints(wca.ERender, wca.DEVICE_STATE_ACTIVE, &col); e != nil {
		return nil, 0, e
	}
	if e := col.GetCount(&n); e != nil {
		col.Release()
		return nil, 0, e
	}
	return col, n, nil
}
func activate(d *wca.IMMDevice) (*wca.IAudioClient, error) {
	var ac *wca.IAudioClient
	// CLSCTX is a value, not an address.
	hr, _, _ := syscall.SyscallN(d.VTable().Activate, uintptr(unsafe.Pointer(d)), uintptr(unsafe.Pointer(wca.IID_IAudioClient)), wca.CLSCTX_ALL, 0, uintptr(unsafe.Pointer(&ac)))
	if int32(hr) < 0 {
		return nil, ole.NewError(hr)
	}
	return ac, nil
}
func describe(f *wca.WAVEFORMATEX, s *Source) error {
	if f.NChannels != 6 || f.WFormatTag != 65534 || f.CbSize < 22 {
		return fmt.Errorf("%d channels. Choose a Windows 5.1 endpoint", f.NChannels)
	}
	mask := *(*uint32)(unsafe.Add(unsafe.Pointer(f), 20))
	tag := *(*uint32)(unsafe.Add(unsafe.Pointer(f), 24))
	switch mask {
	case 0x3f:
		s.layout = "5.1"
	case 0x60f:
		s.layout = "5.1(side)"
	default:
		return fmt.Errorf("unrecognized channel mask %#x", mask)
	}
	switch {
	case tag == 3 && f.WBitsPerSample == 32:
		s.format = "f32le"
	case tag == 1 && f.WBitsPerSample == 16:
		s.format = "s16le"
	case tag == 1 && f.WBitsPerSample == 32:
		s.format = "s32le"
	default:
		return errors.New("select PCM 16-bit or 32-bit shared mix format")
	}
	s.rate = int(f.NSamplesPerSec)
	if s.rate < 32000 || s.rate > 192000 || f.NBlockAlign != 6*f.WBitsPerSample/8 {
		return errors.New("unsupported mix format")
	}
	return nil
}
func selectSource() (*Source, error) {
	if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
		return nil, err
	}
	defer ole.CoUninitialize()
	c, n, err := enumerate()
	if err != nil {
		return nil, err
	}
	defer c.Release()
	var ids []string
	fmt.Println("Choose the same output your game uses. Configure 5.1 in mmsys.cpl before launching the game.")
	for i := uint32(0); i < n; i++ {
		var d *wca.IMMDevice
		if c.Item(i, &d) != nil {
			continue
		}
		var id string
		if d.GetId(&id) != nil {
			d.Release()
			continue
		}
		name := id
		var ps *wca.IPropertyStore
		if d.OpenPropertyStore(wca.STGM_READ, &ps) == nil {
			var pv wca.PROPVARIANT
			if ps.GetValue(&wca.PKEY_Device_FriendlyName, &pv) == nil && pv.Val != 0 && pv.VT == 31 {
				name = pv.String()
			}
			ps.Release()
		}
		info := "unavailable"
		if ac, e := activate(d); e == nil {
			var f *wca.WAVEFORMATEX
			if ac.GetMixFormat(&f) == nil {
				info = fmt.Sprintf("%d ch / %d Hz", f.NChannels, f.NSamplesPerSec)
				ole.CoTaskMemFree(uintptr(unsafe.Pointer(f)))
			}
			ac.Release()
		}
		d.Release()
		ids = append(ids, id)
		fmt.Printf("  %d   %s   [%s]\n", len(ids), name, info)
	}
	j, _ := strconv.Atoi(ask("Output number: "))
	if j < 1 || j > len(ids) {
		return nil, errors.New("no endpoint selected")
	}
	return &Source{id: ids[j-1]}, nil
}

var endpointMissing = errors.New("selected audio device disconnected")

func transientDevice(e error) bool {
	if errors.Is(e, endpointMissing) {
		return true
	}
	var oleErr *ole.OleError
	return errors.As(e, &oleErr) && recoverableHRESULT(uint32(oleErr.Code()))
}
func audioError(e error) error {
	var oleErr *ole.OleError
	if errors.As(e, &oleErr) {
		hr := uint32(oleErr.Code())
		if name := hresultName(hr); name != "" {
			return fmt.Errorf("%s (0x%08X)", name, hr)
		}
		return fmt.Errorf("WASAPI HRESULT 0x%08X", hr)
	}
	return e
}
func (s *Source) Begin(ctx context.Context, out chan []byte, fail chan error, drops *atomic.Uint32) error {
	if _, e := encoder(); e != nil {
		return e
	}
	s.done = make(chan struct{})
	go func() {
		defer close(s.done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		lastLog := time.Time{}
		e := recoverCapture(ctx, 2*time.Second,
			func(attempt context.Context) error {
				drain(out)
				return s.capture(attempt, out, fail, drops)
			},
			transientDevice,
			func(e error) {
				s.peak.Store(0)
				if time.Since(lastLog) > 8*time.Second {
					fmt.Printf("\n%s. Waiting for the same Windows 5.1 device...\n", audioError(e))
					lastLog = time.Now()
				}
			})
		if e != nil {
			select {
			case fail <- audioError(e):
			default:
			}
		}
	}()
	return nil
}
func (s *Source) capture(ctx context.Context, out chan []byte, fail chan error, drops *atomic.Uint32) error {
	if e := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); e != nil {
		return e
	}
	defer ole.CoUninitialize()
	c, n, e := enumerate()
	if e != nil {
		return e
	}
	defer c.Release()
	var d *wca.IMMDevice
	for i := uint32(0); i < n; i++ {
		var x *wca.IMMDevice
		if c.Item(i, &x) != nil {
			continue
		}
		var id string
		x.GetId(&id)
		if id == s.id {
			d = x
			break
		}
		x.Release()
	}
	if d == nil {
		return endpointMissing
	}
	defer d.Release()
	ac, e := activate(d)
	if e != nil {
		return e
	}
	defer ac.Release()
	var f *wca.WAVEFORMATEX
	if e = ac.GetMixFormat(&f); e != nil {
		return e
	}
	defer ole.CoTaskMemFree(uintptr(unsafe.Pointer(f)))
	if e = describe(f, s); e != nil {
		return e
	}
	if e = ac.Initialize(wca.AUDCLNT_SHAREMODE_SHARED, wca.AUDCLNT_STREAMFLAGS_LOOPBACK, 1000000, 0, f, nil); e != nil {
		return e
	}
	var cap *wca.IAudioCaptureClient
	if e = ac.GetService(wca.IID_IAudioCaptureClient, &cap); e != nil {
		return e
	}
	defer cap.Release()
	if e = ac.Start(); e != nil {
		return e
	}
	defer ac.Stop()
	encoderCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	encoderErr := make(chan error, 1)
	pcm, encoderDone, e := encodeManaged(encoderCtx, s, out, encoderErr, drops)
	if e != nil {
		return e
	}
	defer func() { cancel(); <-encoderDone }()
	fmt.Printf("WASAPI   %s  %s at %d Hz\n", s.layout, s.format, s.rate)
	tick := time.NewTicker(3 * time.Millisecond)
	defer tick.Stop()
	// Loopback stops delivering packets when every application is silent.
	lastPCM := time.Now()
	quiet := make([]byte, (s.rate/100)*int(f.NBlockAlign))

	for {
		select {
		case <-ctx.Done():
			return nil
		case e := <-encoderErr:
			return e
		case <-tick.C:
		}
		for {
			if ctx.Err() != nil {
				return nil
			}
			var n, flags uint32
			var data *byte
			if e = cap.GetNextPacketSize(&n); e != nil {
				return e
			}
			if n == 0 {
				if time.Since(lastPCM) >= 30*time.Millisecond {
					select {
					case pcm <- quiet:
					default:
						drops.Add(1)
					}
					lastPCM = lastPCM.Add(10 * time.Millisecond)
					if time.Since(lastPCM) > 100*time.Millisecond {
						lastPCM = time.Now()
					}
				}
				break
			}
			lastPCM = time.Now()
			if e = cap.GetBuffer(&data, &n, &flags, nil, nil); e != nil {
				return e
			}
			b := make([]byte, int(n)*int(f.NBlockAlign))
			if flags&2 == 0 && data != nil {
				copy(b, unsafe.Slice(data, len(b)))
			}
			if e = cap.ReleaseBuffer(n); e != nil {
				return e
			}
			var max float64
			for i := 0; i < len(b); i += int(f.WBitsPerSample / 8) {
				var x float64
				switch s.format {
				case "f32le":
					x = float64(*(*float32)(unsafe.Pointer(&b[i])))
				case "s16le":
					x = float64(*(*int16)(unsafe.Pointer(&b[i]))) / 32768
				case "s32le":
					x = float64(*(*int32)(unsafe.Pointer(&b[i]))) / 2147483648
				}
				if math.Abs(x) > max {
					max = math.Abs(x)
				}
			}
			if peak := uint32(max * 100); peak > s.peak.Load() {
				s.peak.Store(peak)
			}
			select {
			case pcm <- b:
			default:
				drops.Add(1)
			}
		}
	}
}
