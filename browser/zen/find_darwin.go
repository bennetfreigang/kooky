//go:build darwin && !ios

package zen

import (
	"os"
	"path/filepath"
)

func zenRoots(yield func(string, error) bool) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		_ = yield("", err)
		return
	}

	_ = yield(filepath.Join(configDir, "zen"), nil)
}
