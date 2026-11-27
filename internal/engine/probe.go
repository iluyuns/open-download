package engine

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"od/internal/model"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

var httpClient = &http.Client{
	Timeout: 20 * time.Second,
}

// ProbeURL 探测目标 URL 的大小、文件名及是否支持 Range 断点续传
func ProbeURL(rawURL string) (*model.ProbeResult, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("无效的 URL: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (OD.app Multi-Thread Downloader)")
	// 请求 0-0 字节探测服务器是否支持 206 Partial Content
	req.Header.Set("Range", "bytes=0-0")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("网络请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("服务器返回错误状态码: HTTP %d", resp.StatusCode)
	}

	res := &model.ProbeResult{
		URL:         rawURL,
		ETag:        resp.Header.Get("ETag"),
		ContentType: resp.Header.Get("Content-Type"),
	}

	// 判断是否支持断点续传及提取总大小
	if resp.StatusCode == http.StatusPartialContent {
		res.AcceptRanges = true
		contentRange := resp.Header.Get("Content-Range") // 格式如: bytes 0-0/12345678
		if idx := strings.LastIndex(contentRange, "/"); idx != -1 {
			totalStr := contentRange[idx+1:]
			if total, err := strconv.ParseInt(totalStr, 10, 64); err == nil {
				res.TotalSize = total
			}
		}
	} else {
		res.AcceptRanges = strings.EqualFold(resp.Header.Get("Accept-Ranges"), "bytes")
		if cl := resp.Header.Get("Content-Length"); cl != "" {
			res.TotalSize, _ = strconv.ParseInt(cl, 10, 64)
		}
	}

	// 智能解析文件名
	res.FileName = parseFileName(resp, rawURL)
	return res, nil
}

func parseFileName(resp *http.Response, rawURL string) string {
	if cd := resp.Header.Get("Content-Disposition"); cd != "" {
		if _, params, err := mime.ParseMediaType(cd); err == nil {
			if fn, ok := params["filename"]; ok && fn != "" {
				return fn
			}
		}
	}
	if u, err := url.Parse(rawURL); err == nil {
		base := path.Base(u.Path)
		if base != "" && base != "/" && base != "." {
			if decoded, err := url.QueryUnescape(base); err == nil {
				return decoded
			}
			return base
		}
	}
	return fmt.Sprintf("download_%d.bin", time.Now().Unix())
}

// VerifyOverlapBytes 换源防串文件核心校验：比对本地已下载分块尾部 64KB 与新链接对应字节是否一致
func VerifyOverlapBytes(task *model.DownloadTask, newURL string) error {
	partPath := task.SavePath + ".odpart"
	f, err := os.Open(partPath)
	if err != nil {
		return fmt.Errorf("无法打开本地临时文件进行校验: %w", err)
	}
	defer f.Close()

	// 找到第一个已有下载进度的分块
	var targetChunk *model.Chunk
	for i := range task.Chunks {
		if task.Chunks[i].CurrentPos > task.Chunks[i].StartByte {
			targetChunk = &task.Chunks[i]
			break
		}
	}
	if targetChunk == nil {
		return nil
	}

	const checkWindow int64 = 64 * 1024 // 64KB
	endOffset := targetChunk.CurrentPos - 1
	startOffset := endOffset - checkWindow + 1
	if startOffset < targetChunk.StartByte {
		startOffset = targetChunk.StartByte
	}
	length := endOffset - startOffset + 1
	if length <= 0 {
		return nil
	}

	// 1. 读取本地已写入的尾部字节
	localBuf := make([]byte, length)
	if _, err := f.ReadAt(localBuf, startOffset); err != nil {
		return fmt.Errorf("读取本地校验数据失败: %w", err)
	}

	// 2. 向新 URL 请求相同字节区间
	req, err := http.NewRequest("GET", newURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (OD.app Multi-Thread Downloader)")
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", startOffset, endOffset))

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("请求新链接校验数据失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("新链接不支持分块校验 (HTTP %d)", resp.StatusCode)
	}

	remoteBuf, err := io.ReadAll(io.LimitReader(resp.Body, length))
	if err != nil {
		return fmt.Errorf("读取新链接响应失败: %w", err)
	}

	// 3. 字节级精准比对
	if !bytes.Equal(localBuf, remoteBuf) {
		return fmt.Errorf("⚠️ 安全拦截：新链接文件内容与本地已下载部分不匹配！强行续传将导致文件损坏，请检查是否贴错了链接。")
	}

	return nil
}
