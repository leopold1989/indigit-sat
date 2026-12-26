package core

// Body 是长方体本体。六个面的法向由面名决定，不在文件里另写一套。
type Body struct {
	SizeM SizeM      `json:"size_m"`
	Faces []BodyFace `json:"faces"`
}

// SizeM 的单位字段必须是 m。
type SizeM struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Z      float64 `json:"z"`
	Unit   string  `json:"unit"`
	Source string  `json:"source"`
}

// BodyFace 记录光学和热属性。ThermalRole 为 occluded 时，估算不把它算进吸收，也不把它算进红外发射。
type BodyFace struct {
	Name             string  `json:"name"`
	SolarAbsorptance float64 `json:"solar_absorptance"`
	IREmissivity     float64 `json:"ir_emissivity"`
	ThermalRole      string  `json:"thermal_role"`
	Source           string  `json:"source"`
}

// SolarArray 是单面帆板。发电和红外发射都只使用 normal_body 那一面的平面面积。
// 宽、高、厚和中心都使用 length_unit，本切片只接受 m。
type SolarArray struct {
	Name             string     `json:"name"`
	LengthUnit       string     `json:"length_unit"`
	WidthM           float64    `json:"width_m"`
	HeightM          float64    `json:"height_m"`
	ThicknessM       float64    `json:"thickness_m"`
	NormalBody       [3]float64 `json:"normal_body"`
	CenterBodyM      [3]float64 `json:"center_body_m"`
	SolarAbsorptance float64    `json:"solar_absorptance"`
	IREmissivity     float64    `json:"ir_emissivity"`
	CellEfficiency   float64    `json:"cell_efficiency"`
	// EfficiencyTemperatureCoeffPerK 是可选的相对温度系数，单位 1/K，来源沿用该翼的 source。
	// 0 或 JSON 缺省都是常效率。omitempty 使 0 不进入冻结身份，与缺省字段相同。
	EfficiencyTemperatureCoeffPerK float64 `json:"efficiency_temperature_coeff_per_k,omitempty"`
	PackingFactor                  float64 `json:"packing_factor"`
	SubstrateSolarAbsorptance      float64 `json:"substrate_solar_absorptance"`
	Source                         string  `json:"source"`
}

// Radiator 是散热面。它的发射率面积进入本体节点，暴露本体面也进入本体节点，帆板进入帆板节点。不是有限元网格。
type Radiator struct {
	Name             string     `json:"name"`
	LengthUnit       string     `json:"length_unit"`
	WidthM           float64    `json:"width_m"`
	HeightM          float64    `json:"height_m"`
	ThicknessM       float64    `json:"thickness_m"`
	NormalBody       [3]float64 `json:"normal_body"`
	CenterBodyM      [3]float64 `json:"center_body_m"`
	SolarAbsorptance float64    `json:"solar_absorptance"`
	IREmissivity     float64    `json:"ir_emissivity"`
	Source           string     `json:"source"`
}
