package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScreeningPack(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	read := func(path string) []byte {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	run := func(args ...string) []byte {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if code := Execute(args, &stdout, &stderr); code != 0 {
			t.Fatalf("%v: %s", args, stderr.String())
		}
		return stdout.Bytes()
	}
	spec := read(filepath.Join(root, "configs", "packs", "screening-3u-6u.json"))
	dir := t.TempDir()
	path := filepath.Join(dir, "spec.json")
	if err := os.WriteFile(path, spec, 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	run("trade-pack", "--spec", path, "--out-dir", "reports")
	run("verify-pack", "--dir", "reports")
	for _, size := range []string{"3u", "6u"} {
		for _, grid := range []bool{false, true} {
			prefix := "sweep-" + size + "-ltan"
			args := []string{"sweep", "--param", "ltan_hours", "--from", "6", "--to", "12", "--step", "1"}
			if grid {
				prefix = "sweep-grid-" + size
				args = []string{"sweep-grid", "--x-param", "altitude_m", "--x-min", "500000", "--x-max", "540000", "--x-steps", "3", "--y-param", "ltan_hours", "--y-min", "6", "--y-max", "12", "--y-steps", "4"}
			}
			args = append(args, "--preset", "scheme-"+size+"-dd", "--min-power-margin-w", "3", "--min-temp-c", "-60", "--max-temp-c", "70", "--format")
			for ext, format := range map[string]string{"csv": "csv", "md": "markdown", "json": "json"} {
				name := prefix + "." + ext
				got := read(filepath.Join("reports", name))
				if !bytes.Equal(got, run(append(args, format)...)) {
					t.Fatalf("%s 与直接命令输出不一致", name)
				}
				if ext == "json" && !bytes.Equal(got, read(filepath.Join(root, "workbench", "public", "fixtures", "screening", "pair", name))) {
					t.Fatalf("%s 与工作台示例不一致", name)
				}
			}
		}
	}

	// 末项网格有误时，之前的扫频也不落盘。
	at := bytes.LastIndex(spec, []byte(`"max_temp_c": 70`))
	if at < 0 {
		t.Fatal("未找到网格上限")
	}
	bad := string(spec[:at]) + strings.Replace(string(spec[at:]), `"max_temp_c": 70`, `"max_temp_c": null`, 1)
	if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if Execute([]string{"trade-pack", "--spec", path, "--out-dir", "bad"}, &stdout, &stderr) == 0 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "limits") {
		t.Fatal("应拒绝缺失值", stderr.String())
	}
	if _, err := os.Stat("bad"); !os.IsNotExist(err) {
		t.Fatal("不应留下输出目录", err)
	}
}
