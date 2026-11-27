package model

type TaskStatus string

const (
	StatusDownloading TaskStatus = "downloading"
	StatusPaused      TaskStatus = "paused"
	StatusError       TaskStatus = "error"
	StatusCompleted   TaskStatus = "completed"
)

type Chunk struct {
	Index      int   `json:"index"`
	StartByte  int64 `json:"start_byte"`
	EndByte    int64 `json:"end_byte"`
	CurrentPos int64 `json:"current_pos"`
	Completed  bool  `json:"completed"`
}

type DownloadTask struct {
	ID             string     `json:"id"`
	FileName       string     `json:"file_name"`
	SavePath       string     `json:"save_path"`
	TotalSize      int64      `json:"total_size"`
	DownloadedSize int64      `json:"downloaded_size"`
	CurrentURL     string     `json:"current_url"`
	URLHistory     []string   `json:"url_history"`
	ETag           string     `json:"etag"`
	AcceptRanges   bool       `json:"accept_ranges"`
	Status         TaskStatus `json:"status"`
	ErrorMessage   string     `json:"error_message"`
	ThreadCount    int        `json:"thread_count"`
	Chunks         []Chunk    `json:"chunks"`
	CreatedAt      int64      `json:"created_at"`
	CompletedAt    int64      `json:"completed_at"`

	// 运行时动态字段（不存入数据库）
	SpeedBytesPerSec int64 `json:"speed_bytes_per_sec"`
	ActiveThreads    int   `json:"active_threads"`
	EtaSeconds       int64 `json:"eta_seconds"`
}

type ProbeResult struct {
	URL          string `json:"url"`
	FileName     string `json:"file_name"`
	TotalSize    int64  `json:"total_size"`
	AcceptRanges bool   `json:"accept_ranges"`
	ETag         string `json:"etag"`
	ContentType  string `json:"content_type"`
}

// InitChunks 根据文件大小和线程数均匀切分下载区间
func (t *DownloadTask) InitChunks() {
	if t.TotalSize <= 0 || !t.AcceptRanges {
		t.ThreadCount = 1
		t.Chunks = []Chunk{
			{Index: 0, StartByte: 0, EndByte: t.TotalSize - 1, CurrentPos: 0, Completed: false},
		}
		return
	}

	chunkSize := t.TotalSize / int64(t.ThreadCount)
	t.Chunks = make([]Chunk, 0, t.ThreadCount)
	for i := 0; i < t.ThreadCount; i++ {
		start := int64(i) * chunkSize
		end := start + chunkSize - 1
		if i == t.ThreadCount-1 {
			end = t.TotalSize - 1
		}
		t.Chunks = append(t.Chunks, Chunk{
			Index:      i,
			StartByte:  start,
			EndByte:    end,
			CurrentPos: start,
			Completed:  false,
		})
	}
}

// RecalculateDownloaded 重新统计所有分块已下载字节总数
func (t *DownloadTask) RecalculateDownloaded() {
	var sum int64
	for _, c := range t.Chunks {
		if c.Completed {
			sum += (c.EndByte - c.StartByte + 1)
		} else if c.CurrentPos > c.StartByte {
			sum += (c.CurrentPos - c.StartByte)
		}
	}
	t.DownloadedSize = sum
}
