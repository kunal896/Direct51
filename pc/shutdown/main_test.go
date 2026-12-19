package main

import (
	"errors"
	"strings"
	"testing"
)

func TestShutdown(t *testing.T) {
	for _, tc := range []struct {
		ip, model, state, help string
		confirm, expect        bool
	}{
		{"192.168.1.8", "MIBOX4", "device", "svc power shutdown", true, true},
		{"192.168.1.8", "MIBOX4", "device", "svc power shutdown", false, false},
		{"192.168.1.8", "phone", "device", "svc power shutdown", true, false},
		{"192.168.1.8", "MIBOX4", "unauthorized", "svc power shutdown", true, false},
		{"192.168.1.8", "MIBOX4", "device", "svc power reboot", true, false},
		{"8.8.8.8", "MIBOX4", "device", "svc power shutdown", true, false}} {
		count := 0
		run := func(args ...string) (string, error) {
			if args[0] == "connect" {
				return "", nil
			}
			if args[0] != "-s" || args[1] != "192.168.1.8:5555" {
				t.Fatal(args)
			}
			switch strings.Join(args[2:], " ") {
			case "get-state":
				return tc.state, nil
			case "shell getprop ro.product.model":
				return tc.model, nil
			case "shell svc power":
				return tc.help, nil
			case "shell svc power shutdown":
				count++
				return "", nil
			}
			return "", errors.New("unexpected")
		}
		check(tc.ip, run, func(string) bool { return tc.confirm })
		if (count == 1) != tc.expect || count > 1 {
			t.Fatal(tc, count)
		}
	}
}
