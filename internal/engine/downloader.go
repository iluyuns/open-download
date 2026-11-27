package engine

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"od/internal/model"
	"od/internal/storage"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type activeTaskContext struct {
	cancel        context.CancelFunc
	bytesThisSec  atomic.Int64
	lastSpeed     int64
	activeThreads atomic.Int32
	task          *model.DownloadTask
	fileMu        *sync.Mutex
}

type Manager struct {
	db         *storage.DB
	mu         sync.Mutex
	active     map[string]*activeTaskContext
	onComplete func(*model.DownloadTask)
}

func NewManager(db *storage.DB, onComplete func(*model.DownloadTask)) *Manager {
	return &Manager{
		db:         db,
		active:     make(map[string]*activeTaskContext),
		onComplete: onComplete,
	}
}

func (m *Manager) AttachRuntimeStats(tasks []*model.DownloadTask) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range tasks {
		act, ok := m.active[t.ID]
		if !ok {
			continue
		}
		t.SpeedBytesPerSec = act.bytesThisSec.Swap(0) * 3 // 配合 300ms 采样折算每秒速度
		act.lastSpeed = t.SpeedBytesPerSec
		t.ActiveThreads = int(act.activeThreads.Load())

		// 用内存中的实时进度，避免等落库
		if act.task != nil && act.fileMu != nil {
			act.fileMu.Lock()
			act.task.RecalculateDownloaded()
			t.DownloadedSize = act.task.DownloadedSize
			act.fileMu.Unlock()
		}

		t.EtaSeconds = 0
		if t.SpeedBytesPerSec > 0 && t.TotalSize > t.DownloadedSize {
			t.EtaSeconds = (t.TotalSize - t.DownloadedSize) / t.SpeedBytesPerSec
		}
	}
}

func (m *Manager) PauseTask(id string) error {
	m.mu.Lock()
	if act, ok := m.active[id]; ok {
		act.cancel()
		delete(m.active, id)
	}
	m.mu.Unlock()

	task, err := m.db.GetTask(id)
	if err != nil {
		return err
	}
	if task.Status == model.StatusDownloading {
		task.Status = model.StatusPaused
		return m.db.SaveTask(task)
	}
	return nil
}

func (m *Manager) PauseAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.active))
	for id := range m.active {
		ids = append(ids, id)
	}
	m.mu.Unlock()

	for _, id := range ids {
		_ = m.PauseTask(id)
	}
}

func (m *Manager) StartTask(id string) {
	m.mu.Lock()
	if _, exists := m.active[id]; exists {
		m.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	act := &activeTaskContext{cancel: cancel}
	m.active[id] = act
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		delete(m.active, id)
		m.mu.Unlock()
	}()

	task, err := m.db.GetTask(id)
	if err != nil {
		return
	}

	task.Status = model.StatusDownloading
	task.ErrorMessage = ""
	if err := m.db.SaveTask(task); err != nil {
		m.failTask(task, fmt.Sprintf("保存任务失败: %v", err))
		return
	}

	partPath := task.SavePath + ".odpart"
	file, err := os.OpenFile(partPath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		m.failTask(task, fmt.Sprintf("创建本地文件失败: %v", err))
		return
	}

	var wg sync.WaitGroup
	var fileMu sync.Mutex
	var firstErr error
	var errMu sync.Mutex

	act.task = task
	act.fileMu = &fileMu

	// 定时持久化分块进度到 SQLite，防止意外崩溃丢失进度
	saveTicker := time.NewTicker(1 * time.Second)
	doneSave := make(chan struct{})
	go func() {
		for {
			select {
			case <-doneSave:
				return
			case <-saveTicker.C:
				fileMu.Lock()
				_ = m.db.SaveTask(task) // 进度落库失败下秒重试
				fileMu.Unlock()
			}
		}
	}()

	for i := range task.Chunks {
		if task.Chunks[i].Completed {
			continue
		}
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			act.activeThreads.Add(1)
			defer act.activeThreads.Add(-1)

			if err := m.downloadChunk(ctx, task, idx, file, &fileMu, act); err != nil {
				if ctx.Err() == nil {
					errMu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					errMu.Unlock()
					cancel() // 任一线程遇到链接过期 (如 403) 立即暂停全部线程
				}
			}
		}(i)
	}

	wg.Wait()
	saveTicker.Stop()
	close(doneSave)
	_ = file.Close()

	// 检查最终状态
	if firstErr != nil {
		m.failTask(task, firstErr.Error())
		return
	}

	if ctx.Err() != nil {
		// 用户主动暂停
		task.Status = model.StatusPaused
		_ = m.db.SaveTask(task)
		return
	}

	// 全部完成，将 .odpart 重命名为正式文件名
	_ = os.Remove(task.SavePath) // 目标不存在时忽略
	if err := os.Rename(partPath, task.SavePath); err != nil {
		m.failTask(task, fmt.Sprintf("重命名文件失败: %v", err))
		return
	}

	task.Status = model.StatusCompleted
	task.CompletedAt = time.Now().Unix()
	if err := m.db.SaveTask(task); err != nil {
		m.failTask(task, fmt.Sprintf("保存完成状态失败: %v", err))
		return
	}
	if m.onComplete != nil {
		m.onComplete(task)
	}
}

func (m *Manager) failTask(task *model.DownloadTask, msg string) {
	task.Status = model.StatusError
	task.ErrorMessage = msg
	_ = m.db.SaveTask(task)
}

func (m *Manager) downloadChunk(
	ctx context.Context,
	task *model.DownloadTask,
	chunkIdx int,
	file *os.File,
	fileMu *sync.Mutex,
	act *activeTaskContext,
) error {
	fileMu.Lock()
	start := task.Chunks[chunkIdx].CurrentPos
	end := task.Chunks[chunkIdx].EndByte
	fileMu.Unlock()

	if end >= 0 && start > end {
		fileMu.Lock()
		task.Chunks[chunkIdx].Completed = true
		fileMu.Unlock()
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, "GET", task.CurrentURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (OD.app Multi-Thread Downloader)")
	if task.AcceptRanges && end >= 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("连接中断: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusGone {
		return fmt.Errorf("HTTP %d: 下载链接已失效，请点击“更新链接”换源续传", resp.StatusCode)
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("服务器错误: HTTP %d", resp.StatusCode)
	}

	buf := make([]byte, 64*1024)
	pos := start

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := file.WriteAt(buf[:n], pos); writeErr != nil {
				return fmt.Errorf("写入磁盘失败: %v", writeErr)
			}
			pos += int64(n)
			act.bytesThisSec.Add(int64(n))

			fileMu.Lock()
			task.Chunks[chunkIdx].CurrentPos = pos
			fileMu.Unlock()
		}
		if readErr != nil {
			if readErr == io.EOF {
				fileMu.Lock()
				task.Chunks[chunkIdx].Completed = true
				fileMu.Unlock()
				return nil
			}
			return readErr
		}
	}
}
