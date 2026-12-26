package application

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func verifyTradePackManifestHonesty(manifest TradePackManifest) []TradePackVerifyCheck {
	return verifyHonestyFields(tradePackManifestName, "honesty", manifest.Honesty, true)
}

func verifyTradePackArtifact(dir, rel string, artifact TradePackArtifact) []TradePackVerifyCheck {
	body, err := readTradePackVerifyFile(dir, rel)
	if err != nil {
		kind := TradePackVerifyKindMissing
		detail := err.Error()
		if strings.Contains(detail, "路径") || strings.Contains(detail, "逃逸") || strings.Contains(detail, "符号链接") {
			kind = TradePackVerifyKindPath
		}
		return []TradePackVerifyCheck{tradePackVerifyCheck("file."+rel, kind, rel, "", false, detail)}
	}

	gotBytes, gotSHA := tradePackContentDigest(body)
	bytesOK := artifact.Bytes >= 0 && gotBytes == artifact.Bytes
	hashOK := strings.TrimSpace(artifact.SHA256) != "" && gotSHA == artifact.SHA256
	bytesDetail := fmt.Sprintf("字节数一致: %d", gotBytes)
	if !bytesOK {
		bytesDetail = fmt.Sprintf("文件 %s 字节数与清单不符: 磁盘 %d，清单 %d", rel, gotBytes, artifact.Bytes)
	}
	hashDetail := "SHA-256 与清单一致"
	if !hashOK {
		hashDetail = fmt.Sprintf("文件 %s SHA-256 与清单不符: 磁盘 %s，清单 %s", rel, gotSHA, emptyAsMissing(artifact.SHA256))
	}
	checks := []TradePackVerifyCheck{
		tradePackVerifyCheck("bytes."+rel, TradePackVerifyKindBytes, rel, "bytes", bytesOK, bytesDetail),
		tradePackVerifyCheck("hash."+rel, TradePackVerifyKindHash, rel, "sha256", hashOK, hashDetail),
	}
	if strings.HasSuffix(strings.ToLower(rel), ".json") {
		checks = append(checks, verifyTradePackJSONHonesty(rel, body)...)
	}
	return checks
}

func verifyTradePackJSONHonesty(rel string, body []byte) []TradePackVerifyCheck {
	var payload tradePackJSONHonesty
	parseErr, extra := decodeTradePackJSON(body, &payload, false)
	if parseErr != nil {
		return []TradePackVerifyCheck{tradePackVerifyCheck("json."+rel, TradePackVerifyKindJSON, rel, "", false, "JSON 无法解析: "+parseErr.Error())}
	}
	if extra {
		return []TradePackVerifyCheck{tradePackVerifyCheck("json."+rel, TradePackVerifyKindJSON, rel, "", false, "JSON 含有多余内容")}
	}

	checks := make([]TradePackVerifyCheck, 0, 8)
	outputMarking := tradePackJSONHonestyField(payload.OutputMarking, payload.Honesty, func(h ReportHonesty) string { return h.OutputMarking })
	scientificStatus := tradePackJSONHonestyField(payload.ScientificStatus, payload.Honesty, func(h ReportHonesty) string { return h.ScientificStatus })
	checks = append(checks, expectHonestyValue(rel, "output_marking", outputMarking, core.OutputMarkingSimulated))
	checks = append(checks, expectHonestyValue(rel, "scientific_status", scientificStatus, core.ScientificStatusUnverified))
	if payload.Honesty == nil {
		checks = append(checks, tradePackVerifyCheck("honesty."+rel+".honesty", TradePackVerifyKindHonesty, rel, "honesty", false, "缺少 honesty"))
		return checks
	}
	checks = append(checks, verifyHonestyFields(rel, "honesty", *payload.Honesty, false)...)
	return checks
}

func verifyHonestyFields(path, prefix string, honesty ReportHonesty, requireNote bool) []TradePackVerifyCheck {
	checks := []TradePackVerifyCheck{
		expectHonestyValue(path, prefix+".output_marking", honesty.OutputMarking, core.OutputMarkingSimulated),
		expectHonestyValue(path, prefix+".scientific_status", honesty.ScientificStatus, core.ScientificStatusUnverified),
		expectHonestyValue(path, prefix+".sat_req_007", honesty.SatReq007, SatReq007NotSatisfied),
		expectHonestyValue(path, prefix+".stage_f", honesty.StageF, StageFNotMet),
	}
	if requireNote && strings.TrimSpace(honesty.Note) == "" {
		checks = append(checks, tradePackVerifyCheck("honesty."+path+"."+prefix+".note", TradePackVerifyKindHonesty, path, prefix+".note", false, "缺少 "+prefix+".note"))
	}
	return checks
}

func expectHonestyValue(path, field, got, want string) TradePackVerifyCheck {
	id := "honesty." + path + "." + field
	if strings.TrimSpace(got) == "" {
		return tradePackVerifyCheck(id, TradePackVerifyKindHonesty, path, field, false, "缺少 "+field)
	}
	if got != want {
		return tradePackVerifyCheck(id, TradePackVerifyKindHonesty, path, field, false, fmt.Sprintf("%s 被篡改: 得到 %s，期望 %s", field, got, want))
	}
	return tradePackVerifyCheck(id, TradePackVerifyKindHonesty, path, field, true, field+" 保持 "+want)
}

func scanTradePackExtraFiles(dir string, declared map[string]bool) ([]TradePackVerifyCheck, error) {
	found := make([]string, 0)
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == dir {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		canon := canonicalTradePackRel(rel)
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			if escapeErr := ensureTradePackResolvedInside(dir, path); escapeErr != nil {
				found = append(found, canon+"\x00symlink")
				return nil
			}
		}
		if entry.IsDir() {
			return nil
		}
		found = append(found, canon)
		return nil
	})
	if err != nil {
		return nil, &core.InputError{Path: "dir", Reason: "无法扫描资料包目录"}
	}
	sort.Strings(found)

	checks := make([]TradePackVerifyCheck, 0)
	seen := map[string]bool{}
	for _, item := range found {
		if strings.HasSuffix(item, "\x00symlink") {
			rel := strings.TrimSuffix(item, "\x00symlink")
			if seen[rel] {
				continue
			}
			seen[rel] = true
			checks = append(checks, tradePackVerifyCheck("path."+rel, TradePackVerifyKindPath, rel, "", false, "拒绝逃逸出资料包目录的符号链接: "+rel))
			continue
		}
		if declared[item] || seen[item] {
			continue
		}
		seen[item] = true
		checks = append(checks, tradePackVerifyCheck("extra."+item, TradePackVerifyKindExtra, item, "", false, "未在 manifest.json 登记的多余文件: "+item))
	}
	return checks, nil
}

func readTradePackVerifyFile(dir, rel string) ([]byte, error) {
	path, err := joinTradePackRelPath(dir, rel)
	if err != nil {
		return nil, err
	}
	if err := ensureTradePackResolvedInside(dir, path); err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("缺少文件: %s", rel)
		}
		return nil, fmt.Errorf("无法读取文件: %s", rel)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("路径是目录而不是文件: %s", rel)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("缺少文件: %s", rel)
		}
		return nil, fmt.Errorf("无法读取文件: %s", rel)
	}
	return body, nil
}

func tradePackVerifyCheck(id, kind, path, field string, ok bool, detail string) TradePackVerifyCheck {
	return TradePackVerifyCheck{
		ID:     id,
		Kind:   kind,
		Path:   path,
		Field:  field,
		OK:     ok,
		Detail: detail,
	}
}

func sortTradePackVerifyChecks(checks []TradePackVerifyCheck) {
	sort.SliceStable(checks, func(i, j int) bool {
		if checks[i].Path != checks[j].Path {
			return checks[i].Path < checks[j].Path
		}
		if checks[i].Kind != checks[j].Kind {
			return checks[i].Kind < checks[j].Kind
		}
		if checks[i].Field != checks[j].Field {
			return checks[i].Field < checks[j].Field
		}
		return checks[i].ID < checks[j].ID
	})
}
