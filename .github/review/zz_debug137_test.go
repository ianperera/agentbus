package isolation

// Review of #137, not for upstream: what the changeset and learned.json hold
// for an edit of a file whose name is not UTF-8, on each backend.

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestDebug137(t *testing.T) {
	const name = "caf\xe9.txt"
	for _, backend := range openBackends(t) {
		src := t.TempDir()
		fixture(t, src, map[string]string{"keep.txt": "k\n"})
		if err := os.WriteFile(filepath.Join(src, name), []byte("old\n"), 0o644); err != nil {
			t.Skip(err)
		}
		gitInit(t, src)
		age(t, src)
		b, s := open(t, backend, src)
		os.WriteFile(filepath.Join(s.Dir, name), []byte("edited\n"), 0o644)
		if _, err := b.Checkpoint(s, "t1"); err != nil {
			t.Fatal(err)
		}
		fmt.Printf("== %s (shadow repo: %v)\n", backend, s.hasShadow())
		for _, cp := range []string{Base, "t1"} {
			cs, err := ChangesetOf(s, cp)
			if err != nil {
				fmt.Printf("  changeset %s: %v\n", cp, err)
				continue
			}
			for _, f := range cs.Files {
				if f.Path == "keep.txt" {
					continue
				}
				base, now := "nil", "nil"
				if f.Base != nil {
					base = fmt.Sprintf("hash=%q", f.Base.Hash)
				}
				if f.Now != nil {
					now = fmt.Sprintf("hash=%.12q", f.Now.Hash)
				}
				fmt.Printf("  changeset %s: path=%q base{%s} now{%s}\n", cp, f.Path, base, now)
			}
		}
		raw, err := os.ReadFile(filepath.Join(s.state(), "learned.json"))
		fmt.Printf("  learned.json: %q (err %v)\n", raw, err)
	}
}
