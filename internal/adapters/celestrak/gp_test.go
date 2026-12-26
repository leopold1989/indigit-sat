package celestrak

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func sample(t *testing.T, id string) []byte {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/references/orbit/gp-catnr-" + id + ".csv")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestRead(t *testing.T) {
	for id, hash := range map[string]string{
		"39084": "a4b6ebdb13027121311b2bdf67b8bcbc18ff3187b1fbb7ea5c56af429b98fc8f",
		"25544": "9d7ff8d22563b61423afc52939e71d480b4af3e50a998620a1b0dc3cea6e13d5",
	} {
		raw := sample(t, id)
		got, err := Read(bytes.NewReader(raw))
		if err != nil || got.NORAD != id || got.Hash != "sha256:"+hash || !bytes.Equal(got.Raw, raw) || got.Status != "unverified" || got.Requirement != "not_satisfied" || got.StageF != "not_met" || got.ParameterSource != "estimated" || got.URL != "" {
			t.Fatalf("快照与登记不一致: %+v %v", got, err)
		}
		web, err := os.ReadFile("../../../workbench/public/fixtures/catalog/gp-catnr-" + id + ".csv")
		if err != nil || !bytes.Equal(web, raw) {
			t.Fatalf("工作台样本 %s 与来源不一致: %v", id, err)
		}
	}
}

func TestBadRecord(t *testing.T) {
	raw := string(sample(t, "39084"))
	for _, v := range []string{"", "No GP data found", header, raw + raw, strings.Repeat("x", maxBytes+1), string([]byte{0xff})} {
		if _, err := Read(strings.NewReader(v)); err == nil {
			t.Fatal("应拒绝异常响应")
		}
	}
	for old, bad := range map[string]string{
		"EPOCH": "epoch", "2026-12-26": "2026-02-29", "39084": "../tool", ",U,": ",S,", "LANDSAT 8": "=cmd", "2013-008A": "+1", "14.57113867": "NaN", ".0001185": "1", "98.2098": "181", "67.7900": "360", "95.7805": "-1", "264.3528": "1e9999", "72585": "-1", ".3885E-4": "Inf", ".13E-5": "0x1p0",
	} {
		if _, err := Read(strings.NewReader(strings.Replace(raw, old, bad, 1))); err == nil {
			t.Errorf("没有拒绝 %q", bad)
		}
	}
	if _, err := Read(io.MultiReader(strings.NewReader(raw), errReader{})); err == nil {
		t.Fatal("读取中断不应成功")
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestLookup(t *testing.T) {
	raw := sample(t, "39084")
	dir := t.TempDir()
	n := 0
	client := Client{CacheDir: dir, Transport: transport(func(req *http.Request) (*http.Response, error) {
		n++
		if req.URL.String() != "https://celestrak.org/NORAD/elements/gp.php?CATNR=39084&FORMAT=CSV" || req.Method != "GET" {
			t.Fatal(req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(raw))}, nil
	})}
	for _, id := range []string{"", "0", "00", "1&GROUP=active", "1234567890", "-1", "../39084"} {
		if _, err := client.Lookup(t.Context(), id); err == nil {
			t.Fatal(id)
		}
	}
	if n != 0 || !ValidID("1") || !ValidID("123456789") {
		t.Fatal("编号检查")
	}
	a, err := client.Lookup(t.Context(), "39084")
	if err != nil || a.Source != "celestrak" || a.Retrieved == "" || a.URL == "" {
		t.Fatal(a, err)
	}
	b, err := client.Lookup(t.Context(), "39084")
	if err != nil || n != 1 || b.Source != "cache" || b.Hash != a.Hash || b.Name != "LANDSAT 8" || b.Epoch != "2026-12-26T03:54:20.443104Z" {
		t.Fatal(b, err)
	}
	path := filepath.Join(dir, "39084.csv")
	if err := os.WriteFile(path, sample(t, "25544"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Lookup(t.Context(), "39084"); err == nil || n != 1 {
		t.Fatal("错号缓存不能展示或触发重试")
	}
	past := time.Now().Add(-cacheTTL)
	if err := os.Chtimes(path, past, past); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Lookup(t.Context(), "39084"); err != nil || n != 2 {
		t.Fatal("应刷新过期缓存", err)
	}
	if err := os.Mkdir(path+".lock", 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Lookup(t.Context(), "39084"); err == nil {
		t.Fatal("未阻止并发")
	}
	if _, err := (Client{CacheDir: path}).Lookup(t.Context(), "39084"); err == nil {
		t.Fatal("缓存路径应为目录")
	}
}

func TestFailedRequest(t *testing.T) {
	for _, code := range []int{0, 301, 403, 503, 200, 204} {
		n := 0
		raw := sample(t, "25544")
		client := Client{CacheDir: t.TempDir(), Transport: transport(func(req *http.Request) (*http.Response, error) {
			n++
			if code == 0 {
				return nil, errors.New("offline")
			}
			return &http.Response{StatusCode: code, Header: http.Header{"Location": {"https://example.invalid/"}}, Body: io.NopCloser(bytes.NewReader(raw))}, nil
		})}
		if _, err := client.Lookup(t.Context(), "39084"); err == nil || n != 1 {
			t.Fatal(code, n, err)
		}
		if entries, err := os.ReadDir(client.CacheDir); err != nil || len(entries) != 0 {
			t.Fatal(entries, err)
		}
	}
}

func TestBadContentAndCacheErrors(t *testing.T) {
	dir := t.TempDir()
	body := []byte("No GP data found")
	client := Client{CacheDir: dir, Transport: transport(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})}
	if _, err := client.Lookup(t.Context(), "39084"); err == nil || !strings.Contains(err.Error(), "GP 表头") {
		t.Fatal(err)
	}
	// 路径被目录占用，不能把未保存的数据当成成功缓存。
	path := filepath.Join(dir, "39084.csv")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-cacheTTL)
	if err := os.Chtimes(path, past, past); err != nil {
		t.Fatal(err)
	}
	body = sample(t, "39084")
	if _, err := client.Lookup(t.Context(), "39084"); err == nil {
		t.Fatal("缓存写入失败时应返回错误")
	}
}
