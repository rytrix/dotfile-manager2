package utils

import (
	"fmt"
	"os"
	"path/filepath"
)

func Symlink(src string, dst string, dryrun bool) error {
	src, err := fullPath(src)
	if err != nil {
		return err
	}
	dst, err = fullPath(dst)
	if err != nil {
		return err
	}

	if dryrun {
		fmt.Printf("Symlinking (src)\"%s\" to (dst)\"%s\"\n", src, dst)
		return nil
	}

	err = os.MkdirAll(filepath.Dir(dst), 0700)
	if err != nil {
		return err
	}

	// Check if the dst is a symlink
	info, err := os.Lstat(dst)

	// If dst does exist and it's a symlink, remove the symlink
	// If Lstat returns an error, the file doesn't exist
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			err := os.Remove(dst)
			if err != nil {
				return err
			}
		}
	}

	err = os.Symlink(src, dst)
	if err != nil {
		return err
	}

	return nil
}

func RemoveSymlink(dst string, dryrun bool) error {
	dst, err := fullPath(dst)
	if err != nil {
		return err
	}

	if dryrun {
		fmt.Printf("Removing symlink \"%s\"\n", dst)
		return nil
	}

	// Check if the dst is a symlink
	info, err := os.Lstat(dst)

	// If dst does exist and it's a symlink, remove the symlink
	// If Lstat returns an error, the file doesn't exist
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			err := os.Remove(dst)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
