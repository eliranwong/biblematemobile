package db

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"os"
	"regexp"
	"sync"

	"modernc.org/sqlite"
)

var (
	poolMu   sync.RWMutex
	dbPool   = map[string]*sql.DB{}
	regexMu  sync.RWMutex
	regexMap = map[string]*regexp.Regexp{}
)

func init() {
	sqlite.MustRegisterScalarFunction("REGEXP", 2, func(ctx *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		if len(args) != 2 || args[0] == nil || args[1] == nil {
			return false, nil
		}
		pattern := fmt.Sprint(args[0])
		text := fmt.Sprint(args[1])
		re, err := getCompiledRegex(pattern)
		if err != nil {
			return false, err
		}
		return re.MatchString(text), nil
	})
}

func getCompiledRegex(pattern string) (*regexp.Regexp, error) {
	regexMu.RLock()
	re, ok := regexMap[pattern]
	regexMu.RUnlock()
	if ok {
		return re, nil
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	regexMu.Lock()
	if len(regexMap) > 512 {
		regexMap = map[string]*regexp.Regexp{}
	}
	regexMap[pattern] = re
	regexMu.Unlock()
	return re, nil
}

// OpenReadOnly returns a pooled read-only SQLite connection for the given path.
func OpenReadOnly(path string) (*sql.DB, error) {
	if path == "" {
		return nil, fmt.Errorf("empty database path")
	}
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	poolMu.RLock()
	conn, ok := dbPool[path]
	poolMu.RUnlock()
	if ok {
		return conn, nil
	}

	dsn := fmt.Sprintf("file:%s?mode=ro&_pragma=busy_timeout(5000)&_pragma=query_only(ON)&_pragma=temp_store(MEMORY)", path)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(8)
	conn.SetMaxIdleConns(2)

	poolMu.Lock()
	if existing, exists := dbPool[path]; exists {
		poolMu.Unlock()
		_ = conn.Close()
		return existing, nil
	}
	dbPool[path] = conn
	poolMu.Unlock()
	return conn, nil
}

// OpenReadWrite returns a pooled read-write SQLite connection.
func OpenReadWrite(path string) (*sql.DB, error) {
	poolMu.RLock()
	conn, ok := dbPool["rw:"+path]
	poolMu.RUnlock()
	if ok {
		return conn, nil
	}
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)", path)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	poolMu.Lock()
	dbPool["rw:"+path] = conn
	poolMu.Unlock()
	return conn, nil
}

// CloseAll closes all pooled SQLite connections cleanly.
func CloseAll() {
	poolMu.Lock()
	defer poolMu.Unlock()
	for k, c := range dbPool {
		_ = c.Close()
		delete(dbPool, k)
	}
}
