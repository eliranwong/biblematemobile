package db

import (
	"database/sql"
	"os"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

type morphEntry struct {
	Book    uint16
	Chapter uint16
	Verse   uint16
	CodeID  uint32
	MorphID uint32
}

type cachedMorphology struct {
	path       string
	modTime    time.Time
	size       int64
	codesLower []string
	morphs     []string
	byLex      map[string][]morphEntry
}

var (
	morphCacheMu sync.Mutex
	morphCache   *cachedMorphology
)

// ClearMorphologyCache releases the in-memory morphology inverted index.
func ClearMorphologyCache() {
	morphCacheMu.Lock()
	morphCache = nil
	morphCacheMu.Unlock()
}

func getCachedMorphology(morphDB string) (*cachedMorphology, error) {
	info, err := os.Stat(morphDB)
	if err != nil {
		return nil, err
	}

	morphCacheMu.Lock()
	if morphCache != nil && morphCache.path == morphDB && morphCache.size == info.Size() && morphCache.modTime.Equal(info.ModTime()) {
		cm := morphCache
		morphCacheMu.Unlock()
		return cm, nil
	}
	morphCacheMu.Unlock()

	cm, err := loadMorphologyCache(morphDB, info)
	if err != nil {
		return nil, err
	}

	if IsBibleSearchCacheEnabled() {
		morphCacheMu.Lock()
		if IsBibleSearchCacheEnabled() {
			morphCache = cm
		}
		morphCacheMu.Unlock()
	}
	return cm, nil
}

func loadMorphologyCache(morphDB string, info os.FileInfo) (*cachedMorphology, error) {
	conn, err := OpenReadOnly(morphDB)
	if err != nil {
		return nil, err
	}

	rows, err := conn.Query(`SELECT Book, Chapter, Verse, LexicalEntry, MorphologyCode, Morphology FROM morphology`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	codeIdx := map[string]uint32{}
	morphIdx := map[string]uint32{}
	var codesLower []string
	var morphs []string
	byLex := make(map[string][]morphEntry, 16384)

	for rows.Next() {
		var b, c, v int
		var lex, code, morph string
		if err := rows.Scan(&b, &c, &v, &lex, &code, &morph); err != nil {
			continue
		}
		comma := strings.IndexByte(lex, ',')
		if comma <= 0 {
			continue
		}
		lexKey := strings.ToUpper(lex[:comma])

		cl := strings.ToLower(code)
		cid, ok := codeIdx[cl]
		if !ok {
			cid = uint32(len(codesLower))
			codeIdx[cl] = cid
			codesLower = append(codesLower, cl)
		}
		mid, ok := morphIdx[morph]
		if !ok {
			mid = uint32(len(morphs))
			morphIdx[morph] = mid
			morphs = append(morphs, morph)
		}

		byLex[lexKey] = append(byLex[lexKey], morphEntry{
			Book:    uint16(b),
			Chapter: uint16(c),
			Verse:   uint16(v),
			CodeID:  cid,
			MorphID: mid,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &cachedMorphology{
		path:       morphDB,
		modTime:    info.ModTime(),
		size:       info.Size(),
		codesLower: codesLower,
		morphs:     morphs,
		byLex:      byLex,
	}, nil
}

type parsedMorphQuery struct {
	lexKey      string
	codeFilters []string
	likeFilters []*regexp.Regexp
	bookAllowed map[uint16]bool
	chapter     uint16
}

func sqlLikeToRegexp(pattern string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString("(?is)^")
	for _, r := range pattern {
		switch r {
		case '%':
			b.WriteString(".*")
		case '_':
			b.WriteByte('.')
		default:
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	b.WriteByte('$')
	return regexp.MustCompile(b.String())
}

func parseMorphQuery(query string, books []int, chapter int) (*parsedMorphQuery, bool) {
	m := morphQueryRe.FindStringSubmatch(strings.TrimSpace(query))
	if m == nil {
		return nil, false
	}
	pq := &parsedMorphQuery{
		lexKey:  strings.ToUpper(m[1]),
		chapter: uint16(chapter),
	}
	for _, part := range strings.Split(m[2], "|") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if code, ok := strings.CutPrefix(part, "@"); ok {
			if code == "" || !morphCodeRe.MatchString(code) {
				continue
			}
			pq.codeFilters = append(pq.codeFilters, strings.ToLower(code))
			continue
		}
		if !morphLikeRe.MatchString(part) {
			continue
		}
		pq.likeFilters = append(pq.likeFilters, sqlLikeToRegexp(part))
	}
	if len(books) > 0 {
		pq.bookAllowed = make(map[uint16]bool, len(books))
		for _, b := range books {
			if b > 0 {
				pq.bookAllowed[uint16(b)] = true
			}
		}
	}
	return pq, true
}

func (pq *parsedMorphQuery) matches(e morphEntry, cm *cachedMorphology) bool {
	if pq.bookAllowed != nil && !pq.bookAllowed[e.Book] {
		return false
	}
	if pq.chapter > 0 && e.Chapter != pq.chapter {
		return false
	}
	if len(pq.codeFilters) > 0 {
		code := cm.codesLower[e.CodeID]
		for _, cf := range pq.codeFilters {
			if code != cf && !strings.HasPrefix(code, cf+".") {
				return false
			}
		}
	}
	if len(pq.likeFilters) > 0 {
		morph := cm.morphs[e.MorphID]
		for _, lf := range pq.likeFilters {
			if !lf.MatchString(morph) {
				return false
			}
		}
	}
	return true
}

func morphologyRefsCached(morphDB, query string, books []int, chapter, limit int) ([][3]int, bool, bool) {
	if !IsBibleSearchCacheEnabled() {
		return nil, false, false
	}
	pq, ok := parseMorphQuery(query, books, chapter)
	if !ok {
		return nil, false, true
	}
	cm, err := getCachedMorphology(morphDB)
	if err != nil {
		return nil, false, false
	}
	entries := cm.byLex[pq.lexKey]
	if len(entries) == 0 {
		return [][3]int{}, false, true
	}
	seen := make(map[[3]int]struct{}, len(entries))
	refs := make([][3]int, 0, len(entries))
	for _, e := range entries {
		if !pq.matches(e, cm) {
			continue
		}
		ref := [3]int{int(e.Book), int(e.Chapter), int(e.Verse)}
		if _, exists := seen[ref]; !exists {
			seen[ref] = struct{}{}
			refs = append(refs, ref)
		}
	}
	sort.Slice(refs, func(i, j int) bool {
		if refs[i][0] != refs[j][0] {
			return refs[i][0] < refs[j][0]
		}
		if refs[i][1] != refs[j][1] {
			return refs[i][1] < refs[j][1]
		}
		return refs[i][2] < refs[j][2]
	})
	limited := false
	if limit > 0 && len(refs) > limit {
		refs = refs[:limit]
		limited = true
	}
	return refs, limited, true
}

func morphologyBreakdownCached(morphDB, query string, books []int, chapter int) ([]MorphCount, bool) {
	if !IsBibleSearchCacheEnabled() {
		return nil, false
	}
	pq, ok := parseMorphQuery(query, books, chapter)
	if !ok {
		return []MorphCount{}, true
	}
	cm, err := getCachedMorphology(morphDB)
	if err != nil {
		return nil, false
	}
	entries := cm.byLex[pq.lexKey]
	if len(entries) == 0 {
		return []MorphCount{}, true
	}
	counts := map[uint32]int{}
	for _, e := range entries {
		if pq.matches(e, cm) {
			counts[e.MorphID]++
		}
	}
	out := make([]MorphCount, 0, len(counts))
	for mid, cnt := range counts {
		label := strings.TrimRight(cm.morphs[mid], ",")
		if label != "" && cnt > 0 {
			out = append(out, MorphCount{Morphology: label, Count: cnt})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Morphology < out[j].Morphology
	})
	if len(out) > 25 {
		out = out[:25]
	}
	return out, true
}

func morphologyRowIDRange(conn *sql.DB) (int64, int64, bool) {
	var minID, maxID sql.NullInt64
	if err := conn.QueryRow(`SELECT MIN(rowid), MAX(rowid) FROM morphology`).Scan(&minID, &maxID); err != nil {
		return 0, 0, false
	}
	if !minID.Valid || !maxID.Valid || maxID.Int64 < minID.Int64 {
		return 0, 0, false
	}
	return minID.Int64, maxID.Int64, true
}

func morphologyRefsConcurrentSQL(morphDB, clause string, args []any, limit int) ([][3]int, bool) {
	conn, err := OpenReadOnly(morphDB)
	if err != nil {
		return [][3]int{}, false
	}
	minID, maxID, ok := morphologyRowIDRange(conn)
	if !ok {
		return [][3]int{}, false
	}

	total := maxID - minID + 1
	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}
	if workers > 8 {
		workers = 8
	}
	if total < 10000 {
		workers = 1
	}

	span := (total + int64(workers) - 1) / int64(workers)
	parts := make([][][3]int, workers)
	q := `SELECT DISTINCT Book, Chapter, Verse FROM morphology WHERE rowid BETWEEN ? AND ? AND ` + clause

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
			qArgs := make([]any, 0, len(args)+2)
			qArgs = append(qArgs, startID, endID)
			qArgs = append(qArgs, args...)
			rows, err := conn.Query(q, qArgs...)
			if err != nil {
				return
			}
			defer rows.Close()
			var local [][3]int
			for rows.Next() {
				var b, c, v int
				if err := rows.Scan(&b, &c, &v); err == nil {
					local = append(local, [3]int{b, c, v})
				}
			}
			parts[slot] = local
		}(w, lo, hi)
	}
	wg.Wait()

	seen := map[[3]int]struct{}{}
	refs := [][3]int{}
	for _, p := range parts {
		for _, r := range p {
			if _, exists := seen[r]; !exists {
				seen[r] = struct{}{}
				refs = append(refs, r)
			}
		}
	}
	sort.Slice(refs, func(i, j int) bool {
		if refs[i][0] != refs[j][0] {
			return refs[i][0] < refs[j][0]
		}
		if refs[i][1] != refs[j][1] {
			return refs[i][1] < refs[j][1]
		}
		return refs[i][2] < refs[j][2]
	})
	limited := false
	if limit > 0 && len(refs) > limit {
		refs = refs[:limit]
		limited = true
	}
	return refs, limited
}

func morphologyBreakdownConcurrentSQL(morphDB, clause string, args []any) []MorphCount {
	conn, err := OpenReadOnly(morphDB)
	if err != nil {
		return []MorphCount{}
	}
	minID, maxID, ok := morphologyRowIDRange(conn)
	if !ok {
		return []MorphCount{}
	}

	total := maxID - minID + 1
	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}
	if workers > 8 {
		workers = 8
	}
	if total < 10000 {
		workers = 1
	}

	span := (total + int64(workers) - 1) / int64(workers)
	parts := make([]map[string]int, workers)
	q := `SELECT Morphology, COUNT(*) FROM morphology WHERE rowid BETWEEN ? AND ? AND ` + clause + ` GROUP BY Morphology`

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
			qArgs := make([]any, 0, len(args)+2)
			qArgs = append(qArgs, startID, endID)
			qArgs = append(qArgs, args...)
			rows, err := conn.Query(q, qArgs...)
			if err != nil {
				return
			}
			defer rows.Close()
			local := map[string]int{}
			for rows.Next() {
				var morph string
				var cnt int
				if err := rows.Scan(&morph, &cnt); err == nil {
					local[morph] += cnt
				}
			}
			parts[slot] = local
		}(w, lo, hi)
	}
	wg.Wait()

	merged := map[string]int{}
	for _, p := range parts {
		for k, v := range p {
			merged[k] += v
		}
	}
	out := make([]MorphCount, 0, len(merged))
	for k, v := range merged {
		label := strings.TrimRight(k, ",")
		if label != "" && v > 0 {
			out = append(out, MorphCount{Morphology: label, Count: v})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Morphology < out[j].Morphology
	})
	if len(out) > 25 {
		out = out[:25]
	}
	return out
}
