// Package atomicfile 把已经完成的字节一次性替换成目标文件。
//
// 失败时删除临时文件。已有目标文件保持原样，不写成半成品。
package atomicfile

import (
	"fmt"
	"os"
	"path/filepath"
)

// Write 先写同目录临时文件，关闭成功后再改名。
// 目录不存在、写入失败或改名失败时，不留下 .indigit-sat-*.tmp。
func Write(path string, data []byte) error {
	if path == "" {
		return fmt.Errorf("输出路径为空")
	}
	dir := filepath.Dir(path)
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("目录不存在: %s", dir)
	}
	f, err := os.CreateTemp(dir, ".indigit-sat-*.tmp")
	if err != nil {
		return err
	}
	name := f.Name()
	done := false
	defer func() {
		if !done {
			_ = os.Remove(name)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	done = true
	return nil
}
