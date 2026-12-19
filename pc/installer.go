package main

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const wheelURL = "https://files.pythonhosted.org/packages/2c/c6/fa760e12a2483469e2bf5058c5faff664acf66cadb4df2ad6205b016a73d/imageio_ffmpeg-0.6.0-py3-none-win_amd64.whl"
const archiveHash = "02fa47c83703c37df6bfe4896aab339013f62bf02c5ebf2dce6da56af04ffc0a"
const binHash = "2ce797a0f88d7f067180338fb227f7b1928ea727bd9a4d7a1d022f7c52af71a3"

func installEncoder() error {
	if _, e := os.Stat(filepath.Join(exeDir(), "ffmpeg.exe")); e == nil {
		return fmt.Errorf("ffmpeg.exe already exists. Choose 3 to check it.")
	}
	fmt.Println("Optional download from PyPI: imageio-ffmpeg 0.6.0 for Windows x64 (31 MB).")
	fmt.Println("Extract FFmpeg 7.1 beside this program. No system settings will change.")
	if ask("Download and verify? Type YES to continue: ") != "YES" {
		return nil
	}
	cl := http.Client{Timeout: 5 * time.Minute}
	r, e := cl.Get(wheelURL)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("download: %s", r.Status)
	}
	if e = unpack(r.Body, exeDir()); e != nil {
		return e
	}
	fmt.Println("Saved verified ffmpeg.exe.")
	return self()
}

func unpack(in io.Reader, dir string) error {
	z, e := os.CreateTemp(dir, "encoder-*.zip")
	if e != nil {
		return e
	}
	defer os.Remove(z.Name())
	defer z.Close()
	hash := sha256.New()
	n, e := io.Copy(io.MultiWriter(z, hash), io.LimitReader(in, 31246825))
	if e != nil {
		return e
	}
	if n != 31246824 || fmt.Sprintf("%x", hash.Sum(nil)) != archiveHash {
		return fmt.Errorf("download size or SHA-256 mismatch")
	}
	zr, e := zip.NewReader(z, n)
	if e != nil {
		return e
	}
	for _, f := range zr.File {
		if f.Name != "imageio_ffmpeg/binaries/ffmpeg-win-x86_64-v7.1.exe" {
			continue
		}
		r, e := f.Open()
		if e != nil {
			return e
		}
		defer r.Close()
		out, e := os.CreateTemp(dir, "ffmpeg-*.tmp")
		if e != nil {
			return e
		}
		defer os.Remove(out.Name())
		hash.Reset()
		_, e = io.Copy(io.MultiWriter(out, hash), r)
		closeErr := out.Close()
		if e != nil {
			return e
		}
		if closeErr != nil {
			return closeErr
		}
		if fmt.Sprintf("%x", hash.Sum(nil)) != binHash {
			return fmt.Errorf("FFmpeg SHA-256 mismatch")
		}
		dest := filepath.Join(dir, "ffmpeg.exe")
		if _, err := os.Lstat(dest); !os.IsNotExist(err) {
			return fmt.Errorf("destination exists or is inaccessible")
		}
		return os.Rename(out.Name(), dest)
	}
	return fmt.Errorf("encoder missing in archive")
}
