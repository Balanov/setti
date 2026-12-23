// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// JournalEntry — одна запись журнала. UndoOf > 0 — запись об отмене записи с этим Seq.
type JournalEntry struct {
	Seq         int      `json:"seq"`
	TS          string   `json:"ts"`
	ID          string   `json:"id"`
	Key         string   `json:"key"`
	Value       string   `json:"value,omitempty"`
	Kind        string   `json:"kind"`
	OldPresent  bool     `json:"old_present"`
	OldNum      uint64   `json:"old_num,omitempty"`
	OldStr      string   `json:"old_str,omitempty"`
	NewPresent  bool     `json:"new_present,omitempty"`
	NewNum      uint64   `json:"new_num,omitempty"`
	NewStr      string   `json:"new_str,omitempty"`
	CreatedKeys []string `json:"created_keys,omitempty"`
	UndoOf      int      `json:"undo_of,omitempty"`
}

// Journal — JSONL-журнал изменений в %LocalAppData%\Setti\journal.jsonl.
type Journal struct{ path string }

// DefaultJournalPath — путь журнала; переопределяется переменной окружения SETTI_JOURNAL.
func DefaultJournalPath() string {
	if p := os.Getenv("SETTI_JOURNAL"); p != "" {
		return p
	}
	return filepath.Join(os.Getenv("LocalAppData"), "Setti", "journal.jsonl")
}

// OpenJournal открывает журнал по пути (файл создаётся при первой записи).
func OpenJournal(path string) (*Journal, error) {
	if path == "" {
		return nil, errors.New("journal: пустой путь")
	}
	return &Journal{path: path}, nil
}

// Append дописывает запись в конец файла.
func (j *Journal) Append(e JournalEntry) error {
	f, err := os.OpenFile(j.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(j.path), 0o700); err != nil {
			return err
		}
		f, err = os.OpenFile(j.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return err
		}
	}
	defer f.Close()
	if e.TS == "" {
		e.TS = time.Now().UTC().Format(time.RFC3339Nano)
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	return err
}

// Last — последняя не отменённая запись. Второй результат false, если такой нет.
func (j *Journal) Last() (JournalEntry, bool, error) {
	f, err := os.Open(j.path)
	if errors.Is(err, os.ErrNotExist) {
		return JournalEntry{}, false, nil
	}
	if err != nil {
		return JournalEntry{}, false, err
	}
	defer f.Close()
	var entries []JournalEntry
	undone := map[int]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var e JournalEntry
		if err := json.Unmarshal(line, &e); err != nil {
			continue
		}
		if e.UndoOf > 0 {
			undone[e.UndoOf] = true
			continue
		}
		e.Seq = len(entries) + 1
		entries = append(entries, e)
	}
	if err := sc.Err(); err != nil {
		return JournalEntry{}, false, err
	}
	for i := len(entries) - 1; i >= 0; i-- {
		if !undone[entries[i].Seq] {
			return entries[i], true, nil
		}
	}
	return JournalEntry{}, false, nil
}

// UndoLast откатывает последнюю не отменённую запись: вызывает undo и помечает запись отменённой.
// При ошибке undo запись остаётся не отменённой.
func (j *Journal) UndoLast(undo func(JournalEntry) error) (JournalEntry, bool, error) {
	e, ok, err := j.Last()
	if err != nil || !ok {
		return JournalEntry{}, false, err
	}
	if err := undo(e); err != nil {
		return JournalEntry{}, false, err
	}
	if err := j.Append(JournalEntry{UndoOf: e.Seq}); err != nil {
		return e, true, err
	}
	return e, true, nil
}
