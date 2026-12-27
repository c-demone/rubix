package chats

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func said(text string) []Item { return []Item{{Kind: "user", Text: text}} }

func TestKeepsChatsPerDiagram(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	s := &Store{Dir: filepath.Join(t.TempDir(), "chats [1]"), Now: func() time.Time { return now }}
	save := func(diagram, id, text string) {
		t.Helper()
		if _, err := s.Save(Chat{ID: id, DiagramID: diagram, Title: text, Items: said(text)}); err != nil {
			t.Fatal(err)
		}
	}
	save("web", "a", "first")
	now = now.Add(time.Hour)
	save("web", "b", "second")
	save("hpc", "c", "other diagram")
	now = now.Add(time.Hour)
	save("web", "a", "first, continued")

	list, err := s.List("web")
	if err != nil || len(list) != 2 || list[0].ID != "a" || list[1].ID != "b" {
		t.Fatalf("list: %+v %v", list, err)
	}
	c, err := s.Get("web", "a")
	if err != nil || c.Items[0].Text != "first, continued" || !c.Created.Before(c.Updated) {
		t.Fatalf("get: %+v %v", c, err)
	}
	if _, err := s.Get("hpc", "a"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another diagram's chat: %v", err)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(filepath.Join(s.Dir, "d-web", "a.json")); fi.Mode().Perm() != 0o600 {
			t.Fatalf("mode %v", fi.Mode())
		}
	}
	if err := s.Delete("web", "a"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete("web", "a"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete twice: %v", err)
	}
	if err := s.Clear(); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.List("hpc"); len(list) != 0 {
		t.Fatalf("after clear: %+v", list)
	}
}

func TestPrune(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	s := &Store{Dir: filepath.Join(t.TempDir(), "chats [1]"), Now: func() time.Time { return now }}
	for _, id := range []string{"old", "used"} {
		if _, err := s.Save(Chat{ID: id, DiagramID: "x", Items: said("hi")}); err != nil {
			t.Fatal(err)
		}
	}
	now = now.AddDate(0, 0, 20)
	if _, err := s.Save(Chat{ID: "used", DiagramID: "x", Items: said("again")}); err != nil {
		t.Fatal(err)
	}
	now = now.AddDate(0, 0, 11)
	if n, _ := s.Prune(0); n != 0 {
		t.Fatalf("0 days removed %d", n)
	}
	if n, err := s.Prune(30); n != 1 || err != nil {
		t.Fatalf("removed %d %v", n, err)
	}
	if list, _ := s.List("x"); len(list) != 1 || list[0].ID != "used" {
		t.Fatalf("kept %+v", list)
	}
}

func TestStaysInItsFolder(t *testing.T) {
	root := t.TempDir()
	s := &Store{Dir: filepath.Join(root, "chats")}
	for _, id := range []string{"../../x", "a/b", "", "a.json", "con:"} {
		if _, err := s.Save(Chat{ID: id, DiagramID: "d", Items: said("x")}); !errors.Is(err, ErrBad) {
			t.Fatalf("chat id %q: %v", id, err)
		}
	}
	for _, d := range []string{"../../evil", "..", "a/b", "a_b", "CON"} {
		if _, err := s.Save(Chat{ID: "c", DiagramID: d, Title: d, Items: said("x")}); err != nil {
			t.Fatalf("diagram id %q: %v", d, err)
		}
		if l, _ := s.List(d); len(l) != 1 || l[0].Title != d {
			t.Fatalf("diagram id %q: %+v", d, l)
		}
	}
	if ents, _ := os.ReadDir(root); len(ents) != 1 {
		t.Fatalf("wrote outside its folder: %v", ents)
	}
	if _, err := s.Save(Chat{ID: "c", DiagramID: "", Items: said("x")}); !errors.Is(err, ErrBad) {
		t.Fatalf("no diagram: %v", err)
	}
}
