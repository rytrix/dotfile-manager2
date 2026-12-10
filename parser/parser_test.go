package parser

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// load writes text to a temporary config file and parses it.
func load(t *testing.T, text string) Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cfg")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return cfg
}

func TestLoadSectionsAndInheritance(t *testing.T) {
	cfg := load(t, `[base]
a -> ~/a
b -> ~/b
[empty]
[desk inherits base]
c -> ~/c
`)
	want := map[string]*Section{
		"base":  {Entries: []Entry{{"a", "~/a"}, {"b", "~/b"}}},
		"empty": {},
		"desk":  {Parent: "base", Entries: []Entry{{"c", "~/c"}}},
	}
	if !reflect.DeepEqual(cfg.Profiles, want) {
		t.Errorf("got %+v\nwant %+v", dump(cfg.Profiles), dump(want))
	}
}

// Lines that aren't valid entries are skipped, including ones with an empty side.
func TestLoadSkipsBadEntries(t *testing.T) {
	cfg := load(t, `[s]
   spaced    ->    ~/spaced
no arrow here

 -> ~/empty_src
src_only ->
->
ok -> ~/ok
`)
	want := []Entry{{"spaced", "~/spaced"}, {"ok", "~/ok"}}
	if got := cfg.Profiles["s"].Entries; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// "#" starts a comment anywhere on a line, including after a header or entry.
func TestLoadSkipsComments(t *testing.T) {
	cfg := load(t, `# before any section
#[commented-out]
[s inherits base] # comment after a header
# a comment -> with an arrow
   # indented comment
a -> ~/a # comment after an entry
b -> ~/b#no space needed
[base]
`)
	want := map[string]*Section{
		"s":    {Parent: "base", Entries: []Entry{{"a", "~/a"}, {"b", "~/b"}}},
		"base": {},
	}
	if !reflect.DeepEqual(cfg.Profiles, want) {
		t.Errorf("got %+v\nwant %+v", dump(cfg.Profiles), dump(want))
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Error("expected an error for a missing file")
	}
}

func TestSaveThenLoad(t *testing.T) {
	cfg := Config{Profiles: map[string]*Section{
		"base": {Entries: []Entry{{"dots/a", "~/a"}}},
		"desk": {Parent: "base", Entries: []Entry{{"./dots/c", "~/c"}, {"/abs", "~/abs"}}},
		"old":  {Entries: []Entry{{"dots/a", "~/a"}}},
	}}
	path := filepath.Join(t.TempDir(), "cfg.old")
	if err := Save(&cfg, path); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !reflect.DeepEqual(got.Profiles, cfg.Profiles) {
		t.Errorf("got %+v\nwant %+v", dump(got.Profiles), dump(cfg.Profiles))
	}
}

// dump turns the map of pointers into values so failures print readably.
func dump(m map[string]*Section) map[string]Section {
	out := map[string]Section{}
	for k, v := range m {
		out[k] = *v
	}
	return out
}
