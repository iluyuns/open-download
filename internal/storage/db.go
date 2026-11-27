package storage

import (
	"database/sql"
	"encoding/json"
	"od/internal/model"
	"sync"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
	mu   sync.Mutex
}

func NewDB(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS tasks (
		id TEXT PRIMARY KEY,
		file_name TEXT,
		save_path TEXT,
		total_size INTEGER,
		downloaded_size INTEGER,
		current_url TEXT,
		url_history TEXT,
		etag TEXT,
		accept_ranges INTEGER,
		status TEXT,
		error_message TEXT,
		thread_count INTEGER,
		chunks TEXT,
		created_at INTEGER,
		completed_at INTEGER
	);`
	if _, err := conn.Exec(schema); err != nil {
		return nil, err
	}

	return &DB{conn: conn}, nil
}

func (d *DB) Close() error {
	return d.conn.Close()
}

func (d *DB) SaveTask(t *model.DownloadTask) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	t.RecalculateDownloaded()
	historyJSON, _ := json.Marshal(t.URLHistory)
	chunksJSON, _ := json.Marshal(t.Chunks)
	acceptRanges := 0
	if t.AcceptRanges {
		acceptRanges = 1
	}

	query := `
	INSERT INTO tasks (
		id, file_name, save_path, total_size, downloaded_size,
		current_url, url_history, etag, accept_ranges, status,
		error_message, thread_count, chunks, created_at, completed_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		file_name=excluded.file_name,
		save_path=excluded.save_path,
		total_size=excluded.total_size,
		downloaded_size=excluded.downloaded_size,
		current_url=excluded.current_url,
		url_history=excluded.url_history,
		etag=excluded.etag,
		accept_ranges=excluded.accept_ranges,
		status=excluded.status,
		error_message=excluded.error_message,
		thread_count=excluded.thread_count,
		chunks=excluded.chunks,
		completed_at=excluded.completed_at;
	`
	_, err := d.conn.Exec(query,
		t.ID, t.FileName, t.SavePath, t.TotalSize, t.DownloadedSize,
		t.CurrentURL, string(historyJSON), t.ETag, acceptRanges, string(t.Status),
		t.ErrorMessage, t.ThreadCount, string(chunksJSON), t.CreatedAt, t.CompletedAt,
	)
	return err
}

func (d *DB) GetTask(id string) (*model.DownloadTask, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	row := d.conn.QueryRow(`SELECT id, file_name, save_path, total_size, downloaded_size, current_url, url_history, etag, accept_ranges, status, error_message, thread_count, chunks, created_at, completed_at FROM tasks WHERE id = ?`, id)
	return scanTask(row)
}

func (d *DB) GetAllTasks() ([]*model.DownloadTask, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	rows, err := d.conn.Query(`SELECT id, file_name, save_path, total_size, downloaded_size, current_url, url_history, etag, accept_ranges, status, error_message, thread_count, chunks, created_at, completed_at FROM tasks ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.DownloadTask
	for rows.Next() {
		t, err := scanTask(rows)
		if err == nil {
			list = append(list, t)
		}
	}
	return list, nil
}

func (d *DB) DeleteTask(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, err := d.conn.Exec(`DELETE FROM tasks WHERE id = ?`, id)
	return err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanTask(s scanner) (*model.DownloadTask, error) {
	var t model.DownloadTask
	var historyJSON, chunksJSON, status string
	var acceptRanges int

	err := s.Scan(
		&t.ID, &t.FileName, &t.SavePath, &t.TotalSize, &t.DownloadedSize,
		&t.CurrentURL, &historyJSON, &t.ETag, &acceptRanges, &status,
		&t.ErrorMessage, &t.ThreadCount, &chunksJSON, &t.CreatedAt, &t.CompletedAt,
	)
	if err != nil {
		return nil, err
	}

	t.AcceptRanges = acceptRanges == 1
	t.Status = model.TaskStatus(status)
	_ = json.Unmarshal([]byte(historyJSON), &t.URLHistory)
	_ = json.Unmarshal([]byte(chunksJSON), &t.Chunks)
	return &t, nil
}
