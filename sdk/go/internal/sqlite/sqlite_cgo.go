//go:build cgo && linux

// SPDX-License-Identifier: MIT
package sqlite

/*
#cgo LDFLAGS: -lsqlite3
#include <sqlite3.h>
#include <stdlib.h>
#include <stdatomic.h>
typedef struct { _Atomic int canceled; int busy_ms; } mca_go_sql_request;
static mca_go_sql_request* mca_go_sql_start(sqlite3 *db,int busy_ms);
static int mca_go_sql_busy(void *p,int count){mca_go_sql_request *r=p;if(atomic_load(&r->canceled)||count>=r->busy_ms)return 0;sqlite3_sleep(1);return !atomic_load(&r->canceled);}
static int mca_go_sql_progress(void *p){return atomic_load(&((mca_go_sql_request*)p)->canceled);}
static mca_go_sql_request* mca_go_sql_start(sqlite3 *db,int busy_ms){mca_go_sql_request *r=calloc(1,sizeof(*r));if(!r)return NULL;r->busy_ms=busy_ms;sqlite3_busy_handler(db,mca_go_sql_busy,r);sqlite3_progress_handler(db,1000,mca_go_sql_progress,r);return r;}
static void mca_go_sql_cancel(sqlite3 *db,mca_go_sql_request *r){atomic_store(&r->canceled,1);sqlite3_interrupt(db);}
static void mca_go_sql_finish(sqlite3 *db,mca_go_sql_request *r){sqlite3_progress_handler(db,0,NULL,NULL);sqlite3_busy_handler(db,NULL,NULL);free(r);}
static int mca_go_sql_defensive(sqlite3 *db){int old;sqlite3_enable_load_extension(db,0);return sqlite3_db_config(db,SQLITE_DBCONFIG_DEFENSIVE,1,&old);}
static int mca_go_sql_text(sqlite3_stmt *s,int i,const char *p,int n){return sqlite3_bind_text(s,i,p,n,SQLITE_TRANSIENT);}
static int mca_go_sql_blob(sqlite3_stmt *s,int i,const void *p,int n){return sqlite3_bind_blob(s,i,p,n,SQLITE_TRANSIENT);}
*/
import "C"
import (
	"context"
	m "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go"
	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
	"git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/internal/failure"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"
)

type backend struct {
	pending    chan struct{}
	finish     func()
	ptr        *C.sqlite3
	gate       chan struct{}
	closed     atomic.Bool
	options    Options
	path       string
	done       chan struct{}
	closeError error
}

func Available() bool  { return true }
func Version() string  { return C.GoString(C.sqlite3_libversion()) }
func SourceID() string { return C.GoString(C.sqlite3_sourceid()) }
func storage(ctx context.Context, outcome m.ExecutionOutcome) error {
	code := sdk.STORAGE_ERROR
	if ctx != nil && ctx.Err() != nil {
		if ctx.Err() == context.Canceled {
			code = sdk.REQUEST_CANCELLED
		} else {
			code = sdk.REQUEST_DEADLINE_EXCEEDED
		}
	}
	options := sdk.Options{Outcome: outcome}
	if ctx != nil {
		options.Cause = ctx.Err()
	}
	e, _ := sdk.New(code, options)
	return e
}
func normalize(o Options) (Options, error) {
	d := DefaultOptions()
	if o.BusyMilliseconds == 0 && !o.NoBusyWait {
		o.BusyMilliseconds = d.BusyMilliseconds
	}
	if o.CacheKiB == 0 {
		o.CacheKiB = d.CacheKiB
	}
	if o.MaximumValueBytes == 0 {
		o.MaximumValueBytes = d.MaximumValueBytes
	}
	if o.MaximumQueryBytes == 0 {
		o.MaximumQueryBytes = d.MaximumQueryBytes
	}
	if o.MinimumFreeBytes == 0 && !o.AllowZeroMinimumFree {
		o.MinimumFreeBytes = d.MinimumFreeBytes
	}
	if o.Timeout == 0 {
		o.Timeout = d.Timeout
	}
	if o.Mode > Existing || o.BusyMilliseconds < 0 || o.BusyMilliseconds > 60000 || o.CacheKiB < 256 || o.CacheKiB > 1048576 || o.MaximumValueBytes < 1024 || o.MaximumValueBytes > 1<<30 || o.MaximumQueryBytes < 1024 || o.MaximumQueryBytes > 1<<30 || o.MaximumDatabaseBytes != 0 && o.MaximumDatabaseBytes < 1<<20 || o.Timeout <= 0 || o.Timeout > 24*time.Hour {
		return o, failure.New(sdk.INVALID_CONFIGURATION)
	}
	return o, nil
}
func private(path string, mode OpenMode) (os.FileInfo, bool, error) {
	parent := filepath.Dir(path)
	resolved, e := filepath.EvalSymlinks(parent)
	if e != nil || resolved != parent {
		return nil, false, failure.New(sdk.STORAGE_ERROR)
	}
	stat, e := os.Lstat(parent)
	if e != nil || !stat.IsDir() || stat.Mode().Perm()&0077 != 0 {
		return nil, false, failure.New(sdk.STORAGE_ERROR)
	}
	owner, ok := stat.Sys().(*syscall.Stat_t)
	if !ok || int(owner.Uid) != os.Getuid() {
		return nil, false, failure.New(sdk.STORAGE_ERROR)
	}
	var file *os.File
	created := false
	if mode != Existing {
		file, e = os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
		created = e == nil
	}
	if file != nil {
		if e = file.Sync(); e != nil {
			_ = file.Close()
			return nil, false, failure.New(sdk.STORAGE_ERROR)
		}
		_ = file.Close()
		dir, e := os.Open(parent)
		if e != nil {
			return nil, false, failure.New(sdk.STORAGE_ERROR)
		}
		e = dir.Sync()
		_ = dir.Close()
		if e != nil {
			return nil, false, failure.New(sdk.STORAGE_ERROR)
		}
	} else if mode != Existing && (mode == Exclusive || !os.IsExist(e)) {
		return nil, false, failure.New(sdk.STORAGE_ERROR)
	}
	stat, e = os.Lstat(path)
	if e != nil || !stat.Mode().IsRegular() || stat.Mode().Perm()&0077 != 0 {
		return nil, false, failure.New(sdk.STORAGE_ERROR)
	}
	owner, ok = stat.Sys().(*syscall.Stat_t)
	if !ok || int(owner.Uid) != os.Getuid() || owner.Nlink != 1 {
		return nil, false, failure.New(sdk.STORAGE_ERROR)
	}
	return stat, created, nil
}
func Open(ctx context.Context, path string, options Options) (*DB, error) {
	if ctx == nil || path == "" || strings.ContainsRune(path, 0) {
		return nil, failure.New(sdk.INVALID_CONFIGURATION)
	}
	if ctx.Err() != nil {
		return nil, storage(ctx, m.NotSubmitted)
	}
	o, e := normalize(options)
	if e != nil {
		return nil, e
	}
	if Version() != "3.37.2" || C.sqlite3_threadsafe() == 0 {
		return nil, failure.New(sdk.DEPENDENCY_UNAVAILABLE)
	}
	path, e = filepath.Abs(path)
	if e != nil {
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	before, created, e := private(path, o.Mode)
	if e != nil {
		return nil, e
	}
	db := &DB{state: &backend{gate: make(chan struct{}, 1), pending: make(chan struct{}, 257), options: o, path: path, done: make(chan struct{})}}
	if created {
		if e = db.Space(); e != nil {
			return nil, e
		}
	}
	name := C.CString(path)
	defer C.free(unsafe.Pointer(name))
	status := C.sqlite3_open_v2(name, &db.state.ptr, C.SQLITE_OPEN_READWRITE|C.SQLITE_OPEN_FULLMUTEX|C.SQLITE_OPEN_NOFOLLOW, nil)
	if status != C.SQLITE_OK {
		if db.state.ptr != nil {
			C.sqlite3_close_v2(db.state.ptr)
		}
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	after, err := os.Lstat(path)
	if err != nil || !os.SameFile(before, after) {
		_ = db.Close()
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	if C.mca_go_sql_defensive(db.state.ptr) != C.SQLITE_OK {
		_ = db.Close()
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	C.sqlite3_limit(db.state.ptr, C.SQLITE_LIMIT_LENGTH, C.int(o.MaximumValueBytes))
	C.sqlite3_limit(db.state.ptr, C.SQLITE_LIMIT_SQL_LENGTH, 16777216)
	C.sqlite3_limit(db.state.ptr, C.SQLITE_LIMIT_ATTACHED, 0)
	C.sqlite3_limit(db.state.ptr, C.SQLITE_LIMIT_EXPR_DEPTH, 64)
	for _, sql := range []string{"PRAGMA trusted_schema=OFF", "PRAGMA foreign_keys=ON", "PRAGMA journal_mode=DELETE", "PRAGMA synchronous=FULL", "PRAGMA cache_size=-" + strconv.Itoa(o.CacheKiB)} {
		if _, e = db.Exec(ctx, sql); e != nil {
			_ = db.Close()
			return nil, e
		}
	}
	page, e := db.Query(ctx, "PRAGMA page_size", 1)
	if e != nil || len(page.Rows) != 1 {
		_ = db.Close()
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	size, ok := page.Rows[0][0].(int64)
	if !ok || size < 1 {
		_ = db.Close()
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	maximum := int64(4294967294)
	if o.MaximumDatabaseBytes != 0 {
		maximum = min(maximum, o.MaximumDatabaseBytes/size)
	}
	pages, e := db.Query(ctx, "PRAGMA page_count", 1)
	if e != nil || len(pages.Rows) != 1 || pages.Rows[0][0].(int64) > maximum {
		_ = db.Close()
		return nil, failure.New(sdk.STORAGE_ERROR)
	}
	if _, e = db.Exec(ctx, "PRAGMA max_page_count="+strconv.FormatInt(maximum, 10)); e != nil {
		_ = db.Close()
		return nil, e
	}
	return db, nil
}
func (db *DB) Space() error {
	if db == nil || db.state == nil {
		return failure.New(sdk.STORAGE_ERROR)
	}
	var stat syscall.Statfs_t
	if syscall.Statfs(filepath.Dir(db.state.path), &stat) != nil {
		return failure.New(sdk.STORAGE_ERROR)
	}
	if stat.Bsize <= 0 {
		return failure.New(sdk.STORAGE_ERROR)
	}
	unit := uint64(stat.Bsize)
	needed := db.state.options.MinimumFreeBytes / unit
	if db.state.options.MinimumFreeBytes%unit != 0 {
		needed++
	}
	if stat.Bavail < needed {
		return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return nil
}
func (db *DB) enter(parent context.Context) (context.Context, func(), error) {
	if db == nil || db.state == nil || db.state.closed.Load() || parent == nil {
		return nil, nil, failure.New(sdk.STORAGE_ERROR)
	}
	select {
	case db.state.pending <- struct{}{}:
	default:
		return nil, nil, failure.New(sdk.QUEUE_LIMIT_EXCEEDED)
	}
	ctx, cancel := context.WithTimeout(parent, db.state.options.Timeout)
	select {
	case db.state.gate <- struct{}{}:
	case <-ctx.Done():
		<-db.state.pending
		cancel()
		return nil, nil, storage(ctx, m.NotSubmitted)
	}
	if db.state.closed.Load() || ctx.Err() != nil {
		<-db.state.gate
		<-db.state.pending
		cancel()
		return nil, nil, storage(ctx, m.NotSubmitted)
	}
	request := C.mca_go_sql_start(db.state.ptr, C.int(db.state.options.BusyMilliseconds))
	if request == nil {
		<-db.state.gate
		<-db.state.pending
		cancel()
		return nil, nil, failure.New(sdk.MEMORY_ALLOCATION_FAILED)
	}
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { C.mca_go_sql_cancel(db.state.ptr, request); close(done) })
	var once sync.Once
	finish := func() {
		once.Do(func() {
			if !stop() {
				<-done
			}
			C.mca_go_sql_finish(db.state.ptr, request)
			cancel()
		})
	}
	db.state.finish = finish
	release := func() { finish(); db.state.finish = nil; <-db.state.gate; <-db.state.pending }

	return ctx, release, nil
}
func (db *DB) Close() error {
	if db == nil || db.state == nil {
		return nil
	}
	if db.state.closed.Swap(true) {
		<-db.state.done
		return db.state.closeError
	}
	defer close(db.state.done)
	db.state.gate <- struct{}{}
	defer func() { <-db.state.gate }()
	if C.sqlite3_close_v2(db.state.ptr) != C.SQLITE_OK {
		db.state.closeError = failure.New(sdk.STORAGE_ERROR)
		return db.state.closeError
	}
	db.state.ptr = nil
	return nil
}
func bind(stmt *C.sqlite3_stmt, args []any, maximum int) error {
	if int(C.sqlite3_bind_parameter_count(stmt)) != len(args) {
		return failure.New(sdk.INVALID_PARAMETER)
	}
	used := 0
	for _, arg := range args {
		used += 8
		switch v := arg.(type) {
		case string:
			used += len(v)
		case []byte:
			used += len(v)
		}
		if used > 64<<20 {
			return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
	}
	for i, arg := range args {
		index := C.int(i + 1)
		status := C.int(C.SQLITE_MISUSE)
		switch v := arg.(type) {
		case nil:
			status = C.sqlite3_bind_null(stmt, index)
		case bool:
			n := C.sqlite3_int64(0)
			if v {
				n = 1
			}
			status = C.sqlite3_bind_int64(stmt, index, n)
		case int:
			status = C.sqlite3_bind_int64(stmt, index, C.sqlite3_int64(v))
		case int64:
			status = C.sqlite3_bind_int64(stmt, index, C.sqlite3_int64(v))
		case uint32:
			status = C.sqlite3_bind_int64(stmt, index, C.sqlite3_int64(v))
		case uint64:
			if v > 9223372036854775807 {
				return failure.New(sdk.INVALID_PARAMETER)
			}
			status = C.sqlite3_bind_int64(stmt, index, C.sqlite3_int64(v))
		case string:
			if len(v) > maximum || !utf8.ValidString(v) {
				return failure.New(sdk.INVALID_PARAMETER)
			}
			raw := C.CString(v)
			status = C.mca_go_sql_text(stmt, index, raw, C.int(len(v)))
			C.free(unsafe.Pointer(raw))
		case []byte:
			if len(v) > maximum {
				return failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
			}
			if len(v) == 0 {
				status = C.sqlite3_bind_zeroblob(stmt, index, 0)
			} else {
				raw := C.CBytes(v)
				status = C.mca_go_sql_blob(stmt, index, raw, C.int(len(v)))
				C.free(raw)
			}
		}
		if status != C.SQLITE_OK {
			return failure.New(sdk.INVALID_PARAMETER)
		}
	}
	return nil
}
func (db *DB) prepare(ctx context.Context, sql string, args []any) (*C.sqlite3_stmt, error) {
	if ctx.Err() != nil {
		return nil, storage(ctx, m.NotSubmitted)
	}
	if len(sql) == 0 || len(sql) > 16777216 || strings.ContainsRune(sql, 0) {
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	text := C.CString(sql)
	defer C.free(unsafe.Pointer(text))
	var stmt *C.sqlite3_stmt
	var tail *C.char
	if C.sqlite3_prepare_v2(db.state.ptr, text, C.int(len(sql)), &stmt, &tail) != C.SQLITE_OK {
		return nil, &EngineError{status: int(C.sqlite3_extended_errcode(db.state.ptr)), cause: storage(ctx, m.NotSubmitted)}
	}
	if stmt == nil || strings.TrimSpace(C.GoString(tail)) != "" {
		if stmt != nil {
			C.sqlite3_finalize(stmt)
		}
		return nil, failure.New(sdk.INVALID_PARAMETER)
	}
	if e := bind(stmt, args, db.state.options.MaximumValueBytes); e != nil {
		C.sqlite3_finalize(stmt)
		return nil, e
	}
	return stmt, nil
}
func (db *DB) exec(ctx context.Context, sql string, args []any) (Result, error) {
	stmt, e := db.prepare(ctx, sql, args)
	if e != nil {
		return Result{}, e
	}
	defer C.sqlite3_finalize(stmt)
	readonly := C.sqlite3_stmt_readonly(stmt) != 0
	for {
		status := C.sqlite3_step(stmt)
		if status == C.SQLITE_ROW {
			continue
		}
		if status != C.SQLITE_DONE {
			outcome := m.NotSubmitted
			if !readonly {
				outcome = m.Ambiguous
			}
			return Result{}, &EngineError{status: int(C.sqlite3_extended_errcode(db.state.ptr)), cause: storage(ctx, outcome)}
		}
		result := Result{Changes: int64(C.sqlite3_changes64(db.state.ptr)), LastInsertID: int64(C.sqlite3_last_insert_rowid(db.state.ptr)), Committed: !readonly && C.sqlite3_get_autocommit(db.state.ptr) != 0}
		if readonly {
			result.Changes = 0
		}
		return result, nil
	}
}
func (db *DB) query(ctx context.Context, sql string, maximum int, args []any) (Page, error) {
	if maximum < 1 || maximum > 1000000 {
		return Page{}, failure.New(sdk.INVALID_PARAMETER)
	}
	stmt, e := db.prepare(ctx, sql, args)
	if e != nil {
		return Page{}, e
	}
	defer C.sqlite3_finalize(stmt)
	if C.sqlite3_stmt_readonly(stmt) == 0 {
		return Page{}, failure.New(sdk.INVALID_PARAMETER)
	}
	page := Page{Rows: [][]any{}}
	used := 0
	for {
		status := C.sqlite3_step(stmt)
		if status == C.SQLITE_DONE {
			return page, nil
		}
		if status != C.SQLITE_ROW {
			return Page{}, storage(ctx, m.NotSubmitted)
		}
		if len(page.Rows) == maximum {
			page.More = true
			return page, nil
		}
		columns := int(C.sqlite3_column_count(stmt))
		row := make([]any, columns)
		used += 8 * columns
		if used > db.state.options.MaximumQueryBytes {
			return Page{}, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
		}
		for i := 0; i < columns; i++ {
			column := C.int(i)
			switch C.sqlite3_column_type(stmt, column) {
			case C.SQLITE_NULL:
				row[i] = nil
			case C.SQLITE_INTEGER:
				row[i] = int64(C.sqlite3_column_int64(stmt, column))
			case C.SQLITE_TEXT:
				n := int(C.sqlite3_column_bytes(stmt, column))
				if n > db.state.options.MaximumQueryBytes-used {
					return Page{}, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
				}
				v := C.GoStringN((*C.char)(unsafe.Pointer(C.sqlite3_column_text(stmt, column))), C.int(n))
				if !utf8.ValidString(v) {
					return Page{}, failure.New(sdk.INVALID_ENCODING)
				}
				row[i] = v
				used += n
			case C.SQLITE_BLOB:
				n := int(C.sqlite3_column_bytes(stmt, column))
				if n > db.state.options.MaximumQueryBytes-used {
					return Page{}, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
				}
				row[i] = C.GoBytes(C.sqlite3_column_blob(stmt, column), C.int(n))
				used += n
			default:
				return Page{}, failure.New(sdk.INVALID_RESPONSE_FIELD)
			}
		}
		page.Rows = append(page.Rows, row)
	}
}
func (db *DB) Exec(parent context.Context, sql string, args ...any) (Result, error) {
	ctx, release, e := db.enter(parent)
	if e != nil {
		return Result{}, e
	}
	defer release()
	return db.exec(ctx, sql, args)
}
func (db *DB) Query(parent context.Context, sql string, maximum int, args ...any) (Page, error) {
	ctx, release, e := db.enter(parent)
	if e != nil {
		return Page{}, e
	}
	defer release()
	return db.query(ctx, sql, maximum, args)
}
func (t *Tx) Exec(sql string, args ...any) (Result, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.active {
		return Result{}, failure.New(sdk.STORAGE_ERROR)
	}
	return t.db.exec(t.ctx, sql, args)
}
func (t *Tx) Query(sql string, maximum int, args ...any) (Page, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.active {
		return Page{}, failure.New(sdk.STORAGE_ERROR)
	}
	return t.db.query(t.ctx, sql, maximum, args)
}
func (db *DB) Transaction(parent context.Context, callback func(*Tx) error) (TransactionResult, error) {
	return db.transaction(parent, callback, true)
}
func (db *DB) ReadTransaction(parent context.Context, callback func(*Tx) error) (TransactionResult, error) {
	return db.transaction(parent, callback, false)
}
func (db *DB) transaction(parent context.Context, callback func(*Tx) error, write bool) (TransactionResult, error) {
	if callback == nil {
		return TransactionResult{}, failure.New(sdk.INVALID_PARAMETER)
	}
	ctx, release, e := db.enter(parent)
	if e != nil {
		return TransactionResult{}, e
	}
	defer release()
	begin := "BEGIN"
	if write {
		begin = "BEGIN IMMEDIATE"
	}
	if _, e = db.exec(ctx, begin, nil); e != nil {
		return TransactionResult{}, e
	}
	tx := &Tx{db: db, ctx: ctx, active: true}
	finalized := false
	defer func() {
		if !finalized {
			tx.mu.Lock()
			defer tx.mu.Unlock()
			tx.active = false
			db.rollback()
		}
	}()
	callbackError := callback(tx)
	tx.mu.Lock()
	defer tx.mu.Unlock()
	tx.active = false
	if callbackError == nil && ctx.Err() == nil {
		_, e = db.exec(ctx, "COMMIT", nil)
		if e == nil {
			finalized = true
			return TransactionResult{Committed: true}, nil
		}
		callbackError = e
	}
	if callbackError == nil {
		callbackError = storage(ctx, m.NotSubmitted)
	}
	// Rollback is attempted independently of an expired caller context. Its success
	// establishes local rollback only, never reversal of any preceding Core request.
	rolledBack := db.rollback()
	finalized = true
	return TransactionResult{RolledBack: rolledBack}, callbackError
}

func (db *DB) rollback() bool {
	if db.state.finish != nil {
		db.state.finish()
	}
	C.sqlite3_busy_timeout(db.state.ptr, 5000)
	text := C.CString("ROLLBACK")
	defer C.free(unsafe.Pointer(text))
	status := C.sqlite3_exec(db.state.ptr, text, nil, nil, nil)
	return status == C.SQLITE_OK && C.sqlite3_get_autocommit(db.state.ptr) != 0
}

// Integrity checks are bounded per explicit invocation and never run on import.
func (db *DB) Integrity(ctx context.Context) error {
	page, e := db.Query(ctx, "PRAGMA quick_check", 100)
	if e != nil || page.More || len(page.Rows) != 1 || page.Rows[0][0] != "ok" {
		return failure.New(sdk.STORAGE_ERROR)
	}
	return nil
}

func (db *DB) DiskUsage() (DiskUsage, error) {
	if db == nil || db.state == nil {
		return DiskUsage{}, failure.New(sdk.STORAGE_ERROR)
	}
	var stat syscall.Statfs_t
	if syscall.Statfs(filepath.Dir(db.state.path), &stat) != nil || stat.Bsize <= 0 {
		return DiskUsage{}, failure.New(sdk.STORAGE_ERROR)
	}
	unit := uint64(stat.Bsize)
	if stat.Blocks > 18446744073709551615/unit || stat.Bavail > 18446744073709551615/unit {
		return DiskUsage{}, failure.New(sdk.RESOURCE_LIMIT_EXCEEDED)
	}
	return DiskUsage{TotalBytes: stat.Blocks * unit, FreeBytes: stat.Bavail * unit}, nil
}
func (db *DB) Path() string {
	if db == nil || db.state == nil {
		return ""
	}
	return db.state.path
}
