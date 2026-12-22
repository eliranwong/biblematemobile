package db

import (
	"fmt"
	"os"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	bibleSearchCacheEnabled atomic.Bool
	bibleCacheMu            sync.Mutex
	bibleCacheMax           = 4
	bibleCacheOrder         []string // most recently used at the end
	bibleCacheMap           = map[string]*cachedBible{}
)

func init() {
	bibleSearchCacheEnabled.Store(true)
}

// SetBibleSearchCacheEnabled toggles the in-memory Bible search cache.
// Disabling it immediately releases all cached Bibles from memory.
func SetBibleSearchCacheEnabled(enabled bool) {
	bibleSearchCacheEnabled.Store(enabled)
	if !enabled {
		ClearBibleSearchCache()
	}
}

// IsBibleSearchCacheEnabled reports whether the in-memory Bible search cache is active.
func IsBibleSearchCacheEnabled() bool {
	return bibleSearchCacheEnabled.Load()
}

// SetBibleSearchCacheMax sets the maximum number of Bibles kept in the LRU cache.
func SetBibleSearchCacheMax(maxBibles int) {
	bibleCacheMu.Lock()
	defer bibleCacheMu.Unlock()
	if maxBibles <= 0 {
		bibleCacheMax = 0
		bibleCacheMap = map[string]*cachedBible{}
		bibleCacheOrder = nil
		return
	}
	bibleCacheMax = maxBibles
	for len(bibleCacheOrder) > bibleCacheMax {
		evict := bibleCacheOrder[0]
		bibleCacheOrder = bibleCacheOrder[1:]
		delete(bibleCacheMap, evict)
	}
}

// ClearBibleSearchCache drops all cached Bibles, morphology, study titles, lexicons, and smart search indexes so their memory can be reclaimed.
func ClearBibleSearchCache() {
	bibleCacheMu.Lock()
	bibleCacheMap = map[string]*cachedBible{}
	bibleCacheOrder = nil
	bibleCacheMu.Unlock()
	ClearMorphologyCache()
	ClearStudySearchCaches()
	ClearFuzzyTitleCaches()
	ClearSmartSearchCaches()
}

type cachedVerse struct {
	Book       int
	Chapter    int
	Verse      int
	Rich       string
	Plain      string
	LowerPlain string
}

type cachedBible struct {
	path     string
	modTime  time.Time
	size     int64
	hasPlain bool
	verses   []cachedVerse
	index    map[[3]int]int
}

func getCachedBible(dbPath string) (*cachedBible, error) {
	info, err := os.Stat(dbPath)
	if err != nil {
		return nil, err
	}

	bibleCacheMu.Lock()
	if cb, ok := bibleCacheMap[dbPath]; ok && cb.size == info.Size() && cb.modTime.Equal(info.ModTime()) {
		touchCacheOrderLocked(dbPath)
		bibleCacheMu.Unlock()
		return cb, nil
	}
	bibleCacheMu.Unlock()

	cb, err := loadBibleForCache(dbPath, info)
	if err != nil {
		return nil, err
	}

	if !IsBibleSearchCacheEnabled() {
		return cb, nil
	}

	bibleCacheMu.Lock()
	if bibleCacheMax > 0 && IsBibleSearchCacheEnabled() {
		bibleCacheMap[dbPath] = cb
		touchCacheOrderLocked(dbPath)
		for len(bibleCacheOrder) > bibleCacheMax {
			evict := bibleCacheOrder[0]
			bibleCacheOrder = bibleCacheOrder[1:]
			delete(bibleCacheMap, evict)
		}
	}
	bibleCacheMu.Unlock()
	return cb, nil
}

func touchCacheOrderLocked(path string) {
	for i, p := range bibleCacheOrder {
		if p == path {
			bibleCacheOrder = append(bibleCacheOrder[:i], bibleCacheOrder[i+1:]...)
			break
		}
	}
	bibleCacheOrder = append(bibleCacheOrder, path)
}

func loadBibleForCache(dbPath string, info os.FileInfo) (*cachedBible, error) {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil, err
	}

	var hasPlainCount int
	_ = conn.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='VersesPlain'").Scan(&hasPlainCount)
	hasPlain := hasPlainCount > 0

	rows, err := conn.Query("SELECT Book, Chapter, Verse, Scripture FROM Verses")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	verses := make([]cachedVerse, 0, 31104)
	index := make(map[[3]int]int, 31104)

	for rows.Next() {
		var b, c, v int
		var rich string
		if err := rows.Scan(&b, &c, &v, &rich); err != nil {
			continue
		}
		cv := cachedVerse{
			Book:    b,
			Chapter: c,
			Verse:   v,
			Rich:    rich,
		}
		if !hasPlain {
			cv.Plain = rich
			cv.LowerPlain = strings.ToLower(rich)
		}
		key := [3]int{b, c, v}
		if _, exists := index[key]; !exists {
			index[key] = len(verses)
		}
		verses = append(verses, cv)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if hasPlain {
		pRows, err := conn.Query("SELECT Book, Chapter, Verse, Scripture FROM VersesPlain")
		if err == nil {
			defer pRows.Close()
			for pRows.Next() {
				var b, c, v int
				var plain string
				if err := pRows.Scan(&b, &c, &v, &plain); err != nil {
					continue
				}
				key := [3]int{b, c, v}
				if idx, ok := index[key]; ok {
					verses[idx].Plain = plain
					verses[idx].LowerPlain = strings.ToLower(plain)
				} else {
					index[key] = len(verses)
					verses = append(verses, cachedVerse{
						Book:       b,
						Chapter:    c,
						Verse:      v,
						Rich:       plain,
						Plain:      plain,
						LowerPlain: strings.ToLower(plain),
					})
				}
			}
		}
	}

	sort.Slice(verses, func(i, j int) bool {
		if verses[i].Book != verses[j].Book {
			return verses[i].Book < verses[j].Book
		}
		if verses[i].Chapter != verses[j].Chapter {
			return verses[i].Chapter < verses[j].Chapter
		}
		return verses[i].Verse < verses[j].Verse
	})
	index = make(map[[3]int]int, len(verses))
	for i, cv := range verses {
		key := [3]int{cv.Book, cv.Chapter, cv.Verse}
		if _, exists := index[key]; !exists {
			index[key] = i
		}
	}

	return &cachedBible{
		path:     dbPath,
		modTime:  info.ModTime(),
		size:     info.Size(),
		hasPlain: hasPlain,
		verses:   verses,
		index:    index,
	}, nil
}

type verseMatcher struct {
	literal          bool
	caseSensitive    bool
	query            string
	lowerQuery       string
	re               *regexp.Regexp
}

func newVerseMatcher(userInput string, searchMode int, caseSensitive bool) (*verseMatcher, error) {
	if searchMode == 1 {
		if !strings.ContainsFunc(userInput, isSearchApostrophe) {
			return &verseMatcher{
				literal:       true,
				caseSensitive: caseSensitive,
				query:         userInput,
				lowerQuery:    strings.ToLower(userInput),
			}, nil
		}
		_, pattern := literalVersePattern(userInput, caseSensitive)
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, err
		}
		return &verseMatcher{re: re}, nil
	}

	pattern := userInput
	if !caseSensitive && !strings.HasPrefix(pattern, "(?i)") {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return &verseMatcher{re: re}, nil
}

func (m *verseMatcher) match(plain, lowerPlain string) bool {
	if m.literal {
		if m.caseSensitive {
			return strings.Contains(plain, m.query)
		}
		return strings.Contains(lowerPlain, m.lowerQuery)
	}
	return m.re.MatchString(plain)
}

func (m *verseMatcher) matchRaw(plain string) bool {
	if m.literal {
		if m.caseSensitive {
			return strings.Contains(plain, m.query)
		}
		return strings.Contains(strings.ToLower(plain), m.lowerQuery)
	}
	return m.re.MatchString(plain)
}

// count is the number of times the query occurs in one verse.
// A verse that contains the word twice counts as two.
func (m *verseMatcher) count(plain, lowerPlain string) int {
	if m.literal {
		q := m.query
		text := plain
		if !m.caseSensitive {
			q = m.lowerQuery
			text = lowerPlain
		}
		if q == "" {
			return 0
		}
		return strings.Count(text, q)
	}
	if m.re == nil {
		return 0
	}
	return len(m.re.FindAllStringIndex(plain, -1))
}

func (m *verseMatcher) countRaw(plain string) int {
	if m.literal && !m.caseSensitive {
		return m.count(plain, strings.ToLower(plain))
	}
	return m.count(plain, plain)
}

type searchHit struct {
	Book    int
	Chapter int
	Verse   int
	Text    string
}

type bibleSearchOutput struct {
	Hits             []searchHit
	BookCounts       map[int]int
	ChapterCounts    map[string]int
	HitCounts        map[int]int
	HitChapterCounts map[string]int
}

func searchWorkerCount(totalItems int) int {
	if totalItems < 1000 {
		return 1
	}
	w := runtime.NumCPU()
	if w < 1 {
		w = 1
	}
	if w > 8 {
		w = 8
	}
	if w > totalItems {
		w = totalItems
	}
	return w
}

func searchSingleBible(
	dbPath string,
	bookFilter []int,
	m *verseMatcher,
	versesLimit int,
	uncapped bool,
	htmlOut bool,
) bibleSearchOutput {
	if IsBibleSearchCacheEnabled() {
		if cb, err := getCachedBible(dbPath); err == nil {
			return searchCachedBible(cb, bookFilter, m, versesLimit, uncapped, htmlOut)
		}
	}
	return searchStreamingBible(dbPath, bookFilter, m, versesLimit, uncapped, htmlOut)
}

func searchCachedBible(
	cb *cachedBible,
	bookFilter []int,
	m *verseMatcher,
	versesLimit int,
	uncapped bool,
	htmlOut bool,
) bibleSearchOutput {
	out := bibleSearchOutput{
		BookCounts:       map[int]int{},
		ChapterCounts:    map[string]int{},
		HitCounts:        map[int]int{},
		HitChapterCounts: map[string]int{},
	}
	n := len(cb.verses)
	if n == 0 {
		return out
	}

	var allowed map[int]bool
	if len(bookFilter) > 0 {
		allowed = make(map[int]bool, len(bookFilter))
		for _, b := range bookFilter {
			allowed[b] = true
		}
	}

	workers := searchWorkerCount(n)
	type chunkRes struct {
		indices []int
		bc      map[int]int
		cc      map[string]int
		hc      map[int]int
		hcc     map[string]int
	}
	parts := make([]chunkRes, workers)
	chunkSize := (n + workers - 1) / workers

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		start := w * chunkSize
		if start >= n {
			break
		}
		end := start + chunkSize
		if end > n {
			end = n
		}
		wg.Add(1)
		go func(slot, s, e int) {
			defer wg.Done()
			localBC := map[int]int{}
			localCC := map[string]int{}
			localHC := map[int]int{}
			localHCC := map[string]int{}
			var localIdx []int
			for i := s; i < e; i++ {
				v := &cb.verses[i]
				if allowed != nil && !allowed[v.Book] {
					continue
				}
				if m.match(v.Plain, v.LowerPlain) {
					hits := m.count(v.Plain, v.LowerPlain)
					if hits < 1 {
						hits = 1
					}
					key := strconv.Itoa(v.Book) + ":" + strconv.Itoa(v.Chapter)
					localBC[v.Book]++
					localCC[key]++
					localHC[v.Book] += hits
					localHCC[key] += hits
					localIdx = append(localIdx, i)
				}
			}
			parts[slot] = chunkRes{indices: localIdx, bc: localBC, cc: localCC, hc: localHC, hcc: localHCC}
		}(w, start, end)
	}
	wg.Wait()

	totalHits := 0
	for _, p := range parts {
		for k, v := range p.bc {
			out.BookCounts[k] += v
		}
		for k, v := range p.cc {
			out.ChapterCounts[k] += v
		}
		for k, v := range p.hc {
			out.HitCounts[k] += v
		}
		for k, v := range p.hcc {
			out.HitChapterCounts[k] += v
		}
		totalHits += len(p.indices)
	}

	capHits := totalHits
	if !uncapped && capHits > versesLimit {
		capHits = versesLimit
	}
	out.Hits = make([]searchHit, 0, capHits)
	for _, p := range parts {
		for _, idx := range p.indices {
			if !uncapped && len(out.Hits) >= versesLimit {
				break
			}
			v := &cb.verses[idx]
			txt := v.Plain
			if htmlOut {
				txt = v.Rich
			}
			out.Hits = append(out.Hits, searchHit{
				Book:    v.Book,
				Chapter: v.Chapter,
				Verse:   v.Verse,
				Text:    txt,
			})
		}
		if !uncapped && len(out.Hits) >= versesLimit {
			break
		}
	}
	return out
}

func searchStreamingBible(
	dbPath string,
	bookFilter []int,
	m *verseMatcher,
	versesLimit int,
	uncapped bool,
	htmlOut bool,
) bibleSearchOutput {
	out := bibleSearchOutput{
		BookCounts:       map[int]int{},
		ChapterCounts:    map[string]int{},
		HitCounts:        map[int]int{},
		HitChapterCounts: map[string]int{},
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}

	var hasPlainCount int
	_ = conn.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='VersesPlain'").Scan(&hasPlainCount)
	hasPlain := hasPlainCount > 0

	table := "Verses"
	if hasPlain {
		table = "VersesPlain"
	}

	where := ""
	if len(bookFilter) > 0 {
		strs := make([]string, len(bookFilter))
		for i, b := range bookFilter {
			strs[i] = strconv.Itoa(b)
		}
		where = " WHERE Book IN (" + strings.Join(strs, ",") + ")"
	}

	q := fmt.Sprintf("SELECT Book, Chapter, Verse, Scripture FROM %s%s", table, where)
	rows, err := conn.Query(q)
	if err != nil {
		return out
	}
	defer rows.Close()

	type rawVerse struct {
		Book    int
		Chapter int
		Verse   int
		Text    string
	}
	type batchJob struct {
		seq   int
		items []rawVerse
	}
	type batchOut struct {
		seq  int
		hits []searchHit
		bc   map[int]int
		cc   map[string]int
		hc   map[int]int
		hcc  map[string]int
	}

	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}
	if workers > 8 {
		workers = 8
	}

	jobs := make(chan batchJob, workers*2)
	results := make(chan batchOut, workers*2)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				localBC := map[int]int{}
				localCC := map[string]int{}
				localHC := map[int]int{}
				localHCC := map[string]int{}
				var localHits []searchHit
				for _, rv := range job.items {
					if m.matchRaw(rv.Text) {
						hits := m.countRaw(rv.Text)
						if hits < 1 {
							hits = 1
						}
						key := strconv.Itoa(rv.Book) + ":" + strconv.Itoa(rv.Chapter)
						localBC[rv.Book]++
						localCC[key]++
						localHC[rv.Book] += hits
						localHCC[key] += hits
						localHits = append(localHits, searchHit{
							Book:    rv.Book,
							Chapter: rv.Chapter,
							Verse:   rv.Verse,
							Text:    rv.Text,
						})
					}
				}
				results <- batchOut{seq: job.seq, hits: localHits, bc: localBC, cc: localCC, hc: localHC, hcc: localHCC}
			}
		}()
	}

	var collectWg sync.WaitGroup
	var batches []batchOut
	collectWg.Add(1)
	go func() {
		defer collectWg.Done()
		for r := range results {
			batches = append(batches, r)
		}
	}()

	const batchSize = 1024
	batch := make([]rawVerse, 0, batchSize)
	seq := 0
	for rows.Next() {
		var rv rawVerse
		if err := rows.Scan(&rv.Book, &rv.Chapter, &rv.Verse, &rv.Text); err != nil {
			continue
		}
		batch = append(batch, rv)
		if len(batch) >= batchSize {
			jobs <- batchJob{seq: seq, items: batch}
			seq++
			batch = make([]rawVerse, 0, batchSize)
		}
	}
	if len(batch) > 0 {
		jobs <- batchJob{seq: seq, items: batch}
	}
	close(jobs)
	wg.Wait()
	close(results)
	collectWg.Wait()

	for _, b := range batches {
		for k, v := range b.bc {
			out.BookCounts[k] += v
		}
		for k, v := range b.cc {
			out.ChapterCounts[k] += v
		}
		for k, v := range b.hc {
			out.HitCounts[k] += v
		}
		for k, v := range b.hcc {
			out.HitChapterCounts[k] += v
		}
		out.Hits = append(out.Hits, b.hits...)
	}

	sort.Slice(out.Hits, func(i, j int) bool {
		if out.Hits[i].Book != out.Hits[j].Book {
			return out.Hits[i].Book < out.Hits[j].Book
		}
		if out.Hits[i].Chapter != out.Hits[j].Chapter {
			return out.Hits[i].Chapter < out.Hits[j].Chapter
		}
		return out.Hits[i].Verse < out.Hits[j].Verse
	})
	if !uncapped && len(out.Hits) > versesLimit {
		out.Hits = out.Hits[:versesLimit]
	}

	// Single-pass rich text fetch for matched verses (replaces N+1 per-verse queries).
	if hasPlain && htmlOut && len(out.Hits) > 0 {
		need := make(map[[3]int][]int, len(out.Hits))
		bookSet := map[int]bool{}
		for i, h := range out.Hits {
			key := [3]int{h.Book, h.Chapter, h.Verse}
			need[key] = append(need[key], i)
			bookSet[h.Book] = true
		}
		bookStrs := make([]string, 0, len(bookSet))
		for b := range bookSet {
			bookStrs = append(bookStrs, strconv.Itoa(b))
		}
		rq := "SELECT Book, Chapter, Verse, Scripture FROM Verses WHERE Book IN (" + strings.Join(bookStrs, ",") + ")"
		if rRows, err := conn.Query(rq); err == nil {
			defer rRows.Close()
			for rRows.Next() {
				var b, c, v int
				var rich string
				if err := rRows.Scan(&b, &c, &v, &rich); err != nil {
					continue
				}
				if idxs, ok := need[[3]int{b, c, v}]; ok {
					for _, idx := range idxs {
						out.Hits[idx].Text = rich
					}
				}
			}
		}
	}

	return out
}

// fetchRawVersesByRef retrieves rich Scripture text for a set of (Book, Chapter, Verse) coordinates.
// Uses the in-memory cache when enabled; otherwise performs a single-pass SQLite scan.
func fetchRawVersesByRef(dbPath string, refs [][3]int) map[[3]int]string {
	found := make(map[[3]int]string, len(refs))
	if dbPath == "" || len(refs) == 0 {
		return found
	}

	if IsBibleSearchCacheEnabled() {
		if cb, err := getCachedBible(dbPath); err == nil {
			for _, r := range refs {
				if idx, ok := cb.index[r]; ok {
					found[r] = cb.verses[idx].Rich
				}
			}
			return found
		}
	}

	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return found
	}
	need := make(map[[3]int]bool, len(refs))
	bookSet := map[int]bool{}
	for _, r := range refs {
		if r[0] > 0 && r[1] >= 0 && r[2] >= 0 {
			need[r] = true
			bookSet[r[0]] = true
		}
	}
	if len(need) == 0 {
		return found
	}
	bookStrs := make([]string, 0, len(bookSet))
	for b := range bookSet {
		bookStrs = append(bookStrs, strconv.Itoa(b))
	}
	q := "SELECT Book, Chapter, Verse, Scripture FROM Verses WHERE Book IN (" + strings.Join(bookStrs, ",") + ")"
	rows, err := conn.Query(q)
	if err != nil {
		return found
	}
	defer rows.Close()
	for rows.Next() {
		var b, c, v int
		var txt string
		if err := rows.Scan(&b, &c, &v, &txt); err != nil {
			continue
		}
		key := [3]int{b, c, v}
		if need[key] {
			found[key] = txt
		}
	}
	return found
}

// countPresentVersesCached counts refs using the in-memory Bible cache when enabled.
func countPresentVersesCached(dbPath string, refs [][3]int) (map[int]int, map[string]int, bool) {
	if !IsBibleSearchCacheEnabled() || dbPath == "" || len(refs) == 0 {
		return nil, nil, false
	}
	cb, err := getCachedBible(dbPath)
	if err != nil {
		return nil, nil, false
	}
	books := map[int]int{}
	chapters := map[string]int{}
	for _, r := range refs {
		if _, ok := cb.index[r]; ok {
			books[r[0]]++
			chapters[strconv.Itoa(r[0])+":"+strconv.Itoa(r[1])]++
		}
	}
	return books, chapters, true
}
