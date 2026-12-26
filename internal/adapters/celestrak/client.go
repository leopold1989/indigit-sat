package celestrak

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/leopold1989/indigit-sat/internal/adapters/atomicfile"
)

const cacheTTL = 2 * time.Hour

// Client 只访问固定的 GP 单星接口。缓存按目录号隔离，网络失败不冒充本次成功。
type Client struct {
	CacheDir  string
	Transport http.RoundTripper
}

func (c Client) Lookup(ctx context.Context, id string) (Snapshot, error) {
	if !ValidID(id) {
		return Snapshot{}, fmt.Errorf("NORAD 编号必须为 1 至 9 位正整数，首位不能为零")
	}
	if err := os.MkdirAll(c.CacheDir, 0700); err != nil {
		return Snapshot{}, err
	}
	path := filepath.Join(c.CacheDir, id+".csv")
	url := "https://celestrak.org/NORAD/elements/gp.php?CATNR=" + id + "&FORMAT=CSV"
	// 同一目录下的并发命令不能重复向上游发起请求。
	lock := path + ".lock"
	if err := os.Mkdir(lock, 0700); err != nil {
		return Snapshot{}, fmt.Errorf("查询锁不可用，请检查是否有相同查询正在进行: %w", err)
	}
	defer os.Remove(lock)
	if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) < cacheTTL {
		f, err := os.Open(path)
		if err != nil {
			return Snapshot{}, err
		}
		defer f.Close()
		snapshot, err := Read(f)
		if err != nil || snapshot.NORAD != id {
			return Snapshot{}, fmt.Errorf("本地 GP 缓存损坏或编号不符，请检查 %s", path)
		}
		snapshot.Source = "cache"
		snapshot.URL = url
		snapshot.Retrieved = info.ModTime().UTC().Format(time.RFC3339)
		return snapshot, nil
	} else if err != nil && !os.IsNotExist(err) {
		return Snapshot{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Snapshot{}, err
	}
	req.Header.Set("User-Agent", "indigit-sat/1.0 (+https://github.com/leopold1989/indigit-sat)")
	client := &http.Client{Timeout: 15 * time.Second, Transport: c.Transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return Snapshot{}, fmt.Errorf("CelesTrak 查询失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Snapshot{}, fmt.Errorf("CelesTrak HTTP %d，已停止查询，请检查上游状态与使用政策", resp.StatusCode)
	}
	snapshot, err := Read(resp.Body)
	if err != nil {
		return Snapshot{}, err
	}
	if snapshot.NORAD != id {
		return Snapshot{}, fmt.Errorf("返回的 NORAD 编号与请求不符")
	}
	if err := atomicfile.Write(path, snapshot.Raw); err != nil {
		return Snapshot{}, err
	}
	snapshot.Source = "celestrak"
	snapshot.URL = url
	snapshot.Retrieved = time.Now().UTC().Format(time.RFC3339)
	return snapshot, nil
}
