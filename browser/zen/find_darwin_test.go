//go:build darwin && !ios

package zen

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestZenFindCookieStores(t *testing.T) {
	for _, absolute := range []bool{false, true} {
		name := "relative profile"
		if absolute {
			name = "absolute profile"
		}

		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)

			root := filepath.Join(home, "Library", "Application Support", "zen")
			profilePath := "Profiles/synthetic"
			profileDir := filepath.Join(root, profilePath)
			isRelative := 1
			if absolute {
				profileDir = filepath.Join(t.TempDir(), "custom profile")
				profilePath = profileDir
				isRelative = 0
			}

			for _, dir := range []string{root, profileDir} {
				if err := os.MkdirAll(dir, 0o700); err != nil {
					t.Fatal(err)
				}
			}

			profiles := fmt.Sprintf(`
[Profile0]
Name=Synthetic
IsRelative=%d
Path=%s

[InstallSYNTHETIC]
Default=%s
Locked=1
`, isRelative, profilePath, profilePath)

			err := os.WriteFile(filepath.Join(root, "profiles.ini"), []byte(profiles), 0o600)
			if err != nil {
				t.Fatal(err)
			}

			// Session-store paths resolve to an existing session file. Only its
			// presence is needed here; discovery does not read the file contents.
			sessionFile := filepath.Join(profileDir, "sessionstore.jsonlz4")
			if err := os.WriteFile(sessionFile, nil, 0o600); err != nil {
				t.Fatal(err)
			}

			wantPaths := map[string]bool{
				filepath.Join(profileDir, "cookies.sqlite"): true,
				sessionFile: true,
			}
			found := make(map[string]bool)

			finder := &zenFinder{}
			for store, err := range finder.FindCookieStores() {
				if err != nil {
					t.Error(err)
					continue
				}
				if store == nil {
					t.Error("unexpected nil store")
					continue
				}

				path := store.FilePath()
				if !wantPaths[path] {
					t.Errorf("unexpected store path: %s", path)
				}
				if found[path] {
					t.Errorf("duplicate store path: %s", path)
				}
				found[path] = true

				if store.Browser() != "zen" {
					t.Errorf("browser = %q, want zen", store.Browser())
				}
				if store.Profile() != "Synthetic" {
					t.Errorf("profile = %q, want Synthetic", store.Profile())
				}
				if !store.IsDefaultProfile() {
					t.Error("default profile was not recognized")
				}
				if err := store.Close(); err != nil {
					t.Error(err)
				}
			}

			if len(found) != len(wantPaths) {
				t.Errorf("got %d stores, want %d", len(found), len(wantPaths))
			}
		})
	}
}

func TestZenMissingProfiles(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	finder := &zenFinder{}
	for store, err := range finder.FindCookieStores() {
		t.Errorf("expected no stores; got store %v, error %v", store, err)
		if store != nil {
			_ = store.Close()
		}
	}
}
