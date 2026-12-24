# Setti polish: icon, English interface, screenshots, README (v0.2.0)

Approved by the user on 23 December 2026. Scope is the repository presentation and the
application's identity; no change to the measured behaviour of search, toggles or the journal.

## 1. Icon

- One icon was generated with the image model (blue rounded tile, white magnifying glass whose
  lens holds two slider tracks) and its background was removed: a transparent 4096x4096 PNG.
- Packaging is mechanical: `setti.ico` with 16, 32, 48, 64 and 256 px entries is built from that
  PNG. The picture itself is not edited.
- The icon is embedded in the executable as a Windows resource (`RT_GROUP_ICON`) with
  `github.com/tc-hib/go-winres`, run as a tool. The generated `rsrc_windows_amd64.syso` is
  committed so that CI and the release workflow build without changes.
- The window class gets the same icon at run time (title bar, task bar, Alt+Tab). Today the class
  registers no icon, which is why Windows shows a placeholder.

## 2. English interface

- New flag `--lang ru|en|auto`, default `auto`: the interface follows the system UI language
  (English Windows shows English, anything else shows Russian). Tests pin `ru` explicitly so the
  English `windows-latest` runner stays green.
- Translated: window title, search placeholder, status bar, hints, categories, control names
  (English names already exist in the catalog), control state labels (On/Off, Light/Dark,
  Shown/Hidden), "immediately / after Explorer restart", flag help and the `--list` output.
- Search keeps matching Russian and English names, keywords, categories and URIs regardless of
  the interface language.
- A completeness test asserts that every interface string and every category has both languages.

## 3. Theme for screenshots

- New flag `--theme auto|light|dark`, default `auto` (current behaviour: follow the system).
  It exists so that light and dark captures can be produced on one machine.

## 4. Screenshots

- Captured by the application itself (`--shot`, `--shot-query`): English and Russian, light and
  dark, two states (search results, toggle list).
- Stored in `docs/screenshots/`; the READMEs use `<picture>` so GitHub's light and dark themes
  each get the matching capture.

## 5. README in both languages

- Centre-aligned logo, name and one-line description; badges (CI, release, licence, platform,
  Go); navigation links; hero capture in the README's own language.
- Sections: why, what it does, benchmarks (numbers and method unchanged in form), download,
  usage, what it does not do, licence.
- "The interface is in Russian" becomes "Russian and English interface, follows the system
  language; `--lang` overrides it".
- The binary size lines are updated from the rebuilt executable; the cold-start, search and
  working-set numbers are re-measured with the existing harness before they are published.

## 6. Release and Hacker News

- Commit, upload to GitHub, run the release workflow: `v0.2.0` with the icon and the English
  interface, so that the "latest release" link in the Show HN comment serves the new build.
- The Show HN comment says the interface is in Russian. After `v0.2.0` that is wrong, so a short
  update comment is added to the thread; its text is shown to the user verbatim before posting.
- The repository social preview is rebuilt with the English capture and the new icon and shown to
  the user before it is uploaded.

## 7. Reddit

- The comment in the r/Windows11 "Software Showoff Sunday" thread is posted after `v0.2.0`.

## Out of scope

- A Windows application manifest (only the icon resource is added).
- Any change to search, toggles, the journal, the hotkey or the catalogue.
- Habr (skipped by the user's decision) and the Awesome list (deferred until 50 stars).
