package application

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func listDoctorDistMaps(assetsDir string) ([]string, error) {
	var maps []string
	err := filepath.Walk(assetsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if strings.HasSuffix(info.Name(), ".map") {
			rel, relErr := filepath.Rel(assetsDir, path)
			if relErr != nil {
				rel = info.Name()
			}
			maps = append(maps, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(maps)
	return maps, nil
}

func firstDoctorDistName(names []string, prefix, suffix, excludePrefix string) string {
	for _, name := range names {
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
			continue
		}
		if excludePrefix != "" && strings.HasPrefix(name, excludePrefix) {
			continue
		}
		return name
	}
	return ""
}

func doctorDistAssetSize(assetsDir, name string) (int64, error) {
	if name == "" {
		return 0, nil
	}
	info, err := os.Stat(filepath.Join(assetsDir, name))
	if err != nil {
		return 0, err
	}
	if !info.Mode().IsRegular() {
		return 0, os.ErrInvalid
	}
	return info.Size(), nil
}

func doctorDistBudgetFile(name string) string {
	if name == "" {
		return "missing"
	}
	return name
}

func doctorDistLeadingSlashAsset(html string) string {
	for _, attr := range []string{"src", "href"} {
		for _, quote := range []byte{'"', '\''} {
			needle := attr + "=" + string(quote) + "/"
			idx := strings.Index(html, needle)
			if idx < 0 {
				continue
			}
			rest := html[idx+len(attr)+2:]
			end := strings.IndexByte(rest, quote)
			if end < 0 {
				return rest
			}
			value := rest[:end]
			if strings.HasPrefix(value, "//") {
				continue
			}
			return value
		}
	}
	return ""
}
