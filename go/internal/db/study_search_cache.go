package db

import (
	"database/sql"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

func concurrentWorkerCount(total int64, minPerWorker int64) int {
	if total < minPerWorker {
		return 1
	}
	w := runtime.NumCPU()
	if w < 1 {
		w = 1
	}
	if w > 8 {
		w = 8
	}
	return w
}

func tableRowIDRange(conn *sql.DB, table string) (int64, int64, bool) {
	var minID, maxID sql.NullInt64
	if err := conn.QueryRow(fmt.Sprintf(`SELECT MIN(rowid), MAX(rowid) FROM %s`, table)).Scan(&minID, &maxID); err != nil {
		return 0, 0, false
	}
	if !minID.Valid || !maxID.Valid || maxID.Int64 < minID.Int64 {
		return 0, 0, false
	}
	return minID.Int64, maxID.Int64, true
}

// ClearStudySearchCaches frees cached study title lists and cached lexicons.
func ClearStudySearchCaches() {
	studyTitleMu.Lock()
	studyTitleCache = map[string]*cachedStudyTitles{}
	studyTitleMu.Unlock()

	lexCacheMu.Lock()
	lexCacheMap = map[string]*cachedLexicon{}
	lexCacheOrder = nil
	lexCacheMu.Unlock()
}

// --- Tier 1A: Study Titles (Dictionaries, Encyclopedias, EXLB) ---

type studyTitleRow struct {
	Path        string
	RawEntry    string
	Title       string
	FoldedEntry string
	FoldedPath  string
	EntryLen    int
}

type cachedStudyTitles struct {
	key     string
	modTime time.Time
	size    int64
	rows    []studyTitleRow
}

var (
	studyTitleMu    sync.Mutex
	studyTitleCache = map[string]*cachedStudyTitles{}
)

func getCachedStudyTitles(dbPath, table string) (*cachedStudyTitles, error) {
	info, err := os.Stat(dbPath)
	if err != nil {
		return nil, err
	}
	key := dbPath + "\x00" + table

	studyTitleMu.Lock()
	if ct, ok := studyTitleCache[key]; ok && ct.size == info.Size() && ct.modTime.Equal(info.ModTime()) {
		studyTitleMu.Unlock()
		return ct, nil
	}
	studyTitleMu.Unlock()

	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query(fmt.Sprintf(`SELECT path, COALESCE(entry,'') FROM %s`, table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []studyTitleRow
	for rows.Next() {
		var p, entry string
		if err := rows.Scan(&p, &entry); err != nil || p == "" {
			continue
		}
		list = append(list, studyTitleRow{
			Path:        p,
			RawEntry:    entry,
			Title:       unescapeTitle(entry),
			FoldedEntry: strings.ToLower(foldSearchApostrophes(entry)),
			FoldedPath:  strings.ToLower(foldSearchApostrophes(p)),
			EntryLen:    utf8.RuneCountInString(entry),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	ct := &cachedStudyTitles{
		key:     key,
		modTime: info.ModTime(),
		size:    info.Size(),
		rows:    list,
	}
	if IsBibleSearchCacheEnabled() {
		studyTitleMu.Lock()
		if IsBibleSearchCacheEnabled() {
			studyTitleCache[key] = ct
		}
		studyTitleMu.Unlock()
	}
	return ct, nil
}

type rankedStudyHit struct {
	hit      StudyHit
	rank     int
	entryLen int
	rawEntry string
}

func sortRankedStudyHits(hits []rankedStudyHit, limit int) []StudyHit {
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].rank != hits[j].rank {
			return hits[i].rank < hits[j].rank
		}
		if hits[i].entryLen != hits[j].entryLen {
			return hits[i].entryLen < hits[j].entryLen
		}
		return hits[i].rawEntry < hits[j].rawEntry
	})
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	out := make([]StudyHit, len(hits))
	for i, h := range hits {
		out[i] = h.hit
	}
	return out
}

func searchStudyTitlesQueryFast(dbPath, table, query string, limit int) []StudyHit {
	out := []StudyHit{}
	if !safeStudyTable(table) {
		return out
	}
	query = strings.TrimSpace(query)
	if query == "" || dbPath == "" {
		return out
	}
	foldedLower := strings.ToLower(foldSearchApostrophes(query))

	if IsBibleSearchCacheEnabled() {
		if ct, err := getCachedStudyTitles(dbPath, table); err == nil {
			n := len(ct.rows)
			if n == 0 {
				return out
			}
			workers := concurrentWorkerCount(int64(n), 2000)
			parts := make([][]rankedStudyHit, workers)
			chunk := (n + workers - 1) / workers
			var wg sync.WaitGroup
			for w := 0; w < workers; w++ {
				start := w * chunk
				if start >= n {
					break
				}
				end := start + chunk
				if end > n {
					end = n
				}
				wg.Add(1)
				go func(slot, s, e int) {
					defer wg.Done()
					var local []rankedStudyHit
					for i := s; i < e; i++ {
						r := &ct.rows[i]
						if !strings.Contains(r.FoldedEntry, foldedLower) && !strings.Contains(r.FoldedPath, foldedLower) {
							continue
						}
						rank := 2
						if r.FoldedEntry == foldedLower {
							rank = 0
						} else if strings.HasPrefix(r.FoldedEntry, foldedLower) {
							rank = 1
						}
						local = append(local, rankedStudyHit{
							hit:      StudyHit{Path: r.Path, Title: r.Title},
							rank:     rank,
							entryLen: r.EntryLen,
							rawEntry: r.RawEntry,
						})
					}
					parts[slot] = local
				}(w, start, end)
			}
			wg.Wait()
			var all []rankedStudyHit
			for _, p := range parts {
				all = append(all, p...)
			}
			return sortRankedStudyHits(all, limit)
		}
	}

	// Streaming / low-RAM mode: concurrent rowid range scans in SQLite, ranked in Go.
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	minID, maxID, ok := tableRowIDRange(conn, table)
	if !ok {
		return out
	}
	total := maxID - minID + 1
	workers := concurrentWorkerCount(total, 2000)
	span := (total + int64(workers) - 1) / int64(workers)

	folded := foldSearchApostrophes(query)
	escaped := likeEscape(folded)
	entryCol := sqlFoldApostrophes("entry")
	pathCol := sqlFoldApostrophes("path")
	q := fmt.Sprintf(`SELECT path, COALESCE(entry,'') FROM %s WHERE rowid BETWEEN ? AND ? AND (%s LIKE ? ESCAPE '\' OR %s LIKE ? ESCAPE '\')`, table, entryCol, pathCol)
	likePat := "%" + escaped + "%"

	parts := make([][]rankedStudyHit, workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		lo := minID + int64(w)*span
		if lo > maxID {
			break
		}
		hi := lo + span - 1
		if hi > maxID {
			hi = maxID
		}
		wg.Add(1)
		go func(slot int, startID, endID int64) {
			defer wg.Done()
			rows, err := conn.Query(q, startID, endID, likePat, likePat)
			if err != nil {
				return
			}
			defer rows.Close()
			var local []rankedStudyHit
			for rows.Next() {
				var p, rawEntry string
				if err := rows.Scan(&p, &rawEntry); err != nil || p == "" {
					continue
				}
				fe := strings.ToLower(foldSearchApostrophes(rawEntry))
				rank := 2
				if fe == foldedLower {
					rank = 0
				} else if strings.HasPrefix(fe, foldedLower) {
					rank = 1
				}
				local = append(local, rankedStudyHit{
					hit:      StudyHit{Path: p, Title: unescapeTitle(rawEntry)},
					rank:     rank,
					entryLen: utf8.RuneCountInString(rawEntry),
					rawEntry: rawEntry,
				})
			}
			parts[slot] = local
		}(w, lo, hi)
	}
	wg.Wait()
	var all []rankedStudyHit
	for _, p := range parts {
		all = append(all, p...)
	}
	return sortRankedStudyHits(all, limit)
}

func searchStudyTitlesExactFast(dbPath, table, query string, limit int) []StudyHit {
	out := []StudyHit{}
	if !safeStudyTable(table) {
		return out
	}
	query = strings.TrimSpace(query)
	if query == "" || dbPath == "" {
		return out
	}
	foldedLower := strings.ToLower(foldSearchApostrophes(query))

	if IsBibleSearchCacheEnabled() {
		if ct, err := getCachedStudyTitles(dbPath, table); err == nil {
			var all []rankedStudyHit
			for i := range ct.rows {
				r := &ct.rows[i]
				if r.FoldedEntry == foldedLower {
					all = append(all, rankedStudyHit{
						hit:      StudyHit{Path: r.Path, Title: r.Title},
						rank:     0,
						entryLen: r.EntryLen,
						rawEntry: r.RawEntry,
					})
				}
			}
			return sortRankedStudyHits(all, limit)
		}
	}

	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	q := fmt.Sprintf(`SELECT path, entry FROM %s WHERE lower(%s) = lower(?) ORDER BY length(entry), entry`, table, sqlFoldApostrophes("entry"))
	args := []any{foldSearchApostrophes(query)}
	if limit > 0 {
		q += ` LIMIT ?`
		args = append(args, limit)
	}
	rows, err := conn.Query(q, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var hit StudyHit
		if err := rows.Scan(&hit.Path, &hit.Title); err != nil {
			continue
		}
		hit.Title = unescapeTitle(hit.Title)
		if hit.Path != "" {
			out = append(out, hit)
		}
	}
	return out
}

func searchStudyTitlesSameWordsCached(dbPath, table, query string) ([]StudyHit, bool) {
	if !IsBibleSearchCacheEnabled() || !safeStudyTable(table) || dbPath == "" {
		return nil, false
	}
	want := studyTitleWords(query)
	if len(want) < 2 {
		return nil, true
	}
	ct, err := getCachedStudyTitles(dbPath, table)
	if err != nil {
		return nil, false
	}
	key := strings.Join(want, " ")
	sortedWant := append([]string(nil), want...)
	sort.Strings(sortedWant)
	sortedKey := strings.Join(sortedWant, " ")

	var hits, reordered []StudyHit
	seen := map[string]struct{}{}
	seenOrder := map[string]struct{}{}
	reorderedMany := false

	for i := range ct.rows {
		r := &ct.rows[i]
		if r.RawEntry == "" {
			continue
		}
		got := studyTitleWords(r.RawEntry)
		joined := strings.Join(got, " ")
		if joined == key {
			if _, ok := seen[r.Path]; ok {
				continue
			}
			seen[r.Path] = struct{}{}
			hits = append(hits, StudyHit{Path: r.Path, Title: r.Title})
			if len(hits) > 1 {
				return nil, true
			}
			continue
		}
		sortedGot := append([]string(nil), got...)
		sort.Strings(sortedGot)
		if reorderedMany || strings.Join(sortedGot, " ") != sortedKey {
			continue
		}
		if _, ok := seenOrder[r.Path]; ok {
			continue
		}
		seenOrder[r.Path] = struct{}{}
		reordered = append(reordered, StudyHit{Path: r.Path, Title: r.Title})
		if len(reordered) > 1 {
			reorderedMany = true
			reordered = nil
		}
	}
	if len(hits) == 1 {
		return hits, true
	}
	if len(reordered) == 1 {
		return reordered, true
	}
	return nil, true
}

// --- Tier 1B: Lexicon Search ---

type lexiconRow struct {
	Topic      string
	LowerTopic string
	Def        string
	LowerDef   string
}

type cachedLexicon struct {
	path    string
	modTime time.Time
	size    int64
	rows    []lexiconRow
}

var (
	lexCacheMu    sync.Mutex
	lexCacheMap   = map[string]*cachedLexicon{}
	lexCacheOrder []string
)

func maxLexiconCacheEntries() int {
	bibleCacheMu.Lock()
	bMax := bibleCacheMax
	bibleCacheMu.Unlock()
	if bMax <= 2 {
		return 1
	}
	return 2
}

func getCachedLexicon(lexPath string) (*cachedLexicon, error) {
	info, err := os.Stat(lexPath)
	if err != nil {
		return nil, err
	}

	lexCacheMu.Lock()
	if cl, ok := lexCacheMap[lexPath]; ok && cl.size == info.Size() && cl.modTime.Equal(info.ModTime()) {
		touchLexOrderLocked(lexPath)
		lexCacheMu.Unlock()
		return cl, nil
	}
	lexCacheMu.Unlock()

	conn, err := OpenReadOnly(lexPath)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query(`SELECT COALESCE(Topic,''), COALESCE(Definition,'') FROM Lexicon`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []lexiconRow
	for rows.Next() {
		var topic, def string
		if err := rows.Scan(&topic, &def); err != nil || topic == "" {
			continue
		}
		list = append(list, lexiconRow{
			Topic:      topic,
			LowerTopic: strings.ToLower(topic),
			Def:        def,
			LowerDef:   strings.ToLower(def),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	cl := &cachedLexicon{
		path:    lexPath,
		modTime: info.ModTime(),
		size:    info.Size(),
		rows:    list,
	}
	if IsBibleSearchCacheEnabled() {
		maxEntries := maxLexiconCacheEntries()
		lexCacheMu.Lock()
		if IsBibleSearchCacheEnabled() && maxEntries > 0 {
			lexCacheMap[lexPath] = cl
			touchLexOrderLocked(lexPath)
			for len(lexCacheOrder) > maxEntries {
				evict := lexCacheOrder[0]
				lexCacheOrder = lexCacheOrder[1:]
				delete(lexCacheMap, evict)
			}
		}
		lexCacheMu.Unlock()
	}
	return cl, nil
}

func touchLexOrderLocked(path string) {
	for i, p := range lexCacheOrder {
		if p == path {
			lexCacheOrder = append(lexCacheOrder[:i], lexCacheOrder[i+1:]...)
			break
		}
	}
	lexCacheOrder = append(lexCacheOrder, path)
}

type rankedLexHit struct {
	topic  string
	def    string
	rank   int
	defPos int
}

func finalizeLexiconHits(hits []rankedLexHit, query string, offset, limit int) []LexiconHit {
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].rank != hits[j].rank {
			return hits[i].rank < hits[j].rank
		}
		if hits[i].defPos != hits[j].defPos {
			return hits[i].defPos < hits[j].defPos
		}
		return hits[i].topic < hits[j].topic
	})
	if offset >= len(hits) {
		return []LexiconHit{}
	}
	end := offset + limit
	if end > len(hits) {
		end = len(hits)
	}
	page := hits[offset:end]
	out := make([]LexiconHit, 0, len(page))
	for _, h := range page {
		label := h.topic
		if snip := lexiconSnippet(h.def, query); snip != "" && !strings.EqualFold(snip, h.topic) {
			label = h.topic + " — " + snip
		}
		out = append(out, LexiconHit{Topic: h.topic, Label: label})
	}
	return out
}

func searchLexiconTopicsFast(lexPath, query string, offset, limit int) []LexiconHit {
	out := []LexiconHit{}
	query = canonicalStrongTopic(query)
	if query == "" {
		return out
	}
	if limit <= 0 {
		limit = 80
	}
	if offset < 0 {
		offset = 0
	}
	lowerQ := strings.ToLower(query)

	if IsBibleSearchCacheEnabled() {
		if cl, err := getCachedLexicon(lexPath); err == nil {
			n := len(cl.rows)
			if n == 0 {
				return out
			}
			workers := concurrentWorkerCount(int64(n), 1000)
			parts := make([][]rankedLexHit, workers)
			chunk := (n + workers - 1) / workers
			var wg sync.WaitGroup
			for w := 0; w < workers; w++ {
				start := w * chunk
				if start >= n {
					break
				}
				end := start + chunk
				if end > n {
					end = n
				}
				wg.Add(1)
				go func(slot, s, e int) {
					defer wg.Done()
					var local []rankedLexHit
					for i := s; i < e; i++ {
						r := &cl.rows[i]
						topicMatch := strings.Contains(r.LowerTopic, lowerQ)
						defIdx := strings.Index(r.LowerDef, lowerQ)
						if !topicMatch && defIdx < 0 {
							continue
						}
						rank := 2
						if r.LowerTopic == lowerQ {
							rank = 0
						} else if strings.HasPrefix(r.LowerTopic, lowerQ) {
							rank = 1
						}
						defPos := 999999
						if defIdx >= 0 {
							defPos = defIdx + 1
						}
						local = append(local, rankedLexHit{
							topic:  r.Topic,
							def:    r.Def,
							rank:   rank,
							defPos: defPos,
						})
					}
					parts[slot] = local
				}(w, start, end)
			}
			wg.Wait()
			var all []rankedLexHit
			for _, p := range parts {
				all = append(all, p...)
			}
			return finalizeLexiconHits(all, query, offset, limit)
		}
	}

	// Streaming / low-RAM mode: concurrent rowid range scans in SQLite, ranked in Go.
	conn, err := OpenReadOnly(lexPath)
	if err != nil {
		return out
	}
	minID, maxID, ok := tableRowIDRange(conn, "Lexicon")
	if !ok {
		return out
	}
	total := maxID - minID + 1
	workers := concurrentWorkerCount(total, 1000)
	span := (total + int64(workers) - 1) / int64(workers)
	escaped := likeEscape(query)
	likePat := "%" + escaped + "%"
	q := `SELECT Topic, Definition FROM Lexicon WHERE rowid BETWEEN ? AND ? AND (Topic LIKE ? ESCAPE '\' OR Definition LIKE ? ESCAPE '\')`

	parts := make([][]rankedLexHit, workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		lo := minID + int64(w)*span
		if lo > maxID {
			break
		}
		hi := lo + span - 1
		if hi > maxID {
			hi = maxID
		}
		wg.Add(1)
		go func(slot int, startID, endID int64) {
			defer wg.Done()
			rows, err := conn.Query(q, startID, endID, likePat, likePat)
			if err != nil {
				return
			}
			defer rows.Close()
			var local []rankedLexHit
			for rows.Next() {
				var topic, def string
				if err := rows.Scan(&topic, &def); err != nil || topic == "" {
					continue
				}
				lt := strings.ToLower(topic)
				rank := 2
				if lt == lowerQ {
					rank = 0
				} else if strings.HasPrefix(lt, lowerQ) {
					rank = 1
				}
				defPos := 999999
				if idx := strings.Index(strings.ToLower(def), lowerQ); idx >= 0 {
					defPos = idx + 1
				}
				local = append(local, rankedLexHit{
					topic:  topic,
					def:    def,
					rank:   rank,
					defPos: defPos,
				})
			}
			parts[slot] = local
		}(w, lo, hi)
	}
	wg.Wait()
	var all []rankedLexHit
	for _, p := range parts {
		all = append(all, p...)
	}
	return finalizeLexiconHits(all, query, offset, limit)
}

// --- Tier 2A: Encyclopedia / Dictionary / EXLB Full-Text Content Search ---

func searchDataEntriesConcurrent(dbPath, table, query string, limit int) []string {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	if limit <= 0 {
		limit = 100
	}
	if query == "" {
		q := fmt.Sprintf("SELECT path FROM %s ORDER BY path LIMIT ?", table)
		rows, err := conn.Query(q, limit)
		if err != nil {
			return nil
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var p string
			if err := rows.Scan(&p); err == nil {
				out = append(out, p)
			}
		}
		return out
	}

	minID, maxID, ok := tableRowIDRange(conn, table)
	if !ok {
		return nil
	}
	total := maxID - minID + 1
	workers := concurrentWorkerCount(total, 500)
	span := (total + int64(workers) - 1) / int64(workers)
	likePat := "%" + query + "%"
	q := fmt.Sprintf("SELECT path FROM %s WHERE rowid BETWEEN ? AND ? AND (path LIKE ? OR content LIKE ?)", table)

	parts := make([][]string, workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		lo := minID + int64(w)*span
		if lo > maxID {
			break
		}
		hi := lo + span - 1
		if hi > maxID {
			hi = maxID
		}
		wg.Add(1)
		go func(slot int, startID, endID int64) {
			defer wg.Done()
			rows, err := conn.Query(q, startID, endID, likePat, likePat)
			if err != nil {
				return
			}
			defer rows.Close()
			var local []string
			for rows.Next() {
				var p string
				if err := rows.Scan(&p); err == nil {
					local = append(local, p)
				}
			}
			parts[slot] = local
		}(w, lo, hi)
	}
	wg.Wait()

	var out []string
	for _, p := range parts {
		out = append(out, p...)
	}
	sort.Strings(out)
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// --- Tier 2B: Reference Book Chapter Search ---

func searchBookChaptersConcurrent(bookDBPath, query string, limit int) []BookHit {
	out := []BookHit{}
	conn, err := OpenReadOnly(bookDBPath)
	if err != nil {
		return out
	}
	minID, maxID, ok := tableRowIDRange(conn, "Reference")
	if !ok {
		return out
	}
	total := maxID - minID + 1
	workers := concurrentWorkerCount(total, 200)
	span := (total + int64(workers) - 1) / int64(workers)
	likePat := "%" + likeEscape(query) + "%"
	q := `SELECT rowid, COALESCE(Chapter,''), Content FROM Reference WHERE rowid BETWEEN ? AND ? AND Content LIKE ? ESCAPE '\'`

	type rawBookHit struct {
		id      int
		title   string
		content string
	}
	parts := make([][]rawBookHit, workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		lo := minID + int64(w)*span
		if lo > maxID {
			break
		}
		hi := lo + span - 1
		if hi > maxID {
			hi = maxID
		}
		wg.Add(1)
		go func(slot int, startID, endID int64) {
			defer wg.Done()
			rows, err := conn.Query(q, startID, endID, likePat)
			if err != nil {
				return
			}
			defer rows.Close()
			var local []rawBookHit
			for rows.Next() {
				var h rawBookHit
				if err := rows.Scan(&h.id, &h.title, &h.content); err == nil {
					local = append(local, h)
				}
			}
			parts[slot] = local
		}(w, lo, hi)
	}
	wg.Wait()

	var all []rawBookHit
	for _, p := range parts {
		all = append(all, p...)
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].id < all[j].id
	})
	if limit > 0 && len(all) > limit {
		all = all[:limit]
	}
	out = make([]BookHit, 0, len(all))
	for _, h := range all {
		out = append(out, BookHit{
			ID:      h.id,
			Title:   h.title,
			Snippet: bookSnippet(h.content, query),
		})
	}
	return out
}
