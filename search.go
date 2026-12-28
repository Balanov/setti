// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ItemKind — что нашёл поиск: страницу «Параметров» или нативный контрол.
type ItemKind uint8

const (
	ItemPage ItemKind = iota
	ItemControl
)

// span — границы слова в нормализованном поле.
type span struct{ s, e int }

// field — нормализованное поле элемента с весом и заранее разбитыми словами.
type field struct {
	r      []rune
	words  []span
	weight int
	title  bool
}

// Item — элемент списка.
type Item struct {
	Kind     ItemKind
	Index    int
	Title    string
	Subtitle string
	Category string
	fields   []field
}

// Match — результат поиска. Hi — индексы рун в Title, которые нужно подсветить, по возрастанию; nil — без подсветки.
type Match struct {
	Item  *Item
	Score int
	Hi    []uint16
}

// Index — индекс для нечёткого поиска.
type Index struct {
	items []Item
	lang  Lang
}

func newField(s string, weight int, title bool) field {
	r := alignRunes(s)
	return field{r: r, words: wordSpans(r), weight: weight, title: title}
}

// NewIndex строит индекс по каталогу страниц и контролов на языке l: заголовок — на языке интерфейса,
// второй язык — подписью. Ищется всё на обоих языках.
func NewIndex(pages []Page, controls []Control, l Lang) *Index {
	other := otherLang(l)
	ix := &Index{items: make([]Item, 0, len(pages)+len(controls)), lang: l}
	for i, p := range pages {
		name, second := p.Name.pick(l), p.Name.pick(other)
		ix.items = append(ix.items, Item{
			Kind: ItemPage, Index: i, Title: name, Subtitle: second, Category: p.Category.pick(l),
			fields: []field{
				newField(name, 6, true),
				newField(second, 4, false),
				newField(p.Keywords, 4, false),
				newField(p.Category.both(), 2, false),
				newField(p.URI, 1, false),
			},
		})
	}
	for i, c := range controls {
		name, second := c.Name.pick(l), c.Name.pick(other)
		ix.items = append(ix.items, Item{
			Kind: ItemControl, Index: i, Title: name, Subtitle: second, Category: c.Category.pick(l),
			fields: []field{
				newField(name, 6, true),
				newField(second, 4, false),
				newField(c.Keywords, 4, false),
				newField(c.Category.both(), 2, false),
				newField(c.Key+" "+c.Value, 1, false),
			},
		})
	}
	return ix
}

// Len — число элементов в индексе.
func (ix *Index) Len() int { return len(ix.items) }

// defaultResults — список без запроса: сначала контролы, затем страницы, на языке l. Используется и как стартовый
// список, и как ответ на пустой запрос: индекс строится лениво, при первом вводе, чтобы не платить за
// него при холодном старте.
func defaultResults(l Lang) []Match {
	other := otherLang(l)
	items := make([]Item, 0, len(pages)+len(controls))
	for i, c := range controls {
		items = append(items, Item{Kind: ItemControl, Index: i, Title: c.Name.pick(l), Subtitle: c.Name.pick(other), Category: c.Category.pick(l)})
	}
	for i, p := range pages {
		items = append(items, Item{Kind: ItemPage, Index: i, Title: p.Name.pick(l), Subtitle: p.Name.pick(other), Category: p.Category.pick(l)})
	}
	out := make([]Match, len(items))
	for i := range items {
		out[i] = Match{Item: &items[i]}
	}
	return out
}

// Search — нечёткий поиск. Все слова запроса должны совпасть; результат отсортирован по убыванию Score.
func (ix *Index) Search(query string) []Match {
	q := normalize(query)
	if q == "" {
		return defaultResults(ix.lang)
	}
	qw := make([][]rune, 0, 4)
	for _, w := range strings.Fields(q) {
		qw = append(qw, []rune(w))
	}
	out := make([]Match, 0, 64)
	arena := make([]uint16, 0, 256) // позиции подсветки всех результатов: одна аллокация вместо аллокации на каждый Match
	for i := range ix.items {
		it := &ix.items[i]
		total, hiStart, ok := 0, -1, true
		for _, w := range qw {
			best := 0
			for fi := range it.fields {
				f := &it.fields[fi]
				var sc int
				if f.title {
					before := len(arena)
					sc, arena = scoreField(f, w, arena)
					if sc > 0 && len(arena) > before && hiStart < 0 {
						hiStart = before
					}
				} else {
					sc, _ = scoreField(f, w, nil)
				}
				if sc*f.weight > best {
					best = sc * f.weight
				}
			}
			if best == 0 {
				ok = false
				break
			}
			total += best
		}
		if !ok {
			continue
		}
		var hi []uint16
		if hiStart >= 0 {
			hi = arena[hiStart:len(arena):len(arena)]
			if len(qw) > 1 {
				sortUint16(hi)
			}
		}
		out = append(out, Match{Item: it, Score: total, Hi: hi})
	}
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].Score != out[b].Score {
			return out[a].Score > out[b].Score
		}
		return utf8.RuneCountInString(out[a].Item.Title) < utf8.RuneCountInString(out[b].Item.Title)
	})
	return out
}

// scoreField — вес совпадения слова q в поле: подстрока, затем подпоследовательность, затем опечатка.
// Если pos не nil, в него дописываются позиции совпавших рун (для подсветки заголовка); при промахе длина pos не меняется.
func scoreField(f *field, q []rune, pos []uint16) (int, []uint16) {
	hay := f.r
	n0 := len(pos)
	if i := indexRunes(hay, q); i >= 0 {
		s := 100
		if i == 0 {
			s += 30
		}
		if i == 0 || hay[i-1] == ' ' {
			s += 20
		}
		if pos != nil {
			for j := 0; j < len(q); j++ {
				pos = append(pos, uint16(i+j))
			}
		}
		return s, pos
	}
	if len(q) >= 2 {
		if s, p := subseq(hay, q, pos); s > 0 {
			return s, p
		}
	}
	maxD := 0
	switch {
	case len(q) >= 8:
		maxD = 2
	case len(q) >= 4:
		maxD = 1
	}
	if maxD == 0 {
		return 0, pos
	}
	best := 0
	for _, w := range f.words {
		if w.e-w.s < 3 {
			continue
		}
		if d := damerau(q, hay[w.s:w.e], maxD); d <= maxD {
			if s := 50 - 15*d; s > best {
				best = s
				if pos != nil {
					pos = pos[:n0]
					for j := w.s; j < w.e; j++ {
						pos = append(pos, uint16(j))
					}
				}
			}
		}
	}
	return best, pos
}

// indexRunes — индекс первого вхождения needle в hay или -1.
func indexRunes(hay, needle []rune) int {
	if len(needle) == 0 || len(needle) > len(hay) {
		return -1
	}
	for i := 0; i+len(needle) <= len(hay); i++ {
		ok := true
		for j, r := range needle {
			if hay[i+j] != r {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

// subseq — совпадение букв q по порядку с пропусками. Каждая пропущенная буква стоит 3 очков; при неположительном
// весе совпадение отбрасывается как шум. В pos дописываются позиции совпавших рун.
func subseq(hay, q []rune, pos []uint16) (int, []uint16) {
	n0 := len(pos)
	if len(q) == 2 {
		// Двухбуквенный запрос: совпадение засчитывается, только если первая буква начинает слово, иначе слишком много шума.
		for i := 0; i+1 < len(hay); i++ {
			if hay[i] != q[0] || (i > 0 && hay[i-1] != ' ') {
				continue
			}
			for j := i + 1; j < len(hay); j++ {
				if hay[j] != q[1] {
					continue
				}
				if s := 40 - 3*(j-i-1); s > 0 {
					if pos != nil {
						pos = append(pos, uint16(i), uint16(j))
					}
					return s, pos
				}
				break // ближайшая вторая буква не подошла по разбросу, дальше разброс только растёт
			}
		}
		return 0, pos
	}
	qi, gaps, start := 0, 0, -1
	for i, r := range hay {
		if qi < len(q) && r == q[qi] {
			if start < 0 {
				start = i
			}
			if pos != nil {
				pos = append(pos, uint16(i))
			}
			qi++
			if qi == len(q) {
				if s := 40 - 3*gaps; s > 0 {
					return s, pos
				}
				break
			}
		} else if start >= 0 {
			gaps++
		}
	}
	if pos != nil {
		pos = pos[:n0]
	}
	return 0, pos
}

// wordSpans — границы слов поля (разделитель — пробел).
func wordSpans(hay []rune) []span {
	var out []span
	start := -1
	for i, r := range hay {
		if r == ' ' {
			if start >= 0 {
				out = append(out, span{start, i})
				start = -1
			}
		} else if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, span{start, len(hay)})
	}
	return out
}

// sortUint16 — сортировка вставками: подсветка одного результата — десятки элементов.
func sortUint16(a []uint16) {
	for i := 1; i < len(a); i++ {
		v := a[i]
		j := i
		for j > 0 && a[j-1] > v {
			a[j] = a[j-1]
			j--
		}
		a[j] = v
	}
}

// damerau — расстояние Дамерау—Левенштейна (OSA) с ранним выходом по max.
func damerau(a, b []rune, max int) int {
	if len(a) > len(b) {
		a, b = b, a
	}
	la, lb := len(a), len(b)
	if lb-la > max || la > 32 {
		return max + 1
	}
	var buf [3][33]int
	prev2, prev, cur := &buf[0], &buf[1], &buf[2]
	for i := 0; i <= la; i++ {
		prev[i] = i
	}
	for j := 1; j <= lb; j++ {
		cur[0] = j
		rowMin := cur[0]
		for i := 1; i <= la; i++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			v := cur[i-1] + 1
			if prev[i]+1 < v {
				v = prev[i] + 1
			}
			if prev[i-1]+cost < v {
				v = prev[i-1] + cost
			}
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				if prev2[i-2]+1 < v {
					v = prev2[i-2] + 1
				}
			}
			cur[i] = v
			if v < rowMin {
				rowMin = v
			}
		}
		if rowMin > max {
			return max + 1
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return prev[la]
}

// alignRunes — нормализация по рунам один к одному: нижний регистр, ё→е, всё кроме букв и цифр — пробел.
// Длина результата равна длине исходной строки в рунах, поэтому индексы совпадения годятся для подсветки.
func alignRunes(s string) []rune {
	out := make([]rune, 0, len(s))
	for _, r := range strings.ToLower(s) {
		switch {
		case r == 'ё':
			r = 'е'
		case unicode.IsLetter(r) || unicode.IsDigit(r):
		default:
			r = ' '
		}
		out = append(out, r)
	}
	return out
}

// normalize — нормализованная строка запроса: буквы и цифры в нижнем регистре, один пробел между словами.
func normalize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for _, r := range alignRunes(s) {
		if r == ' ' {
			if !space && b.Len() > 0 {
				b.WriteRune(' ')
			}
			space = true
			continue
		}
		space = false
		b.WriteRune(r)
	}
	return strings.TrimRight(b.String(), " ")
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
