package main

import (
	"context"
	"time"
)

// Retry only errors classified as temporary by the platform. Each attempt
// returns after releasing its resources before a new one starts.
func recoverCapture(ctx context.Context, delay time.Duration, capture func(context.Context) error,
	retry func(error) bool, waiting func(error)) error {
	for ctx.Err() == nil {
		attempt, cancel := context.WithCancel(ctx)
		err := capture(attempt)
		cancel()
		if ctx.Err() != nil || err == nil {
			return nil
		}
		if !retry(err) {
			return err
		}
		waiting(err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
	}
	return nil
}

func hresultName(hr uint32) string {
	switch hr {
	case 0x88890004:
		return "AUDCLNT_E_DEVICE_INVALIDATED"
	case 0x88890026:
		return "AUDCLNT_E_RESOURCES_INVALIDATED"
	case 0x88890010:
		return "AUDCLNT_E_SERVICE_NOT_RUNNING"
	case 0x8889000a:
		return "AUDCLNT_E_DEVICE_IN_USE"
	default:
		return ""
	}
}
func recoverableHRESULT(hr uint32) bool { return hresultName(hr) != "" }
