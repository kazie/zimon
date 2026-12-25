package library

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestEnsureLibrary(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if err := e.m.EnsureLibrary(ctx); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(e.m.Cfg.LibraryXMLPath())
	if err != nil || !strings.Contains(string(data), "<library") {
		t.Fatalf("library.xml = %q, %v", data, err)
	}

	// An existing library.xml is left alone, even when the database has
	// moved on: whoever changed the library rewrites it.
	if err := os.WriteFile(e.m.Cfg.LibraryXMLPath(), []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.add("devdocs_en_go") // rewrites it
	if data, _ := os.ReadFile(e.m.Cfg.LibraryXMLPath()); !strings.Contains(string(data), "devdocs_en_go") {
		t.Fatalf("install did not rewrite library.xml: %q", data)
	}
	if err := os.WriteFile(e.m.Cfg.LibraryXMLPath(), []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := e.m.EnsureLibrary(ctx); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(e.m.Cfg.LibraryXMLPath()); string(data) != "kept" {
		t.Errorf("EnsureLibrary overwrote an existing file: %q", data)
	}
}

func TestLibraryMatches(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.m.LibraryMatches(ctx); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("no library.xml: %v", err)
	}
	e.add("devdocs_en_go")
	if ok, err := e.m.LibraryMatches(ctx); !ok || err != nil {
		t.Errorf("after an install: %v, %v", ok, err)
	}
	if err := os.WriteFile(e.m.Cfg.LibraryXMLPath(), []byte("<library/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.m.LibraryMatches(ctx); ok || err != nil {
		t.Errorf("changed by hand: %v, %v", ok, err)
	}
}

// A library from a zimon that only wrote library.xml gets library.opds too,
// and a stale one of either is reported.
func TestLibraryOPDS(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.add("devdocs_en_go")
	opds := e.m.Cfg.LibraryOPDSPath()
	if err := os.Remove(opds); err != nil {
		t.Fatal(err)
	}
	if err := e.m.EnsureLibrary(ctx); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(opds)
	if err != nil || !strings.Contains(string(data), `href="devdocs_en_go`) {
		t.Fatalf("library.opds = %q, %v", data, err)
	}
	if err := os.WriteFile(opds, []byte("<feed/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.m.LibraryMatches(ctx); ok || err != nil {
		t.Errorf("stale library.opds: %v, %v", ok, err)
	}
}

// A write that reached library.xml but not library.opds (an error or a crash
// in between) is repaired before prune deletes a file the old one lists.
func TestPruneRewritesStaleLibraryFiles(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.add("devdocs_en_go")
	opds := e.m.Cfg.LibraryOPDSPath()
	if err := os.WriteFile(opds, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := e.m.Prune(ctx, false); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.m.LibraryMatches(ctx); !ok || err != nil {
		t.Errorf("after prune: %v, %v", ok, err)
	}
}
