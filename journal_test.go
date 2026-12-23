// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJournalRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "journal.jsonl")
	j, err := OpenJournal(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := j.Last(); err != nil || ok {
		t.Fatalf("пустой журнал: ok=%v err=%v", ok, err)
	}
	if err := j.Append(JournalEntry{ID: "a", Kind: "dword", NewNum: 1}); err != nil {
		t.Fatal(err)
	}
	if err := j.Append(JournalEntry{ID: "b", Kind: "dword", NewNum: 0}); err != nil {
		t.Fatal(err)
	}
	e, ok, err := j.Last()
	if err != nil || !ok || e.ID != "b" || e.Seq != 2 || e.TS == "" {
		t.Fatalf("Last: %+v ok=%v err=%v", e, ok, err)
	}
	var undone JournalEntry
	got, ok, err := j.UndoLast(func(x JournalEntry) error { undone = x; return nil })
	if err != nil || !ok || got.ID != "b" || undone.ID != "b" {
		t.Fatalf("UndoLast: %+v ok=%v err=%v", got, ok, err)
	}
	e, ok, err = j.Last()
	if err != nil || !ok || e.ID != "a" {
		t.Fatalf("после отмены Last: %+v ok=%v err=%v", e, ok, err)
	}
	if _, ok, err = j.UndoLast(func(JournalEntry) error { return nil }); err != nil || !ok {
		t.Fatalf("вторая отмена: ok=%v err=%v", ok, err)
	}
	if _, ok, err = j.Last(); err != nil || ok {
		t.Fatalf("после двух отмен: ok=%v err=%v", ok, err)
	}
}

func TestJournalSkipsCorruptLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.jsonl")
	if err := os.WriteFile(path, []byte("{битая строка\n{\"id\":\"ok\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	j, _ := OpenJournal(path)
	e, ok, err := j.Last()
	if err != nil || !ok || e.ID != "ok" {
		t.Fatalf("Last: %+v ok=%v err=%v", e, ok, err)
	}
}

func TestJournalUndoKeepsEntryOnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.jsonl")
	j, _ := OpenJournal(path)
	_ = j.Append(JournalEntry{ID: "a"})
	if _, _, err := j.UndoLast(func(JournalEntry) error { return os.ErrPermission }); err == nil {
		t.Fatal("ожидалась ошибка отмены")
	}
	if e, ok, _ := j.Last(); !ok || e.ID != "a" {
		t.Fatal("запись не должна считаться отменённой при ошибке")
	}
}
