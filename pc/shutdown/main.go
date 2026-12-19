// Shutdown is intentionally independent of streaming. No automatic device selection.
package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type runner func(...string) (string, error)

func check(ip string, run runner, confirm func(string) bool) error {
	a := net.ParseIP(ip)
	if a == nil || a.To4() == nil || !a.IsPrivate() {
		return fmt.Errorf("enter the Mi Box private IPv4 address only")
	}
	serial := a.String() + ":5555"
	if msg, err := run("connect", serial); err != nil {
		return fmt.Errorf("connect: %s %v", msg, err)
	}
	query := func(args ...string) (string, error) {
		out, err := run(append([]string{"-s", serial}, args...)...)
		return strings.TrimSpace(out), err
	}
	state, err := query("get-state")
	if err != nil || state != "device" {
		return fmt.Errorf("device unavailable or unauthorized. Check ADB debugging and accept the prompt on your box. %s", state)
	}
	model, err := query("shell", "getprop", "ro.product.model")
	if err != nil || strings.ToUpper(strings.ReplaceAll(model, " ", "")) != "MIBOX4" {
		return fmt.Errorf("expected MIBOX4 at %s, found %q. Stopping", serial, model)
	}
	help, _ := query("shell", "svc", "power")
	if !strings.Contains(help, "svc power shutdown") {
		return fmt.Errorf("this device did not advertise shutdown. No action taken. Output: %s", help)
	}
	fmt.Printf("\nVerified %s at %s. Shutdown command advertised.\n", model, serial)
	if !confirm(serial) {
		fmt.Println("Cancelled. No shutdown sent.")
		return nil
	}
	msg, err := query("shell", "svc", "power", "shutdown")
	if err != nil || strings.Contains(strings.ToLower(msg), "failed") || strings.Contains(msg, "Exception") {
		return fmt.Errorf("ADB ended or command failed: %s %v. Check the box before trying again", msg, err)
	}
	fmt.Println("Shutdown requested. Check HDMI signal and LED. ADB cannot verify physical power-off.")
	return nil
}
func main() {
	in := bufio.NewReader(os.Stdin)
	ask := func(s string) string { fmt.Print(s); v, _ := in.ReadString('\n'); return strings.TrimSpace(v) }
	defer func() { ask("\nPress Enter to close.") }()
	exe, _ := os.Executable()
	home, _ := os.UserHomeDir()
	adb := ""
	for _, p := range []string{filepath.Join(filepath.Dir(exe), "adb.exe"), filepath.Join(home, "Desktop", "platform-tools", "adb.exe")} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			adb = p
			break
		}
	}
	if adb == "" {
		adb, _ = exec.LookPath("adb.exe")
	}
	if adb == "" {
		fmt.Println("Place this helper beside adb.exe in your platform-tools folder.")
		return
	}
	fmt.Println("Mi Box 4  /  Orderly shutdown     |     " + adb)
	ip := ask("Mi Box IP (no port): ")
	run := func(args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		b, e := exec.CommandContext(ctx, adb, args...).CombinedOutput()
		return string(b), e
	}
	err := check(ip, run, func(serial string) bool {
		fmt.Println("Stop playback first. Do not interrupt updates. You may need to reconnect power to boot again.")
		return ask("Type OFF to shut down "+serial+" or Enter for check only: ") == "OFF"
	})
	if err != nil {
		fmt.Println(err)
	}
}
