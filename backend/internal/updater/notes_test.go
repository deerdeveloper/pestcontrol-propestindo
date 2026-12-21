package updater

import (
	"strings"
	"testing"
)

func TestCleanNotes(t *testing.T) {
	in := "## What's Changed\r\n* Tambah fitur hapus by @deerdeveloper in https://github.com/deerdeveloper/pestcontrol-propestindo/pull/12\r\n* Perbaikan PDF\r\n\r\n## New Contributors\r\n* @someone made their first contribution in https://github.com/x/y/pull/3\r\n\r\n**Full Changelog**: https://github.com/deerdeveloper/pestcontrol-propestindo/compare/v1.0.0...v1.1.0"
	got := CleanNotes(in)
	want := "## What's Changed\n* Tambah fitur hapus\n* Perbaikan PDF"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if strings.Contains(CleanNotes("**Full Changelog**: https://github.com/a/b/compare/v1...v2"), "github") {
		t.Fatal("masih ada github")
	}
	if CleanNotes("Lihat https://github.com/a/b/releases") != "Lihat" {
		t.Fatalf("got %q", CleanNotes("Lihat https://github.com/a/b/releases"))
	}
}
