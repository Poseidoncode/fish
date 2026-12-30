// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"context"
	"errors"
	"syscall/js"
)

const darkQuery = "(prefers-color-scheme: dark)"

// darkMedia returns the browser's media query list for dark mode.
func darkMedia() (js.Value, error) {
	mm := js.Global().Get("matchMedia")
	if mm.Type() != js.TypeFunction {
		return js.Value{}, ErrUnsupported
	}
	q := js.Global().Call("matchMedia", darkQuery)
	if q.Type() != js.TypeObject {
		return js.Value{}, errors.New("fishapp: matchMedia returned no media query list")
	}
	return q, nil
}

func systemDark() (bool, error) {
	q, err := darkMedia()
	if err != nil {
		return false, err
	}
	return q.Get("matches").Truthy(), nil
}

func watchAppearance(ctx context.Context, f func(dark bool)) error {
	q, err := darkMedia()
	if err != nil {
		return err
	}
	changes := make(chan bool, 1)
	cb := js.FuncOf(func(this js.Value, args []js.Value) any {
		dark := q.Get("matches").Truthy()
		if len(args) > 0 && args[0].Type() == js.TypeObject {
			if m := args[0].Get("matches"); m.Type() == js.TypeBoolean {
				dark = m.Bool()
			}
		}
		select {
		case changes <- dark:
		default: // the reader is behind; keep the newest value
			select {
			case <-changes:
			default:
			}
			changes <- dark
		}
		return nil
	})
	defer cb.Release()
	q.Call("addEventListener", "change", cb)
	defer q.Call("removeEventListener", "change", cb)
	dark := q.Get("matches").Truthy()
	f(dark)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case d := <-changes:
			if d != dark {
				dark = d
				f(dark)
			}
		}
	}
}
