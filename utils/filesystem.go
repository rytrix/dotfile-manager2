package utils

import (
	"os"
	"path/filepath"
	"strings"
)

var ConfigPath string = ""

func fullPath(s string) (string, error) {
	if s == "~" || strings.HasPrefix(s, "~/") {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		s = homeDir + s[1:]
	}

	if filepath.IsAbs(s) {
		return filepath.Clean(s), nil
	}

	return filepath.Join(ConfigPath, s), nil
}
