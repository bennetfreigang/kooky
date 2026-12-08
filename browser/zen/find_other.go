//go:build !darwin || ios

package zen

import "errors"

func zenRoots(yield func(string, error) bool) {
	_ = yield("", errors.New(
		"Zen profile discovery is only supported on macOS",
	))
}
