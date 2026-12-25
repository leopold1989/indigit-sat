package application

import (
	"fmt"
	"os"
	"strings"

	"github.com/leopold1989/indigit-sat/configs/schemes"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/core"
)

const schemeSummaryHeadline = "indigit-sat show-scheme"

const schemeSummaryHonestyNote = "本命令仅展示静态方案输入参数，未运行仿真求解。这些参数不是测量，也不是独立验证参考。这不是科学验收。"

const (
	schemeSummarySourceFile   = "file"
	schemeSummarySourcePreset = "preset"
)

// SchemeSummaryField 是方案卡上的一项静态输入。Value 是确定性文本；缺省保持 missing。
type SchemeSummaryField struct {
	Path  string `json:"path"`
	Label string `json:"label"`
	Value string `json:"value"`
	Unit  string `json:"unit,omitempty"`
}

// SchemeSummaryGroup 按工程领域分组列出关键参数。
type SchemeSummaryGroup struct {
	ID     string               `json:"id"`
	Title  string               `json:"title"`
	Fields []SchemeSummaryField `json:"fields"`
}

// SchemeSummaryReport 是一份方案的只读摘要与冻结身份卡。
// 不含时间戳、主机名。不执行仿真，也不改写源文件。
type SchemeSummaryReport struct {
	Command        string               `json:"command"`
	SourceKind     string               `json:"source_kind"`
	Source         string               `json:"source"`
	SchemeID       string               `json:"scheme_id"`
	Name           string               `json:"name"`
	Note           string               `json:"note"`
	SourceSHA256   string               `json:"source_sha256"`
	FrozenIdentity string               `json:"frozen_identity"`
	Groups         []SchemeSummaryGroup `json:"groups"`
	Honesty        ReportHonesty        `json:"honesty"`
}

// SupportedShowSchemePresets 列出 --preset 接受的规范名。
func SupportedShowSchemePresets() []string {
	return schemes.PresetIDs()
}

// ResolveShowSchemePreset 把 --preset 收成规范预设名。空值拒绝。不接受不带 scheme- 前缀的别名。
func ResolveShowSchemePreset(preset string) (string, error) {
	value := strings.TrimSpace(preset)
	if value == "" {
		return "", &core.InputError{Path: "preset", Reason: "不能为空"}
	}
	for _, id := range schemes.PresetIDs() {
		if value == id {
			return id, nil
		}
	}
	return "", &core.InputError{
		Path:   "preset",
		Reason: "只能是 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am",
	}
}

// BuildSchemeSummaryFromFile 只读读取一份方案 JSON，构造摘要与冻结身份卡。
// 复用 schemejson.Decode、core.Validate、core.Identity 与源字节 SHA-256。
// 不跑物理求解，不改写任何文件。失败时不返回半份报告。
func BuildSchemeSummaryFromFile(path string) (SchemeSummaryReport, error) {
	if strings.TrimSpace(path) == "" {
		return SchemeSummaryReport{}, &core.InputError{Path: "scheme", Reason: "路径不能为空"}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return SchemeSummaryReport{}, &core.InputError{Path: "scheme", Reason: "文件不存在"}
		}
		return SchemeSummaryReport{}, &core.InputError{Path: "scheme", Reason: "无法读取方案文件"}
	}
	return buildSchemeSummary(schemeSummarySourceFile, path, raw)
}

// BuildSchemeSummaryFromPreset 只读读取内置嵌入预设，构造摘要与冻结身份卡。
// 预设名必须是 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am。
func BuildSchemeSummaryFromPreset(preset string) (SchemeSummaryReport, error) {
	id, err := ResolveShowSchemePreset(preset)
	if err != nil {
		return SchemeSummaryReport{}, err
	}
	raw, err := schemes.PresetBytes(id)
	if err != nil {
		return SchemeSummaryReport{}, err
	}
	return buildSchemeSummary(schemeSummarySourcePreset, id, raw)
}

// FormatSchemeSummaryReport 按格式写出方案卡。未知格式拒绝。空格式视为 markdown。
func FormatSchemeSummaryReport(report SchemeSummaryReport, format string) (string, error) {
	return formatMarkdownJSONReport(format, func() string {
		return FormatSchemeSummaryReportMarkdown(report)
	}, func() (string, error) {
		return FormatSchemeSummaryReportJSON(report)
	})
}

// FormatSchemeSummaryReportMarkdown 写出确定性中文工程方案卡。不作主观评价。末尾保留换行。
func FormatSchemeSummaryReportMarkdown(report SchemeSummaryReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 方案摘要与冻结身份卡\n\n")
	writeMarkdownQuotedField(&b, "- 命令: ", report.Command)
	writeMarkdownQuotedField(&b, "- 来源种类: ", emptyAsMissing(report.SourceKind))
	writeMarkdownQuotedField(&b, "- 来源: ", emptyAsMissing(report.Source))
	writeMarkdownQuotedField(&b, "- scheme_id: ", emptyAsMissing(report.SchemeID))
	fmt.Fprintf(&b, "- 名称: %s\n", emptyAsMissing(report.Name))
	fmt.Fprintf(&b, "- 说明: %s\n", emptyAsMissing(report.Note))
	writeMarkdownQuotedField(&b, "- source_sha256: ", emptyAsMissing(report.SourceSHA256))
	writeMarkdownQuotedField(&b, "- frozen_identity: ", emptyAsMissing(report.FrozenIdentity))
	fmt.Fprintf(&b, "\n")
	writeHonestyMarkdown(&b, report.Honesty)

	for _, group := range report.Groups {
		fmt.Fprintf(&b, "\n## %s\n\n", group.Title)
		if len(group.Fields) == 0 {
			fmt.Fprintf(&b, "- 无\n")
			continue
		}
		fmt.Fprintf(&b, "| 路径 | 项目 | 值 |\n")
		fmt.Fprintf(&b, "|---|---|---|\n")
		for _, field := range group.Fields {
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n",
				markdownTableCell(field.Path),
				markdownTableCell(field.Label),
				markdownTableCell(schemeSummaryDisplayValue(field)),
			)
		}
	}
	fmt.Fprintf(&b, "\n本报告仅展示静态方案输入参数，不含时间戳或主机名。\n")
	fmt.Fprintf(&b, "未运行仿真求解。这不是科学验收。\n")
	return b.String()
}

// FormatSchemeSummaryReportJSON 写出确定性 JSON。字段顺序由结构体决定，末尾保留换行。
func FormatSchemeSummaryReportJSON(report SchemeSummaryReport) (string, error) {
	return encodeReportJSON(report)
}

func buildSchemeSummary(kind, source string, raw []byte) (SchemeSummaryReport, error) {
	scheme, err := schemejson.Decode(raw)
	if err != nil {
		return SchemeSummaryReport{}, err
	}
	if err := core.Validate(scheme); err != nil {
		return SchemeSummaryReport{}, err
	}
	identity, _, err := core.Identity(scheme)
	if err != nil {
		return SchemeSummaryReport{}, &core.InputError{Path: "scheme", Reason: "无法计算冻结身份"}
	}
	return SchemeSummaryReport{
		Command:        schemeSummaryHeadline,
		SourceKind:     kind,
		Source:         source,
		SchemeID:       scheme.ID,
		Name:           scheme.Name,
		Note:           scheme.Note,
		SourceSHA256:   prefixedSHA256(core.HashBytes(raw)),
		FrozenIdentity: prefixedSHA256(identity),
		Groups:         summarizeSchemeGroups(scheme),
		Honesty:        defaultReportHonesty(schemeSummaryHonestyNote),
	}, nil
}

func summarizeSchemeGroups(scheme core.Scheme) []SchemeSummaryGroup {
	return []SchemeSummaryGroup{
		{ID: "orbit", Title: "轨道", Fields: summarizeOrbitFields(scheme)},
		{ID: "energy", Title: "能源", Fields: summarizeEnergyFields(scheme)},
		{ID: "thermal", Title: "热控", Fields: summarizeThermalFields(scheme)},
		{ID: "payload", Title: "载荷/成像", Fields: summarizePayloadFields()},
		{ID: "attitude", Title: "姿态", Fields: summarizeAttitudeFields(scheme)},
		{ID: "structure", Title: "结构/几何", Fields: summarizeStructureFields(scheme)},
	}
}

func summarizeOrbitFields(scheme core.Scheme) []SchemeSummaryField {
	a := scheme.Assumptions
	return []SchemeSummaryField{
		schemeSummaryQuantity("orbit.altitude_m", "轨道高度", scheme.Orbit.AltitudeM),
		schemeSummaryNumber("orbit.nodal_local_time_h.value", "升交点地方时 LTAN", scheme.Orbit.NodalLocalTimeH.Value, scheme.Orbit.NodalLocalTimeH.Unit),
		schemeSummaryText("orbit.nodal_local_time_h.node_kind", "节点地方时种类", scheme.Orbit.NodalLocalTimeH.NodeKind, ""),
		schemeSummaryText("orbit.nodal_local_time_h.source", "LTAN 来源", scheme.Orbit.NodalLocalTimeH.Source, ""),
		schemeSummaryQuantity("assumptions.earth_radius_m", "地球半径", a.EarthRadiusM),
		schemeSummaryQuantity("assumptions.mu_m3_s2", "引力参数", a.MuM3S2),
		schemeSummaryQuantity("assumptions.j2", "J2", a.J2),
		schemeSummaryQuantity("assumptions.sun_sync_period_s", "太阳同步周期", a.SunSyncPeriodS),
		schemeSummaryQuantity("assumptions.solar_declination_rad", "太阳赤纬", a.SolarDeclinationRad),
	}
}

func summarizeEnergyFields(scheme core.Scheme) []SchemeSummaryField {
	a := scheme.Assumptions
	fields := []SchemeSummaryField{
		schemeSummaryQuantity("assumptions.solar_constant_w_m2", "太阳常数", a.SolarConstantWM2),
		schemeSummaryNumber("assumptions.sunlit_load_w.value", "日照负载", a.SunlitLoadW.Value, a.SunlitLoadW.Unit),
		schemeSummaryText("assumptions.sunlit_load_w.source", "日照负载来源", a.SunlitLoadW.Source, ""),
		schemeSummaryNumber("assumptions.eclipse_load_w.value", "地影负载", a.EclipseLoadW.Value, a.EclipseLoadW.Unit),
		schemeSummaryText("assumptions.eclipse_load_w.source", "地影负载来源", a.EclipseLoadW.Source, ""),
		schemeSummaryText("bus_load_w", "母线负载", schemeSummaryBusLoad(a.SunlitLoadW.Value, a.EclipseLoadW.Value), ""),
		schemeSummaryQuantity("assumptions.battery.energy_capacity_j", "蓄电池容量", a.Battery.EnergyCapacityJ),
		schemeSummaryQuantity("assumptions.battery.usable_fraction", "蓄电池可用比例", a.Battery.UsableFraction),
		schemeSummaryQuantity("assumptions.battery.charge_discharge_efficiency", "蓄电池充放电效率", a.Battery.ChargeDischargeEfficiency),
		schemeSummaryNumber("assumptions.iam_b0", "入射角修正系数", a.IamB0, "1"),
		schemeSummaryNumber("assumptions.eol_degradation", "寿命末期退化分数", a.EOLDegradation, "1"),
		schemeSummaryNumber("assumptions.line_loss_fraction", "线损分数", a.LineLossFraction, "1"),
		schemeSummaryNumber("assumptions.design_margin_fraction", "设计裕度分数", a.DesignMarginFraction, "1"),
		schemeSummaryInt("solar_arrays.count", "帆板数量", len(scheme.SolarArrays), ""),
		schemeSummaryNumber("solar_arrays.area_m2", "帆板平面面积合计", schemeSummaryArrayArea(scheme), "m2"),
	}
	if len(scheme.SolarArrays) > 0 {
		array := scheme.SolarArrays[0]
		fields = append(fields,
			schemeSummaryNumber("solar_arrays.cell_efficiency", "帆板电池效率", array.CellEfficiency, "1"),
			schemeSummaryNumber("solar_arrays.packing_factor", "帆板装填因子", array.PackingFactor, "1"),
			schemeSummaryNumber("solar_arrays.efficiency_temperature_coeff_per_k", "效率温度系数", array.EfficiencyTemperatureCoeffPerK, "1/K"),
			schemeSummaryNumber("solar_arrays.solar_absorptance", "帆板太阳吸收率", array.SolarAbsorptance, "1"),
			schemeSummaryNumber("solar_arrays.substrate_solar_absorptance", "基板太阳吸收率", array.SubstrateSolarAbsorptance, "1"),
		)
	}
	return fields
}

func summarizeThermalFields(scheme core.Scheme) []SchemeSummaryField {
	a := scheme.Assumptions
	fields := []SchemeSummaryField{
		schemeSummaryQuantity("assumptions.albedo", "地球反照率", a.Albedo),
		schemeSummaryQuantity("assumptions.earth_ir_w_m2", "地球红外", a.EarthIRWM2),
		schemeSummaryNumber("assumptions.body_radiator_conductance_w_per_k", "本体到散热面导热", a.BodyRadiatorConductanceWPerK, "W/K"),
		schemeSummaryNumber("assumptions.array_body_conductance_w_per_k", "帆板到本体导热", a.ArrayBodyConductanceWPerK, "W/K"),
		schemeSummaryText("assumptions.conductance_network", "线性导热网络", schemeSummaryConductanceNetwork(a.ConductanceNetwork), ""),
	}
	if len(scheme.Body.Faces) > 0 {
		face := scheme.Body.Faces[0]
		fields = append(fields,
			schemeSummaryNumber("body.faces.solar_absorptance", "本体面太阳吸收率（首面）", face.SolarAbsorptance, "1"),
			schemeSummaryNumber("body.faces.ir_emissivity", "本体面红外发射率（首面）", face.IREmissivity, "1"),
		)
	}
	if len(scheme.SolarArrays) > 0 {
		fields = append(fields, schemeSummaryNumber("solar_arrays.ir_emissivity", "帆板红外发射率", scheme.SolarArrays[0].IREmissivity, "1"))
	}
	fields = append(fields, schemeSummaryInt("radiators.count", "散热面数量", len(scheme.Radiators), ""))
	if len(scheme.Radiators) > 0 {
		radiator := scheme.Radiators[0]
		fields = append(fields,
			schemeSummaryText("radiators[0].name", "第一块散热面名称", radiator.Name, ""),
			schemeSummaryNumber("radiators[0].width_m", "第一块散热面宽度", radiator.WidthM, "m"),
			schemeSummaryNumber("radiators[0].height_m", "第一块散热面高度", radiator.HeightM, "m"),
			schemeSummaryNumber("radiators[0].area_m2", "第一块散热面面积", radiator.WidthM*radiator.HeightM, "m2"),
			schemeSummaryNumber("radiators[0].solar_absorptance", "第一块散热面太阳吸收率", radiator.SolarAbsorptance, "1"),
			schemeSummaryNumber("radiators[0].ir_emissivity", "第一块散热面红外发射率", radiator.IREmissivity, "1"),
		)
	}
	return fields
}

func summarizePayloadFields() []SchemeSummaryField {
	return []SchemeSummaryField{
		schemeSummaryText("payload.imaging_access", "成像访问", reportMissing, ""),
		schemeSummaryText("payload.note", "说明", "方案 JSON 不含成像访问输入。成像访问由独立的 access JSON 提供，本命令不读取。", ""),
	}
}

func summarizeAttitudeFields(scheme core.Scheme) []SchemeSummaryField {
	a := scheme.Assumptions
	return []SchemeSummaryField{
		schemeSummaryText("assumptions.attitude", "本体坐标", a.Attitude, ""),
		schemeSummaryText("assumptions.attitude_mode.mode", "姿态模式", a.AttitudeMode.Mode, ""),
		schemeSummaryText("assumptions.attitude_mode.source", "姿态模式来源", a.AttitudeMode.Source, ""),
		schemeSummaryText("assumptions.array_pointing.mode", "帆板指向", a.ArrayPointing.Mode, ""),
		schemeSummaryText("assumptions.array_pointing.source", "帆板指向来源", a.ArrayPointing.Source, ""),
	}
}

func summarizeStructureFields(scheme core.Scheme) []SchemeSummaryField {
	fields := []SchemeSummaryField{
		schemeSummaryNumber("body.size_m.x", "本体尺寸 X", scheme.Body.SizeM.X, scheme.Body.SizeM.Unit),
		schemeSummaryNumber("body.size_m.y", "本体尺寸 Y", scheme.Body.SizeM.Y, scheme.Body.SizeM.Unit),
		schemeSummaryNumber("body.size_m.z", "本体尺寸 Z", scheme.Body.SizeM.Z, scheme.Body.SizeM.Unit),
		schemeSummaryText("body.size_m.source", "本体尺寸来源", scheme.Body.SizeM.Source, ""),
		schemeSummaryInt("body.faces.count", "本体面数量", len(scheme.Body.Faces), ""),
	}
	for i, array := range scheme.SolarArrays {
		prefix := fmt.Sprintf("solar_arrays[%d]", i)
		fields = append(fields,
			schemeSummaryText(prefix+".name", "帆板名称", array.Name, ""),
			schemeSummaryNumber(prefix+".width_m", "帆板宽度", array.WidthM, array.LengthUnit),
			schemeSummaryNumber(prefix+".height_m", "帆板高度", array.HeightM, array.LengthUnit),
			schemeSummaryNumber(prefix+".thickness_m", "帆板厚度", array.ThicknessM, array.LengthUnit),
			schemeSummaryNumber(prefix+".area_m2", "帆板平面面积", array.WidthM*array.HeightM, "m2"),
		)
	}
	if scheme.Launch == nil {
		fields = append(fields, schemeSummaryText("launch", "发射约束", reportMissing, ""))
		return fields
	}
	launch := scheme.Launch
	fields = append(fields,
		schemeSummaryQuantity("launch.mass_kg", "发射质量", launch.MassKg),
		schemeSummaryNumber("launch.envelope_m.x", "发射包络 X", launch.EnvelopeM.X, launch.EnvelopeM.Unit),
		schemeSummaryNumber("launch.envelope_m.y", "发射包络 Y", launch.EnvelopeM.Y, launch.EnvelopeM.Unit),
		schemeSummaryNumber("launch.envelope_m.z", "发射包络 Z", launch.EnvelopeM.Z, launch.EnvelopeM.Unit),
		schemeSummaryQuantity("launch.injection.altitude_m", "入轨假定高度", launch.Injection.AltitudeM),
		schemeSummaryNumber("launch.injection.nodal_local_time_h.value", "入轨假定 LTAN", launch.Injection.NodalLocalTimeH.Value, launch.Injection.NodalLocalTimeH.Unit),
	)
	return fields
}

func schemeSummaryBusLoad(sunlit, eclipse float64) string {
	if sunlit == eclipse {
		return formatSchemeNumber(sunlit) + " W"
	}
	return reportMissing
}

func schemeSummaryArrayArea(scheme core.Scheme) float64 {
	area := 0.0
	for _, array := range scheme.SolarArrays {
		area += array.WidthM * array.HeightM
	}
	return area
}

func schemeSummaryConductanceNetwork(network *core.ConductanceNetwork) string {
	if network == nil || len(network.Couplings) == 0 {
		return reportMissing
	}
	parts := make([]string, 0, len(network.Couplings))
	for _, coupling := range network.Couplings {
		parts = append(parts, fmt.Sprintf("%s-%s:%s W/K", coupling.From, coupling.To, formatSchemeNumber(coupling.ConductanceWPerK)))
	}
	return strings.Join(parts, "; ")
}

func schemeSummaryQuantity(path, label string, q core.Quantity) SchemeSummaryField {
	return schemeSummaryNumber(path, label, q.Value, q.Unit)
}

func schemeSummaryNumber(path, label string, value float64, unit string) SchemeSummaryField {
	return SchemeSummaryField{Path: path, Label: label, Value: formatSchemeNumber(value), Unit: unit}
}

func schemeSummaryInt(path, label string, value int, unit string) SchemeSummaryField {
	return SchemeSummaryField{Path: path, Label: label, Value: fmt.Sprintf("%d", value), Unit: unit}
}

func schemeSummaryText(path, label, value, unit string) SchemeSummaryField {
	return SchemeSummaryField{Path: path, Label: label, Value: emptyAsMissing(value), Unit: unit}
}

func schemeSummaryDisplayValue(field SchemeSummaryField) string {
	value := emptyAsMissing(field.Value)
	if field.Unit == "" || field.Unit == "1" || value == reportMissing {
		return value
	}
	if field.Unit == "m2" {
		return value + " m²"
	}
	return value + " " + field.Unit
}
