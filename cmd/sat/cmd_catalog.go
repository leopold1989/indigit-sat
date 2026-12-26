package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/adapters/celestrak"
)

func cmdCatalog(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("catalog", stderr)
	norad := fs.String("norad", "", "在线查询的 NORAD 编号")
	csv := fs.String("csv", "", "单星 GP CSV")
	format, out := formatOutFlags(fs, "json", "json 或 csv", "可选的输出文件")
	if code, stop := prepareCommand(fs, args, "catalog", stdout, stderr); stop {
		return code
	}
	online := flagPassed(fs, "norad")
	if online == flagPassed(fs, "csv") || online && !celestrak.ValidID(*norad) || !online && strings.TrimSpace(*csv) == "" {
		fmt.Fprintln(stderr, "请指定 --norad 编号（1 至 9 位正整数，无前导零）或 --csv 单星文件，二选一")
		return 2
	}
	if *format != "json" && *format != "csv" {
		return rejectFormat(stderr, "json 或 csv")
	}
	if !online && *out != "" {
		src, _ := os.Stat(*csv)
		dst, _ := os.Stat(*out)
		if src != nil && dst != nil && os.SameFile(src, dst) {
			fmt.Fprintln(stderr, "输出不能覆盖输入 CSV")
			return 2
		}
	}
	snapshot, err := catalogSource(*norad, *csv)
	if err != nil {
		fmt.Fprintf(stderr, "读取公开卫星失败: %s\n", err)
		return 1
	}
	if *format == "csv" {
		return publish(string(snapshot.Raw), *out, stdout, stderr)
	}
	body, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(string(body)+"\n", *out, stdout, stderr)
}

func catalogSource(id, path string) (celestrak.Snapshot, error) {
	if id != "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			return celestrak.Snapshot{}, err
		}
		client := celestrak.Client{CacheDir: filepath.Join(cache, "indigit-sat", "gp")}
		return client.Lookup(context.Background(), id)
	}
	file, err := os.Open(path)
	if err != nil {
		return celestrak.Snapshot{}, err
	}
	defer file.Close()
	return celestrak.Read(file)
}
