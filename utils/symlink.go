package utils

import "os"
import "fmt"

func Symlink(src string, dst string, dryrun bool) error {
	// Check if the dst is a symlink
	info, err := os.Lstat(dst)

	// If dst does exist and it's a symlink, remove the symlink
	// If Lstat returns an error, the file doesn't exist
	if err == nil {
		if info.Mode() & os.ModeSymlink == 0 {
			err := os.Remove(dst)
			if err != nil {
				return err
			}
		}
	}

	if dryrun {
		fmt.Printf("Symlinking (src)\"%s\" to (dst)\"%s\"\n", src, dst)
	} else {
		err = os.Symlink(src, dst)
		if err != nil {
			return err
		}
	}

	return nil 
}

