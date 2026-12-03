package db

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type VectorHit struct {
	Book    int     `json:"b"`
	Chapter int     `json:"c"`
	Verse   int     `json:"v"`
	Text    string  `json:"text"`
	Score   float64 `json:"score"`
}

type TopicVectorHit struct {
	Path  string  `json:"path"`
	Entry string  `json:"entry"`
	Score float64 `json:"score"`
}

func cosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		fa := float64(a[i])
		fb := float64(b[i])
		dot += fa * fb
		normA += fa * fa
		normB += fb * fb
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func normalizeVector(v []float32) []float32 {
	if len(v) == 0 {
		return nil
	}
	var sum float64
	for _, x := range v {
		fx := float64(x)
		sum += fx * fx
	}
	if sum == 0 {
		return nil
	}
	inv := float32(1.0 / math.Sqrt(sum))
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = x * inv
	}
	return out
}

func dotProduct(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
	}
	return dot
}

func decodeVector(raw string) []float32 {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "[[") {
		var nested [][]float32
		if json.Unmarshal([]byte(raw), &nested) == nil && len(nested) > 0 {
			return nested[0]
		}
	}
	var flat []float32
	if json.Unmarshal([]byte(raw), &flat) == nil {
		return flat
	}
	return nil
}

type storedVec struct {
	book, chapter, verse int
	text                 string
	vec                  []float32 // unit-normalized
}

var bibleVecCache struct {
	mu   sync.Mutex
	path string
	rows []storedVec
}

// ClearVectorCaches releases all cached Bible and study article embedding vectors.
func ClearVectorCaches() {
	bibleVecCache.mu.Lock()
	bibleVecCache.path = ""
	bibleVecCache.rows = nil
	bibleVecCache.mu.Unlock()

	entryVecCache.mu.Lock()
	entryVecCache.rows = nil
	entryVecCache.mu.Unlock()
}

func loadBibleVectors(dbPath string) []storedVec {
	if IsBibleSearchCacheEnabled() {
		bibleVecCache.mu.Lock()
		if bibleVecCache.path == dbPath && bibleVecCache.rows != nil {
			cached := bibleVecCache.rows
			bibleVecCache.mu.Unlock()
			return cached
		}
		bibleVecCache.mu.Unlock()
	}

	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query("SELECT book, chapter, verse, text, vector FROM vectors")
	if err != nil {
		return nil
	}
	defer rows.Close()

	type rawRow struct {
		book, chapter, verse int
		text, raw            string
	}
	var rawRows []rawRow
	for rows.Next() {
		var r rawRow
		if err := rows.Scan(&r.book, &r.chapter, &r.verse, &r.text, &r.raw); err != nil {
			continue
		}
		rawRows = append(rawRows, r)
	}
	n := len(rawRows)
	if n == 0 {
		return nil
	}

	// Parallelize JSON vector decoding & normalization across CPU cores.
	workers := concurrentWorkerCount(int64(n), 500)
	parts := make([][]storedVec, workers)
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
			local := make([]storedVec, 0, e-s)
			for i := s; i < e; i++ {
				rr := &rawRows[i]
				vec := normalizeVector(decodeVector(rr.raw))
				if len(vec) == 0 {
					continue
				}
				local = append(local, storedVec{
					book: rr.book, chapter: rr.chapter, verse: rr.verse,
					text: rr.text, vec: vec,
				})
			}
			parts[slot] = local
		}(w, start, end)
	}
	wg.Wait()

	out := make([]storedVec, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}

	if IsBibleSearchCacheEnabled() {
		bibleVecCache.mu.Lock()
		if IsBibleSearchCacheEnabled() {
			bibleVecCache.path = dbPath
			bibleVecCache.rows = out
		}
		bibleVecCache.mu.Unlock()
	}
	return out
}

func SearchBibleVectors(dbPath string, queryVec []float32, topK int, bookFilter []int) []VectorHit {
	qNorm := normalizeVector(queryVec)
	if len(qNorm) == 0 {
		return nil
	}
	rows := loadBibleVectors(dbPath)
	n := len(rows)
	if n == 0 {
		return nil
	}
	var allowed map[int]bool
	if len(bookFilter) > 0 {
		allowed = make(map[int]bool, len(bookFilter))
		for _, b := range bookFilter {
			allowed[b] = true
		}
	}

	workers := concurrentWorkerCount(int64(n), 1000)
	parts := make([][]VectorHit, workers)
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
			local := make([]VectorHit, 0, e-s)
			for i := s; i < e; i++ {
				row := &rows[i]
				if allowed != nil && !allowed[row.book] {
					continue
				}
				local = append(local, VectorHit{
					Book: row.book, Chapter: row.chapter, Verse: row.verse, Text: row.text,
					Score: dotProduct(qNorm, row.vec),
				})
			}
			sort.Slice(local, func(i, j int) bool {
				return local[i].Score > local[j].Score
			})
			if topK > 0 && len(local) > topK {
				local = local[:topK]
			}
			parts[slot] = local
		}(w, start, end)
	}
	wg.Wait()

	var hits []VectorHit
	for _, p := range parts {
		hits = append(hits, p...)
	}
	sort.Slice(hits, func(i, j int) bool {
		return hits[i].Score > hits[j].Score
	})
	if topK > 0 && len(hits) > topK {
		hits = hits[:topK]
	}
	return hits
}

// EmbedQuery asks the Ollama model paraphrase-multilingual for one 768-d vector.
// When baseURL is empty, it defaults to http://127.0.0.1:11434.
func EmbedQuery(text string, baseURL ...string) ([]float32, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("empty query")
	}
	server := ""
	if len(baseURL) > 0 {
		server = strings.TrimSpace(baseURL[0])
	}
	if server == "" {
		server = "http://127.0.0.1:11434"
	}
	server = strings.TrimRight(server, "/")
	if !strings.HasPrefix(server, "http://") && !strings.HasPrefix(server, "https://") {
		server = "http://" + server
	}
	body, _ := json.Marshal(map[string]string{"model": "paraphrase-multilingual", "input": text})
	req, err := http.NewRequest(http.MethodPost, server+"/api/embed", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama embed status %s", resp.Status)
	}
	var parsed struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	if len(parsed.Embeddings) == 0 || len(parsed.Embeddings[0]) == 0 {
		return nil, fmt.Errorf("empty embedding")
	}
	return parsed.Embeddings[0], nil
}

func vectorTableOK(table string) bool {
	switch table {
	case "Dictionary", "MSC", "KIT", "HAS", "DAC", "ISB", "DCG",
		"exlbt", "exlbt_tc", "exlbt_sc",
		"exlbp", "exlbp_tc", "exlbp_sc",
		"exlbl", "exlbl_tc", "exlbl_sc",
		"exlbn", "exlbn_tc", "exlbn_sc",
		"PROMISES", "PARALLEL":
		return true
	default:
		return false
	}
}

type entryVec struct {
	path, entry string
	vec         []float32 // unit-normalized
}

var entryVecCache struct {
	mu   sync.Mutex
	rows map[string][]entryVec
}

func loadEntryVectors(dbPath, table string) []entryVec {
	if !vectorTableOK(table) {
		return nil
	}
	key := dbPath + "\x00" + table
	if IsBibleSearchCacheEnabled() {
		entryVecCache.mu.Lock()
		if entryVecCache.rows != nil {
			if cached, ok := entryVecCache.rows[key]; ok {
				entryVecCache.mu.Unlock()
				return cached
			}
		}
		entryVecCache.mu.Unlock()
	}

	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query(fmt.Sprintf("SELECT path, entry, entry_vector FROM %s", table))
	if err != nil {
		return nil
	}
	defer rows.Close()

	type rawEntry struct {
		path, entry, raw string
	}
	var rawRows []rawEntry
	for rows.Next() {
		var r rawEntry
		if err := rows.Scan(&r.path, &r.entry, &r.raw); err != nil || r.path == "" {
			continue
		}
		rawRows = append(rawRows, r)
	}
	n := len(rawRows)
	if n == 0 {
		return nil
	}

	workers := concurrentWorkerCount(int64(n), 500)
	parts := make([][]entryVec, workers)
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
			local := make([]entryVec, 0, e-s)
			for i := s; i < e; i++ {
				rr := &rawRows[i]
				vec := normalizeVector(decodeVector(rr.raw))
				if len(vec) == 0 {
					continue
				}
				local = append(local, entryVec{
					path: rr.path, entry: unescapeTitle(rr.entry), vec: vec,
				})
			}
			parts[slot] = local
		}(w, start, end)
	}
	wg.Wait()

	out := make([]entryVec, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}

	if IsBibleSearchCacheEnabled() {
		entryVecCache.mu.Lock()
		if IsBibleSearchCacheEnabled() {
			if entryVecCache.rows == nil {
				entryVecCache.rows = map[string][]entryVec{}
			}
			entryVecCache.rows[key] = out
		}
		entryVecCache.mu.Unlock()
	}
	return out
}

// SearchStudySimilar ranks articles by meaning concurrently across CPU cores.
func SearchStudySimilar(dbPath, table string, queryVec []float32, topK int) []StudyHit {
	qNorm := normalizeVector(queryVec)
	if len(qNorm) == 0 {
		return nil
	}
	rows := loadEntryVectors(dbPath, table)
	n := len(rows)
	if n == 0 {
		return nil
	}

	workers := concurrentWorkerCount(int64(n), 1000)
	parts := make([][]StudyHit, workers)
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
			local := make([]StudyHit, 0, e-s)
			for i := s; i < e; i++ {
				row := &rows[i]
				local = append(local, StudyHit{
					Path: row.path, Title: row.entry, score: dotProduct(qNorm, row.vec),
				})
			}
			sort.Slice(local, func(i, j int) bool {
				return local[i].score > local[j].score
			})
			if topK > 0 && len(local) > topK {
				local = local[:topK]
			}
			parts[slot] = local
		}(w, start, end)
	}
	wg.Wait()

	var hits []StudyHit
	for _, p := range parts {
		hits = append(hits, p...)
	}
	sort.Slice(hits, func(i, j int) bool {
		return hits[i].score > hits[j].score
	})
	if topK > 0 && len(hits) > topK {
		hits = hits[:topK]
	}
	return hits
}

func SearchEntryVectors(dbPath, table string, queryVec []float32, topK int, hasPathCol bool) []TopicVectorHit {
	if !hasPathCol {
		return nil
	}
	similar := SearchStudySimilar(dbPath, table, queryVec, topK)
	out := make([]TopicVectorHit, 0, len(similar))
	for _, hit := range similar {
		out = append(out, TopicVectorHit{Path: hit.Path, Entry: hit.Title, Score: hit.score})
	}
	return out
}
