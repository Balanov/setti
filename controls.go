//go:build windows

// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// State — текущее состояние контрола.
type State struct {
	Index   int  // индекс варианта; -1 — значение не распознано
	Present bool // значение (или ключ) существует в реестре
	Raw     Text // что сейчас в реестре, для строки состояния
}

func kindName(k Kind) string {
	switch k {
	case KindDword:
		return "dword"
	case KindString:
		return "string"
	}
	return "key"
}

// ReadControl читает состояние контрола из HKCU. Отсутствие значения — не ошибка.
func ReadControl(c *Control) (State, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, c.Key, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return State{Index: c.Default, Raw: Text{RU: uiRU.NoValue, EN: uiEN.NoValue}}, nil
	}
	if err != nil {
		return State{}, err
	}
	defer k.Close()
	switch c.Kind {
	case KindKeyExists:
		return State{Index: 1, Present: true, Raw: Text{RU: uiRU.KeyExists, EN: uiEN.KeyExists}}, nil
	case KindDword:
		v, _, err := k.GetIntegerValue(c.Value)
		if errors.Is(err, registry.ErrNotExist) {
			return State{Index: c.Default, Raw: Text{RU: uiRU.NoValue, EN: uiEN.NoValue}}, nil
		}
		if err != nil {
			return State{}, err
		}
		idx := -1
		for i, o := range c.Options {
			if o.Num == v {
				idx = i
			}
		}
		return State{Index: idx, Present: true, Raw: plain(fmt.Sprintf("%d", v))}, nil
	default:
		s, _, err := k.GetStringValue(c.Value)
		if errors.Is(err, registry.ErrNotExist) {
			return State{Index: c.Default, Raw: Text{RU: uiRU.NoValue, EN: uiEN.NoValue}}, nil
		}
		if err != nil {
			return State{}, err
		}
		idx := -1
		for i, o := range c.Options {
			if o.Str == s {
				idx = i
			}
		}
		return State{Index: idx, Present: true, Raw: plain(`"` + s + `"`)}, nil
	}
}

// readRaw читает фактическое значение контрола: присутствие, число, строку.
func readRaw(c *Control) (present bool, num uint64, str string, err error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, c.Key, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, 0, "", nil
	}
	if err != nil {
		return false, 0, "", err
	}
	defer k.Close()
	var e error
	switch c.Kind {
	case KindKeyExists:
		str, _, e = k.GetStringValue("")
		if errors.Is(e, registry.ErrNotExist) {
			return true, 0, "", nil
		}
	case KindDword:
		num, _, e = k.GetIntegerValue(c.Value)
		if errors.Is(e, registry.ErrNotExist) {
			return false, 0, "", nil
		}
	default:
		str, _, e = k.GetStringValue(c.Value)
		if errors.Is(e, registry.ErrNotExist) {
			return false, 0, "", nil
		}
	}
	if e != nil {
		return false, 0, "", e
	}
	return true, num, str, nil
}

// ensureKey создаёт недостающие подключи пути относительно HKCU и возвращает созданные сверху вниз.
func ensureKey(path string) ([]string, error) {
	var created []string
	cur := ""
	for _, p := range strings.Split(path, `\`) {
		if p == "" {
			continue
		}
		if cur == "" {
			cur = p
		} else {
			cur += `\` + p
		}
		k, err := registry.OpenKey(registry.CURRENT_USER, cur, registry.QUERY_VALUE)
		if err == nil {
			k.Close()
			continue
		}
		if !errors.Is(err, registry.ErrNotExist) {
			return created, err
		}
		nk, _, err := registry.CreateKey(registry.CURRENT_USER, cur, registry.SET_VALUE|registry.QUERY_VALUE)
		if err != nil {
			return created, err
		}
		nk.Close()
		created = append(created, cur)
	}
	return created, nil
}

// deleteTree удаляет ключ со всеми значениями и подключами. Отсутствие ключа — не ошибка.
func deleteTree(path string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE|registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	names, err := k.ReadSubKeyNames(-1)
	if err != nil {
		k.Close()
		return err
	}
	values, err := k.ReadValueNames(-1)
	if err != nil {
		k.Close()
		return err
	}
	for _, v := range values {
		if err := k.DeleteValue(v); err != nil && !errors.Is(err, registry.ErrNotExist) {
			k.Close()
			return err
		}
	}
	k.Close()
	for _, n := range names {
		if err := deleteTree(path + `\` + n); err != nil {
			return err
		}
	}
	err = registry.DeleteKey(registry.CURRENT_USER, path)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}

// ApplyControl записывает вариант idx, добавляет запись в журнал и уведомляет систему.
func ApplyControl(c *Control, idx int, j *Journal) (JournalEntry, error) {
	if idx < 0 || idx >= len(c.Options) {
		return JournalEntry{}, fmt.Errorf("controls: вариант %d вне диапазона у %s", idx, c.ID)
	}
	opt := c.Options[idx]
	oldPresent, oldNum, oldStr, err := readRaw(c)
	if err != nil {
		return JournalEntry{}, err
	}
	e := JournalEntry{
		ID: c.ID, Key: c.Key, Value: c.Value, Kind: kindName(c.Kind),
		OldPresent: oldPresent, OldNum: oldNum, OldStr: oldStr,
		NewNum: opt.Num, NewStr: opt.Str,
	}
	if c.Kind == KindKeyExists && idx == 0 {
		if err := deleteTree(c.Key); err != nil {
			return e, err
		}
	} else {
		created, err := ensureKey(c.Key)
		e.CreatedKeys = created
		if err != nil {
			return e, err
		}
		k, err := registry.OpenKey(registry.CURRENT_USER, c.Key, registry.SET_VALUE)
		if err != nil {
			return e, err
		}
		switch c.Kind {
		case KindKeyExists:
			err = k.SetStringValue("", "")
		case KindDword:
			err = k.SetDWordValue(c.Value, uint32(opt.Num))
		default:
			err = k.SetStringValue(c.Value, opt.Str)
		}
		k.Close()
		if err != nil {
			return e, err
		}
		e.NewPresent = true
	}
	if j != nil {
		if err := j.Append(e); err != nil {
			return e, err
		}
	}
	notifyChange(c, idx)
	return e, nil
}

// UndoEntry возвращает реестр к состоянию до записи журнала.
func UndoEntry(e JournalEntry) error {
	switch e.Kind {
	case "key":
		if !e.NewPresent {
			if !e.OldPresent {
				return nil
			}
			if _, err := ensureKey(e.Key); err != nil {
				return err
			}
			k, err := registry.OpenKey(registry.CURRENT_USER, e.Key, registry.SET_VALUE)
			if err != nil {
				return err
			}
			err = k.SetStringValue("", e.OldStr)
			k.Close()
			return err
		}
		if e.OldPresent {
			k, err := registry.OpenKey(registry.CURRENT_USER, e.Key, registry.SET_VALUE)
			if err != nil {
				return err
			}
			err = k.SetStringValue("", e.OldStr)
			k.Close()
			return err
		}
		for i := len(e.CreatedKeys) - 1; i >= 0; i-- {
			if err := registry.DeleteKey(registry.CURRENT_USER, e.CreatedKeys[i]); err != nil && !errors.Is(err, registry.ErrNotExist) {
				return err
			}
		}
		return nil
	case "dword", "string":
		k, err := registry.OpenKey(registry.CURRENT_USER, e.Key, registry.SET_VALUE|registry.QUERY_VALUE)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		switch {
		case !e.OldPresent:
			err = k.DeleteValue(e.Value)
			if errors.Is(err, registry.ErrNotExist) {
				err = nil
			}
		case e.Kind == "dword":
			err = k.SetDWordValue(e.Value, uint32(e.OldNum))
		default:
			err = k.SetStringValue(e.Value, e.OldStr)
		}
		k.Close()
		if err != nil {
			return err
		}
		for i := len(e.CreatedKeys) - 1; i >= 0; i-- {
			_ = registry.DeleteKey(registry.CURRENT_USER, e.CreatedKeys[i])
		}
		return nil
	}
	return fmt.Errorf("controls: неизвестный тип записи %q", e.Kind)
}

// notifyChange сообщает системе об изменении настройки.
func notifyChange(c *Control, idx int) {
	switch c.Notify {
	case NotifyTheme:
		broadcastSettingChange("ImmersiveColorSet")
	case NotifyAnimation:
		var on uintptr
		if idx == 1 {
			on = 1
		}
		pSystemParametersInfoW.Call(spiSetClientAreaAnimation, 0, on, spifUpdateIniFile|spifSendChange)
	case NotifyShell:
		pSHChangeNotify.Call(shcneAssocChanged, shcnfIdList, 0, 0)
	}
}

// RefreshStates перечитывает состояние всех контролов.
func RefreshStates() []State {
	out := make([]State, len(controls))
	for i := range controls {
		st, err := ReadControl(&controls[i])
		if err != nil {
			st = State{Index: -1, Raw: Text{RU: uiRU.ReadError + err.Error(), EN: uiEN.ReadError + err.Error()}}
		}
		out[i] = st
	}
	return out
}

// findControl возвращает контрол по ID или nil.
func findControl(id string) *Control {
	for i := range controls {
		if controls[i].ID == id {
			return &controls[i]
		}
	}
	return nil
}
