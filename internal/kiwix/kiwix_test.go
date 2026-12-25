package kiwix

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestArgs(t *testing.T) {
	got := Args(Options{Library: "/srv/zim/library.xml", Address: "all", Port: 8080})
	want := []string{"--library", "--monitorLibrary", "--nodatealiases", "--skipInvalid",
		"--port=8080", "--address=all", "/srv/zim/library.xml"}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	got = Args(Options{Library: "l.xml", Address: "127.0.0.1", Port: 9000, AttachPID: 42})
	want = []string{"--library", "--monitorLibrary", "--nodatealiases", "--skipInvalid",
		"--port=9000", "--address=127.0.0.1", "--attachToProcess=42", "l.xml"}
	if !slices.Equal(got, want) {
		t.Errorf("attached: got  %q\nwant %q", got, want)
	}
	// No address: leave it to kiwix-serve.
	for _, a := range Args(Options{Library: "library.xml", Port: 8080}) {
		if a == "--address=" {
			t.Error("empty --address passed to kiwix-serve")
		}
	}
}

func TestLibraryFor(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in kiwix-serve is a shell script")
	}
	for _, c := range []struct{ script, want string }{
		{"echo kiwix-tools 3.8.2", "xml"},
		{"echo kiwix-tools 3.7.0-2", "xml"},
		{"echo kiwix-tools 4.0.0", "opds"},
		{"echo kiwix-tools 10.0.0", "opds"},
		{"echo something else", "opds"},
		{"exit 1", "opds"},
	} {
		bin := filepath.Join(t.TempDir(), "kiwix-serve")
		if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+c.script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		if got := LibraryFor(context.Background(), bin, "xml", "opds"); got != c.want {
			t.Errorf("%q: %s, want %s", c.script, got, c.want)
		}
	}
}
