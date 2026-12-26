package application

import (
	"fmt"
	"os"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func loadTradePackSide(label, dir string) (loadedTradePackSide, error) {
	raw, manifest, err := loadTradePackManifest(dir, label, label, label+".manifest.json")
	if err != nil {
		return loadedTradePackSide{}, err
	}

	files := make(map[string]verifiedTradePackFile, len(manifest.Artifacts)+1)
	manifestBytes, manifestSHA := tradePackContentDigest(raw)
	manifestFile, err := verifyTradePackDiskFile(label, dir, tradePackManifestName, manifestBytes, manifestSHA, false)
	if err != nil {
		return loadedTradePackSide{}, err
	}
	files[tradePackManifestName] = manifestFile

	seen := map[string]bool{tradePackManifestName: true}
	for i, artifact := range manifest.Artifacts {
		decl := inspectTradePackArtifactDecl(artifact.Name, artifact.Bytes, artifact.SHA256, seen, false)
		if decl.pathErr != nil {
			return loadedTradePackSide{}, &core.InputError{Path: fmt.Sprintf("%s.artifacts[%d].name", label, i), Reason: decl.pathErr.Error()}
		}
		if decl.dup {
			return loadedTradePackSide{}, &core.InputError{Path: fmt.Sprintf("%s.artifacts[%d].name", label, i), Reason: "清单内文件名重复: " + artifact.Name}
		}
		if decl.negBytes {
			return loadedTradePackSide{}, &core.InputError{Path: fmt.Sprintf("%s.artifacts[%d].bytes", label, i), Reason: "字节数不能为负"}
		}
		if decl.emptySHA {
			return loadedTradePackSide{}, &core.InputError{Path: fmt.Sprintf("%s.artifacts[%d].sha256", label, i), Reason: "不能为空"}
		}
		verified, err := verifyTradePackDiskFile(label, dir, artifact.Name, artifact.Bytes, artifact.SHA256, true)
		if err != nil {
			return loadedTradePackSide{}, err
		}
		files[artifact.Name] = verified
	}

	if err := validateTradePackSchemes(label, manifest.Schemes); err != nil {
		return loadedTradePackSide{}, err
	}
	return loadedTradePackSide{label: label, manifest: manifest, files: files}, nil
}

func validateTradePackSchemes(label string, schemes []TradePackScheme) error {
	seen := map[string]bool{}
	for i, scheme := range schemes {
		id := strings.TrimSpace(scheme.SchemeID)
		if id == "" {
			return &core.InputError{Path: fmt.Sprintf("%s.schemes[%d].scheme_id", label, i), Reason: "不能为空"}
		}
		if seen[id] {
			return &core.InputError{Path: fmt.Sprintf("%s.schemes[%d].scheme_id", label, i), Reason: "方案编号重复: " + id}
		}
		seen[id] = true
		if strings.TrimSpace(scheme.FrozenIdentity) == "" {
			return &core.InputError{Path: fmt.Sprintf("%s.schemes[%d].frozen_identity", label, i), Reason: "不能为空"}
		}
		if strings.TrimSpace(scheme.SourceSHA256) == "" {
			return &core.InputError{Path: fmt.Sprintf("%s.schemes[%d].source_sha256", label, i), Reason: "不能为空"}
		}
	}
	return nil
}

func verifyTradePackDiskFile(label, dir, rel string, wantBytes int, wantSHA string, checkDeclared bool) (verifiedTradePackFile, error) {
	path, err := joinTradePackRelPath(dir, rel)
	if err != nil {
		return verifiedTradePackFile{}, &core.InputError{Path: label, Reason: err.Error()}
	}
	body, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return verifiedTradePackFile{}, &core.InputError{Path: label, Reason: "缺少文件: " + rel}
		}
		return verifiedTradePackFile{}, &core.InputError{Path: label, Reason: "无法读取文件: " + rel}
	}
	gotBytes, gotSHA := tradePackContentDigest(body)
	if checkDeclared {
		if gotBytes != wantBytes {
			return verifiedTradePackFile{}, &core.InputError{
				Path:   label,
				Reason: fmt.Sprintf("文件 %s 字节数与清单不符: 磁盘 %d，清单 %d", rel, gotBytes, wantBytes),
			}
		}
		if gotSHA != wantSHA {
			return verifiedTradePackFile{}, &core.InputError{
				Path:   label,
				Reason: fmt.Sprintf("文件 %s SHA-256 与清单不符", rel),
			}
		}
	}
	return verifiedTradePackFile{path: rel, bytes: gotBytes, sha256: gotSHA}, nil
}
