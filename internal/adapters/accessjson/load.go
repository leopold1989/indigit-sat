// Package accessjson 读取一次成像访问的假定输入。
//
// 这些字段不是冻结方案的一部分，也不进入单因素对照。
package accessjson

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/imaging"
)

const schemaV0 = "indigit-sat.imaging-access/v0"

// File 是访问 JSON 解析后的假定输入。
type File struct {
	imaging.Access
	SchemeID string
}

type quantity struct {
	Value  float64 `json:"value"`
	Unit   string  `json:"unit"`
	Source string  `json:"source"`
	Note   string  `json:"note"`
}

type rawFile struct {
	Schema              string   `json:"schema"`
	ID                  string   `json:"id"`
	SchemeID            string   `json:"scheme_id"`
	ScientificStatus    string   `json:"scientific_status"`
	Note                string   `json:"note"`
	TargetOrbitAngleRad quantity `json:"target_orbit_angle_rad"`
	TargetCrossTrackRad quantity `json:"target_cross_track_rad"`
	GimbalLimitAlongRad quantity `json:"gimbal_limit_along_rad"`
	GimbalLimitCrossRad quantity `json:"gimbal_limit_cross_rad"`
	FieldOfRegardRad    quantity `json:"field_of_regard_rad"`
	SlewDurationS       quantity `json:"slew_duration_s"`
	SettleDurationS     quantity `json:"settle_duration_s"`
	FOVHalfAngleRad     quantity `json:"fov_half_angle_rad"`
	SunElevationPoorRad quantity `json:"sun_elevation_poor_rad"`
}

// Load 读取并校验访问 JSON。它不读取方案，也不计算序列。
func Load(path string) (File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}
	return Decode(b)
}

// Decode 拒绝未知字段、错误单位和不是 assumed 的来源。
func Decode(b []byte) (File, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var raw rawFile
	if err := dec.Decode(&raw); err != nil {
		return File{}, fmt.Errorf("JSON 无法解析: %w", err)
	}
	var extra struct{}
	if err := dec.Decode(&extra); err != io.EOF {
		return File{}, fmt.Errorf("JSON 含有多余内容")
	}
	if raw.Schema != schemaV0 {
		return File{}, reject("schema", "只接受 indigit-sat.imaging-access/v0")
	}
	if raw.ID == "" {
		return File{}, reject("id", "不能为空")
	}
	if raw.SchemeID == "" {
		return File{}, reject("scheme_id", "不能为空")
	}
	if raw.ScientificStatus != core.ScientificStatusUnverified {
		return File{}, reject("scientific_status", "只能是 unverified")
	}
	if raw.Note == "" {
		return File{}, reject("note", "不能为空")
	}
	angle, err := assumed(raw.TargetOrbitAngleRad, "target_orbit_angle_rad", "rad")
	if err != nil {
		return File{}, err
	}
	cross, err := assumed(raw.TargetCrossTrackRad, "target_cross_track_rad", "rad")
	if err != nil {
		return File{}, err
	}
	along, err := assumed(raw.GimbalLimitAlongRad, "gimbal_limit_along_rad", "rad")
	if err != nil {
		return File{}, err
	}
	gimbalCross, err := assumed(raw.GimbalLimitCrossRad, "gimbal_limit_cross_rad", "rad")
	if err != nil {
		return File{}, err
	}
	regard, err := assumed(raw.FieldOfRegardRad, "field_of_regard_rad", "rad")
	if err != nil {
		return File{}, err
	}
	slew, err := assumed(raw.SlewDurationS, "slew_duration_s", "s")
	if err != nil {
		return File{}, err
	}
	settle, err := assumed(raw.SettleDurationS, "settle_duration_s", "s")
	if err != nil {
		return File{}, err
	}
	fov, err := assumed(raw.FOVHalfAngleRad, "fov_half_angle_rad", "rad")
	if err != nil {
		return File{}, err
	}
	poor, err := assumed(raw.SunElevationPoorRad, "sun_elevation_poor_rad", "rad")
	if err != nil {
		return File{}, err
	}
	return File{
		SchemeID: raw.SchemeID,
		Access: imaging.Access{
			ID:                   raw.ID,
			TargetOrbitAngleRad:  wrapPsi(angle.Value),
			TargetCrossTrackRad:  cross.Value,
			GimbalLimitAlongRad:  along.Value,
			GimbalLimitCrossRad:  gimbalCross.Value,
			FieldOfRegardRad:     regard.Value,
			SlewDurationS:        slew.Value,
			SettleDurationS:      settle.Value,
			FOVHalfAngleRad:      fov.Value,
			SunElevationPoorRad:  poor.Value,
			TargetOrbitAngleNote: angle.Note,
			TargetCrossTrackNote: cross.Note,
			GimbalLimitAlongNote: along.Note,
			GimbalLimitCrossNote: gimbalCross.Note,
			FieldOfRegardNote:    regard.Note,
			SlewDurationNote:     slew.Note,
			SettleDurationNote:   settle.Note,
			FOVHalfAngleNote:     fov.Note,
			SunElevationPoorNote: poor.Note,
		},
	}, nil
}

func assumed(q quantity, path, unit string) (quantity, error) {
	if q.Unit != unit {
		return quantity{}, reject(path, "单位必须是 "+unit)
	}
	if q.Source != core.SourceAssumed {
		return quantity{}, reject(path, "来源必须是 assumed")
	}
	if q.Note == "" {
		return quantity{}, reject(path, "说明不能为空")
	}
	if math.IsNaN(q.Value) || math.IsInf(q.Value, 0) {
		return quantity{}, reject(path, "数值必须是有限数")
	}
	return q, nil
}

func wrapPsi(v float64) float64 {
	p := math.Mod(v+math.Pi, 2*math.Pi) - math.Pi
	if p <= -math.Pi {
		p += 2 * math.Pi
	}
	return p
}

func reject(path, reason string) error {
	return &core.InputError{Path: path, Reason: reason}
}
