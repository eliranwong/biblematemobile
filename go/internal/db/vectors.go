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
	vec                  []float32
}

var bibleVecCache struct {
	mu   sync.Mutex
	path string
	rows []storedVec
}

func loadBibleVectors(dbPath string) []storedVec {
	bibleVecCache.mu.Lock()
	defer bibleVecCache.mu.Unlock()
	if bibleVecCache.path == dbPath && bibleVecCache.rows != nil {
		return bibleVecCache.rows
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
	var out []storedVec
	for rows.Next() {
		var row storedVec
		var raw string
		if err := rows.Scan(&row.book, &row.chapter, &row.verse, &row.text, &raw); err != nil {
			continue
		}
		row.vec = decodeVector(raw)
		if len(row.vec) == 0 {
			continue
		}
		out = append(out, row)
	}
	bibleVecCache.path = dbPath
	bibleVecCache.rows = out
	return out
}

func SearchBibleVectors(dbPath string, queryVec []float32, topK int, bookFilter []int) []VectorHit {
	if len(queryVec) == 0 {
		return nil
	}
	allowed := map[int]bool{}
	for _, b := range bookFilter {
		allowed[b] = true
	}
	var hits []VectorHit
	for _, row := range loadBibleVectors(dbPath) {
		if len(allowed) > 0 && !allowed[row.book] {
			continue
		}
		hits = append(hits, VectorHit{
			Book: row.book, Chapter: row.chapter, Verse: row.verse, Text: row.text,
			Score: cosineSimilarity(queryVec, row.vec),
		})
	}
	sort.Slice(hits, func(i, j int) bool {
		return hits[i].Score > hits[j].Score
	})
	if topK > 0 && len(hits) > topK {
		hits = hits[:topK]
	}
	return hits
}

// EmbedQuery asks the local Ollama model paraphrase-multilingual for one 768-d vector.
func EmbedQuery(text string) ([]float32, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("empty query")
	}
	body, _ := json.Marshal(map[string]string{"model": "paraphrase-multilingual", "input": text})
	req, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:11434/api/embed", bytes.NewReader(body))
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
	vec         []float32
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
	entryVecCache.mu.Lock()
	defer entryVecCache.mu.Unlock()
	if entryVecCache.rows == nil {
		entryVecCache.rows = map[string][]entryVec{}
	}
	if rows, ok := entryVecCache.rows[key]; ok {
		return rows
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
	var out []entryVec
	for rows.Next() {
		var row entryVec
		var raw string
		if err := rows.Scan(&row.path, &row.entry, &raw); err != nil {
			continue
		}
		row.vec = decodeVector(raw)
		if row.path == "" || len(row.vec) == 0 {
			continue
		}
		out = append(out, row)
	}
	entryVecCache.rows[key] = out
	return out
}

// SearchStudySimilar ranks articles by meaning. The first call for a table parses its vectors and keeps them.
func SearchStudySimilar(dbPath, table string, queryVec []float32, topK int) []StudyHit {
	if len(queryVec) == 0 {
		return nil
	}
	var hits []StudyHit
	for _, row := range loadEntryVectors(dbPath, table) {
		hits = append(hits, StudyHit{Path: row.path, Title: unescapeTitle(row.entry), score: cosineSimilarity(queryVec, row.vec)})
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
