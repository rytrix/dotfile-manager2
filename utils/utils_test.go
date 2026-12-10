package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFullPath(t *testing.T) {
	t.Setenv("HOME", "/home/test")
	saved := ConfigPath
	ConfigPath = "/cfg/dir"
	t.Cleanup(func() { ConfigPath = saved })

	cases := []struct{ in, want string }{
		{"~", "/home/test"},
		{"~/x", "/home/test/x"},
		{"~/.config/nvim", "/home/test/.config/nvim"},
		{"~/x/", "/home/test/x"}, // trailing slash is dropped
		{"~/", "/home/test"},
		{"/abs//path/", "/abs/path"},
		{"~x", "/cfg/dir/~x"}, // only "~" or "~/" means home
		{"/abs/path", "/abs/path"},
		{"rel/a", "/cfg/dir/rel/a"}, // relative to the config's folder
		{"./rel/a", "/cfg/dir/rel/a"},
		{"../a", "/cfg/a"},
	}
	for _, c := range cases {
		got, err := fullPath(c.in)
		if err != nil {
			t.Errorf("fullPath(%q): %v", c.in, err)
		} else if got != c.want {
			t.Errorf("fullPath(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// paths returns a src and dst inside a fresh temporary folder.
func paths(t *testing.T) (src, dst string) {
	dir := t.TempDir()
	return filepath.Join(dir, "src"), filepath.Join(dir, "dst")
}

func assertLink(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.Readlink(path)
	if err != nil {
		t.Fatalf("%s should be a symlink: %v", path, err)
	}
	if got != want {
		t.Errorf("%s points to %q, want %q", path, got, want)
	}
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Errorf("%s should not exist (err = %v)", path, err)
	}
}

func assertContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s should be a regular file: %v", path, err)
	}
	if string(got) != want {
		t.Errorf("%s contains %q, want %q", path, got, want)
	}
}

func TestSymlinkCreates(t *testing.T) {
	src, dst := paths(t)
	if err := Symlink(src, dst, false); err != nil {
		t.Fatal(err)
	}
	assertLink(t, dst, src)
}

// Missing parent folders of dst are created, private to the user (0700).
func TestSymlinkCreatesParentDirs(t *testing.T) {
	src, dir := paths(t)
	dst := filepath.Join(dir, "a", "b", "dst")
	if err := Symlink(src, dst, false); err != nil {
		t.Fatal(err)
	}
	assertLink(t, dst, src)

	for _, d := range []string{filepath.Join(dir, "a"), filepath.Join(dir, "a", "b")} {
		info, err := os.Stat(d)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm != 0o700 {
			t.Errorf("%s has permissions %o, want 700", d, perm)
		}
	}
}

func TestSymlinkDryRunCreatesNoDirs(t *testing.T) {
	src, dir := paths(t)
	if err := Symlink(src, filepath.Join(dir, "a", "dst"), true); err != nil {
		t.Fatal(err)
	}
	assertMissing(t, dir)
}

func TestSymlinkReplacesExistingSymlink(t *testing.T) {
	src, dst := paths(t)
	if err := os.Symlink("/nowhere", dst); err != nil {
		t.Fatal(err)
	}
	if err := Symlink(src, dst, false); err != nil {
		t.Fatal(err)
	}
	assertLink(t, dst, src)
}

func TestSymlinkKeepsRealFile(t *testing.T) {
	src, dst := paths(t)
	if err := os.WriteFile(dst, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Symlink(src, dst, false); err == nil {
		t.Error("expected an error when dst is a regular file")
	}
	assertContent(t, dst, "mine")
}

func TestSymlinkDryRun(t *testing.T) {
	src, dst := paths(t)
	if err := Symlink(src, dst, true); err != nil {
		t.Fatal(err)
	}
	assertMissing(t, dst)
}

func TestRemoveSymlinkRemoves(t *testing.T) {
	src, dst := paths(t)
	if err := os.Symlink(src, dst); err != nil {
		t.Fatal(err)
	}
	if err := RemoveSymlink(dst, false); err != nil {
		t.Fatal(err)
	}
	assertMissing(t, dst)
}

func TestRemoveSymlinkKeepsRealFile(t *testing.T) {
	_, dst := paths(t)
	if err := os.WriteFile(dst, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RemoveSymlink(dst, false); err != nil {
		t.Fatal(err)
	}
	assertContent(t, dst, "mine")
}

func TestRemoveSymlinkMissingIsFine(t *testing.T) {
	_, dst := paths(t)
	if err := RemoveSymlink(dst, false); err != nil {
		t.Errorf("removing a missing path should not fail: %v", err)
	}
}

func TestRemoveSymlinkDryRun(t *testing.T) {
	src, dst := paths(t)
	if err := os.Symlink(src, dst); err != nil {
		t.Fatal(err)
	}
	if err := RemoveSymlink(dst, true); err != nil {
		t.Fatal(err)
	}
	assertLink(t, dst, src)
}
