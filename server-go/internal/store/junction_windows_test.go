package store

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A data directory behind junctions, as Scoop lays an app out (GitHub #21):
// the database is created and opened again there, and it is the one file in
// the directory they lead to.
func TestOpenBehindJunctions(t *testing.T) {
	root := t.TempDir()
	version := filepath.Join(root, "apps", "version")
	data := filepath.Join(root, "persist", "data")
	for _, d := range []string{version, data} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, l := range [][2]string{{filepath.Join(root, "apps", "current"), version}, {filepath.Join(version, "data"), data}} {
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", l[0], l[1]).CombinedOutput(); err != nil {
			t.Fatalf("mklink /J: %v %s", err, out)
		}
	}
	linked := filepath.Join(root, "apps", "current", "data", DBFile)
	db, err := Open(linked)
	if err != nil {
		t.Fatal("create:", err)
	}
	if _, err := db.Exec(`CREATE TABLE t (v TEXT); INSERT INTO t VALUES ('kept')`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	for _, p := range []string{linked, filepath.Join(data, DBFile)} {
		db, err := Open(p)
		if err != nil {
			t.Fatalf("reopen %s: %v", p, err)
		}
		var v string
		err = db.QueryRow(`SELECT v FROM t`).Scan(&v)
		db.Close()
		if err != nil || v != "kept" {
			t.Fatalf("%s: %q, %v", p, v, err)
		}
	}
}
