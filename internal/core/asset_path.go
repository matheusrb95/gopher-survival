package core

import (
	"os"
	"path/filepath"
)

func ResolveAssetPath(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}

	dir, err := os.Getwd()
	if err != nil {
		return rel
	}

	rel = filepath.FromSlash(rel)
	for {
		candidate := filepath.Join(dir, rel)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return rel
}
