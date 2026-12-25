package application

import (
	"fmt"

	"github.com/leopold1989/indigit-sat/internal/adapters/accessjson"
	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/geometry"
	"github.com/leopold1989/indigit-sat/internal/models/imaging"
)

// PublishImagingAccessFromSource 从路径或内置预设加载方案，再发表一次成像访问的采样序列。
// Path 与 Preset 必须二选一。预设从仓库嵌入字节加载，不依赖当前工作目录。
// 访问输入仍由调用方给出。失败时不返回可发表的 JSON。方案的轨道平均账本不在这里重写。
func PublishImagingAccessFromSource(source SchemeSource, access accessjson.File) ([]byte, error) {
	scheme, hash, err := loadCheckedSchemeFromPathOrPreset("scheme", source.Path, source.Preset)
	if err != nil {
		return nil, err
	}
	return PublishImagingAccess(scheme, hash, access)
}

// PublishImagingAccess 用冻结方案和假定访问输入生成采样序列。
// 失败时不返回可发表的 JSON。方案的轨道平均账本不在这里重写。
func PublishImagingAccess(s core.Scheme, sourceSHA256 string, access accessjson.File) ([]byte, error) {
	if err := requireSourceSHA256(sourceSHA256); err != nil {
		return nil, err
	}
	if err := core.Validate(s); err != nil {
		return nil, err
	}
	if s.ScientificStatus != core.ScientificStatusUnverified || s.OutputMarking != core.OutputMarkingSimulated {
		return nil, fmt.Errorf("方案科学状态或输出标记不符合这一切片")
	}
	if access.SchemeID != s.ID {
		return nil, &core.InputError{Path: "scheme_id", Reason: "与方案 id 不一致"}
	}
	identity, _, err := core.Identity(s)
	if err != nil {
		return nil, err
	}
	model, err := geometry.Build(s)
	if err != nil {
		return nil, err
	}
	doc, err := imaging.Build(imaging.Request{
		SchemeID:         s.ID,
		FrozenIdentity:   prefixedSHA256(identity),
		SourceSHA256:     prefixedSHA256(sourceSHA256),
		AttitudeMode:     s.Assumptions.AttitudeMode.Mode,
		ArrayPointing:    s.Assumptions.ArrayPointing.Mode,
		AltitudeM:        s.Orbit.AltitudeM.Value,
		EarthRadiusM:     s.Assumptions.EarthRadiusM.Value,
		Mu:               s.Assumptions.MuM3S2.Value,
		J2:               s.Assumptions.J2.Value,
		SunSyncPeriodS:   s.Assumptions.SunSyncPeriodS.Value,
		SolarDeclination: s.Assumptions.SolarDeclinationRad.Value,
		NodalLocalTimeH:  s.Orbit.NodalLocalTimeH.Value,
		SolarConstant:    s.Assumptions.SolarConstantWM2.Value,
		SunlitLoadW:      s.Assumptions.SunlitLoadW.Value,
		EclipseLoadW:     s.Assumptions.EclipseLoadW.Value,
		Surfaces:         model.Surfaces,
		Access:           access.Access,
	})
	if err != nil {
		return nil, err
	}
	return encodeReportJSONBytes(doc)
}
