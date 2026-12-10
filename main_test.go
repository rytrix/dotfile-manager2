package main

import (
	"errors"
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rytrix/dotfile-manager2/parser"
)

// When this variable is set, the test binary runs the real main() with these
// arguments (one per line) instead of the tests. TestExitCodes uses it to see
// the exit status that main() gives.
const mainArgsEnv = "DOTFILE_MANAGER_TEST_ARGS"

func TestMain(m *testing.M) {
	if args, ok := os.LookupEnv(mainArgsEnv); ok {
		os.Args = append([]string{"dotfile-manager2"}, strings.Split(args, "\n")...)
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

const testConfig = `
[base]
dots/a -> ~/a
./dots/b -> ~/b

[desk inherits base]
dots/c -> ~/c

[laptop]
dots/a -> ~/laptop_a

[x inherits old]
dots/a -> ~/x

[m inherits missing]
dots/a -> ~/m

[loop1 inherits loop2]
[loop2 inherits loop1]
`

type env struct {
	root string // temporary folder holding everything below
	home string // used as $HOME
	repo string // holds the config file and dots/a, dots/b, dots/c
	cfg  string // absolute path of the config file
}

// setup builds a fake home and repo, and changes into an unrelated folder
// ("elsewhere") so tests show that paths don't depend on the working folder.
func setup(t *testing.T) env {
	t.Helper()
	root := t.TempDir()
	e := env{
		root: root,
		home: filepath.Join(root, "home"),
		repo: filepath.Join(root, "repo"),
	}
	e.cfg = filepath.Join(e.repo, "cfg")
	for _, dir := range []string{e.home, filepath.Join(e.repo, "dots"), filepath.Join(root, "elsewhere")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"a", "b", "c"} {
		writeFile(t, e.dot(name), "repo "+name)
	}
	writeFile(t, e.cfg, testConfig)
	t.Setenv("HOME", e.home)
	t.Chdir(filepath.Join(root, "elsewhere"))
	return e
}

func (e env) dot(name string) string  { return filepath.Join(e.repo, "dots", name) }
func (e env) link(name string) string { return filepath.Join(e.home, name) }

// runApp runs the program in-process with the given arguments.
func runApp(t *testing.T, args ...string) error {
	t.Helper()
	savedArgs, savedStdout := os.Args, os.Stdout
	devnull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		os.Args, os.Stdout = savedArgs, savedStdout
		devnull.Close()
	}()

	os.Args = append([]string{"dotfile-manager2"}, args...)
	os.Stdout = devnull // keep the program's progress messages out of test output
	// run() registers its flags on flag.CommandLine, which can only happen once
	// per flag set, so give every run a fresh one.
	flag.CommandLine = flag.NewFlagSet("dotfile-manager2", flag.ContinueOnError)
	flag.CommandLine.SetOutput(io.Discard)
	return run()
}

func mustRun(t *testing.T, args ...string) {
	t.Helper()
	if err := runApp(t, args...); err != nil {
		t.Fatalf("run %v: %v", args, err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertLink(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.Readlink(path)
	if err != nil {
		t.Errorf("%s should be a symlink: %v", path, err)
		return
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
		t.Errorf("%s should be a regular file: %v", path, err)
		return
	}
	if string(got) != want {
		t.Errorf("%s contains %q, want %q", path, got, want)
	}
}

func TestCheckChain(t *testing.T) {
	cfg := &parser.Config{Profiles: map[string]*parser.Section{
		"base": {},
		"desk": {Parent: "base"},
		"top":  {Parent: "desk"},
		"old":  {},
		"x":    {Parent: "old"},
		"y":    {Parent: "x"},
		"m":    {Parent: "missing"},
		"self": {Parent: "self"},
		"l1":   {Parent: "l2"},
		"l2":   {Parent: "l1"},
	}}
	cases := []struct {
		name string
		ok   bool
	}{
		{"base", true},
		{"desk", true},
		{"top", true},
		{"old", false},  // reserved
		{"x", false},    // parent is reserved
		{"y", false},    // grandparent is reserved
		{"m", false},    // parent missing
		{"nope", false}, // section missing
		{"self", false}, // inherits itself
		{"l1", false},   // loop
	}
	for _, c := range cases {
		err := checkChain(cfg, c.name)
		if c.ok && err != nil {
			t.Errorf("checkChain(%q) = %v, want no error", c.name, err)
		}
		if !c.ok && err == nil {
			t.Errorf("checkChain(%q) gave no error, want one", c.name)
		}
	}
}

func TestDryRunChangesNothing(t *testing.T) {
	e := setup(t)
	mustRun(t, "-config", e.cfg, "-deploy", "desk") // dry run is the default
	for _, name := range []string{"a", "b", "c"} {
		assertMissing(t, e.link(name))
	}
	assertMissing(t, e.cfg+".old")
}

func TestDryRunKeepsOldFile(t *testing.T) {
	e := setup(t)
	before := "[old]\n/real -> /deployed\n"
	writeFile(t, e.cfg+".old", before)
	mustRun(t, "-config", e.cfg, "-deploy", "laptop")
	assertContent(t, e.cfg+".old", before)
}

func TestDeployWithInheritance(t *testing.T) {
	e := setup(t)
	mustRun(t, "-config", e.cfg, "-deploy", "desk", "-dryrun=false")
	assertLink(t, e.link("a"), e.dot("a")) // from base, "dots/a"
	assertLink(t, e.link("b"), e.dot("b")) // from base, "./dots/b"
	assertLink(t, e.link("c"), e.dot("c")) // from desk

	old, err := parser.Load(e.cfg + ".old")
	if err != nil {
		t.Fatalf("cfg.old should have been saved: %v", err)
	}
	if n := len(old.Profiles["old"].Entries); n != 3 {
		t.Errorf("cfg.old records %d deployed links, want 3", n)
	}
}

func TestDeployReplacesExistingSymlink(t *testing.T) {
	e := setup(t)
	if err := os.Symlink("/nowhere", e.link("a")); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "-config", e.cfg, "-deploy", "desk", "-dryrun=false")
	assertLink(t, e.link("a"), e.dot("a"))
}

// A real file where a link should go is left alone, and isn't recorded as
// deployed, so a later clean won't touch it either.
func TestDeployKeepsRealFiles(t *testing.T) {
	e := setup(t)
	writeFile(t, e.link("b"), "mine")
	runApp(t, "-config", e.cfg, "-deploy", "desk", "-dryrun=false")
	assertContent(t, e.link("b"), "mine")
	assertLink(t, e.link("a"), e.dot("a"))
	assertLink(t, e.link("c"), e.dot("c"))

	old, err := parser.Load(e.cfg + ".old")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range old.Profiles["old"].Entries {
		if entry.Dst == "~/b" {
			t.Errorf("the link that failed (~/b) was recorded in cfg.old")
		}
	}

	mustRun(t, "-config", e.cfg, "-clean", "desk", "-dryrun=false")
	assertContent(t, e.link("b"), "mine")
}

// Switching profiles removes the previous profile's links first, even when the
// two runs happen from different folders with different relative -config paths.
func TestRedeployCleansPreviousProfile(t *testing.T) {
	e := setup(t)
	mustRun(t, "-config", "../repo/cfg", "-deploy", "desk", "-dryrun=false")
	assertLink(t, e.link("a"), e.dot("a"))

	t.Chdir(e.repo)
	mustRun(t, "-config", "cfg", "-deploy", "laptop", "-dryrun=false")
	for _, name := range []string{"a", "b", "c"} {
		assertMissing(t, e.link(name))
	}
	assertLink(t, e.link("laptop_a"), e.dot("a"))

	// and a second switch, which needs the cfg.old written above
	mustRun(t, "-config", "cfg", "-deploy", "desk", "-dryrun=false")
	assertMissing(t, e.link("laptop_a"))
	assertLink(t, e.link("c"), e.dot("c"))
}

// Bad profiles are refused before anything is cleaned, so existing links survive.
func TestRejectedDeploysKeepLinks(t *testing.T) {
	e := setup(t)
	mustRun(t, "-config", e.cfg, "-deploy", "laptop", "-dryrun=false")

	for _, profile := range []string{"old", "x", "m", "loop1", "nope"} {
		t.Run(profile, func(t *testing.T) {
			if err := runApp(t, "-config", e.cfg, "-deploy", profile, "-dryrun=false"); err == nil {
				t.Errorf("deploying %q should fail", profile)
			}
			assertLink(t, e.link("laptop_a"), e.dot("a"))
		})
	}
}

func TestClean(t *testing.T) {
	e := setup(t)
	mustRun(t, "-config", e.cfg, "-deploy", "desk", "-dryrun=false")

	mustRun(t, "-config", e.cfg, "-clean", "desk") // dry run
	assertLink(t, e.link("a"), e.dot("a"))
	if _, err := os.Stat(e.cfg + ".old"); err != nil {
		t.Errorf("a dry-run clean should keep cfg.old: %v", err)
	}

	mustRun(t, "-config", e.cfg, "-clean", "desk", "-dryrun=false")
	for _, name := range []string{"a", "b", "c"} {
		assertMissing(t, e.link(name))
	}
	assertMissing(t, e.cfg+".old")

	// cleaning again, with no cfg.old left, is not an error
	mustRun(t, "-config", e.cfg, "-clean", "desk", "-dryrun=false")
}

// Cleaning a profile also removes what the last deploy made, even when that
// was a different profile.
func TestCleanAlsoCleansDeployedProfile(t *testing.T) {
	e := setup(t)
	mustRun(t, "-config", e.cfg, "-deploy", "desk", "-dryrun=false")

	mustRun(t, "-config", e.cfg, "-clean", "laptop", "-dryrun=false")
	for _, name := range []string{"a", "b", "c"} {
		assertMissing(t, e.link(name))
	}
	assertMissing(t, e.cfg+".old")
}

func TestCleanRejectsBadChains(t *testing.T) {
	e := setup(t)
	for _, profile := range []string{"x", "m", "loop1", "nope"} {
		if err := runApp(t, "-config", e.cfg, "-clean", profile, "-dryrun=false"); err == nil {
			t.Errorf("cleaning %q should fail", profile)
		}
	}
}

func TestExitCodes(t *testing.T) {
	e := setup(t)
	cases := []struct {
		args []string
		code int
	}{
		{[]string{"-help"}, 0},
		{[]string{"-config", e.cfg, "-profiles"}, 0},
		{[]string{"-config", e.cfg, "-deploy", "desk"}, 0},
		{[]string{"-config", e.cfg, "-deploy", "nope"}, 1},
		{[]string{"-config", e.cfg, "-deploy", "loop1"}, 1},
		{[]string{"-config", filepath.Join(e.root, "missing")}, 1},
	}
	for _, c := range cases {
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(), mainArgsEnv+"="+strings.Join(c.args, "\n"))
		var stderr strings.Builder
		cmd.Stderr = &stderr

		code := 0
		var exitErr *exec.ExitError
		if err := cmd.Run(); errors.As(err, &exitErr) {
			code = exitErr.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}

		if code != c.code {
			t.Errorf("%v: exit code %d, want %d (stderr: %q)", c.args, code, c.code, stderr.String())
		}
		if code == 1 && !strings.HasPrefix(stderr.String(), "Failed to") {
			t.Errorf("%v: error should go to stderr, got %q", c.args, stderr.String())
		}
	}
}
