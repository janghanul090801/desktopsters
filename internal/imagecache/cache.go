// Package imagecache downloads remote cover/background images and returns
// them as data URLs so the webview can export the chart without CORS or
// canvas tainting issues. Downloaded images are cached on disk by URL hash.
package imagecache

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	maxImageSize = 25 << 20 // 25 MiB
	userAgent    = "TopsterWallpaper/1.0 (+https://topsters.org)"
)

// Cache is a disk-backed image downloader.
type Cache struct {
	dir    string
	client *http.Client
}

// New creates a cache rooted at dir and ensures the directory exists.
func New(dir string) *Cache {
	_ = os.MkdirAll(dir, 0o755)
	return &Cache{
		dir: dir,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// FetchDataURL returns a data URL for the given remote image URL. Data URLs
// are returned unchanged.
func (c *Cache) FetchDataURL(rawURL string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", errors.New("이미지 주소가 비어 있습니다")
	}
	lower := strings.ToLower(rawURL)
	if strings.HasPrefix(lower, "data:") {
		if !strings.HasPrefix(lower, "data:image/") {
			return "", errors.New("이미지 data URL만 사용할 수 있습니다")
		}
		return rawURL, nil
	}

	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("지원하지 않는 이미지 주소입니다: %s", rawURL)
	}

	key := cacheKey(rawURL)
	imgPath := filepath.Join(c.dir, key+".img")
	mimePath := filepath.Join(c.dir, key+".mime")

	if data, err := os.ReadFile(imgPath); err == nil && len(data) > 0 {
		mimeType := "application/octet-stream"
		if meta, err := os.ReadFile(mimePath); err == nil {
			mimeType = strings.TrimSpace(string(meta))
		}
		if mimeType == "" || !strings.HasPrefix(mimeType, "image/") {
			mimeType = http.DetectContentType(data)
		}
		if strings.HasPrefix(mimeType, "image/") {
			return toDataURL(mimeType, data), nil
		}
	}

	data, mimeType, err := c.download(rawURL)
	if err != nil {
		return "", err
	}

	// Cache writes are best-effort; a read-only cache dir should not break
	// preview generation.
	_ = writeAtomic(imgPath, data)
	_ = writeAtomic(mimePath, []byte(mimeType))

	return toDataURL(mimeType, data), nil
}

func (c *Cache) download(rawURL string) ([]byte, string, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/*,*/*;q=0.8")

	res, err := c.client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("이미지를 내려받지 못했습니다: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, "", fmt.Errorf("이미지 서버가 %s 오류를 반환했습니다", res.Status)
	}

	limited := io.LimitReader(res.Body, maxImageSize+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, "", fmt.Errorf("이미지 데이터를 읽지 못했습니다: %w", err)
	}
	if len(data) == 0 {
		return nil, "", errors.New("이미지 데이터가 비어 있습니다")
	}
	if len(data) > maxImageSize {
		return nil, "", errors.New("이미지 파일이 너무 큽니다")
	}

	mimeType := strings.TrimSpace(strings.Split(res.Header.Get("Content-Type"), ";")[0])
	sniffed := http.DetectContentType(data)
	if !strings.HasPrefix(sniffed, "image/") && !strings.HasPrefix(mimeType, "image/") {
		return nil, "", errors.New("내려받은 파일이 이미지가 아닙니다")
	}
	if !strings.HasPrefix(mimeType, "image/") {
		mimeType = sniffed
	}
	// Some CDNs serve SVG as text/xml or octet-stream; trust the sniff result
	// only when the server did not provide an image MIME type.
	if mimeType == "image/svg+xml" && !strings.Contains(strings.ToLower(string(data[:min(len(data), 512)])), "<svg") {
		mimeType = sniffed
	}
	return data, mimeType, nil
}

func toDataURL(mimeType string, data []byte) string {
	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)
}

func cacheKey(rawURL string) string {
	sum := sha256.Sum256([]byte(rawURL))
	return hex.EncodeToString(sum[:])
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}
