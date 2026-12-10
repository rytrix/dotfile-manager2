package utils

import (
	"os"
	"path/filepath"
	"strings"
)

var ConfigPath string = ""

func fullPath(s string) (string, error) {
	if s == "~" || strings.HasPrefix(s, "~/") {
		home_dir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		s = home_dir + s[1:]
	}

	if filepath.IsAbs(s) {
		return s, nil
	}

	return filepath.Join(ConfigPath, s), nil
}
