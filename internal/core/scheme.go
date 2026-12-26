// Package core 保存第一切片的不可变方案定义。
// 它不读文件，也不做光照或温度估算。
package core

// 这些字符串是本切片的合同词，不是科学验收结论。
const (
	SchemaV0                         = "indigit-sat.scheme/v0"
	ScientificStatusUnverified       = "unverified"
	OutputMarkingSimulated           = "simulated"
	NodeKindLTAN                     = "ltan"
	AttitudeNadirBodyAxes            = "nadir_body_axes"
	LaunchVerdictConsistent          = "consistent"
	LaunchVerdictInconsistent        = "inconsistent"
	LaunchAgreementMatch             = "match"
	LaunchAgreementDiffer            = "differ"
	AttitudeModeNadirPointing        = "nadir_pointing"
	AttitudeModeVelocityRollToZenith = "velocity_roll_to_zenith"
	ArrayPointingBodyFixed           = "body_fixed"
	ArrayPointingSunFacing           = "sun_facing"
	ThermalExposed                   = "exposed"
	ThermalOccluded                  = "occluded"
	SourceOfficialSpec               = "official_spec"
	SourceMeasured                   = "measured"
	SourceCalibrated                 = "calibrated"
	SourceEstimated                  = "estimated"
	SourceAssumed                    = "assumed"
	EstimateModelID                  = "sso-trade-estimate/v0"
	GltfModelID                      = "scheme-gltf/v0"
	// EfficiencyTemperatureCoeffMinPerK 与 Max 是可选效率温度系数的适用范围，单位 1/K。
	// 0 是常效率。-0.006 是假定的圆整上界，用来挡住 -0.01 这一档，不是数据表，也不是已接受的科学输入。
	EfficiencyTemperatureCoeffMinPerK = -0.006
	EfficiencyTemperatureCoeffMaxPerK = 0
	// IamB0Max 是可选入射角修正系数的假定上界，无量纲。
	// 0 使修正恒为 1。5 是假定的圆整上界，用来挡住更大的系数，不是盖板测量，也不是已接受的科学输入。
	IamB0Max = 5
	// BodyRadiatorConductanceMaxWPerK 是可选本体到散热面导热的假定上界，单位 W/K。
	// 0 表示不拆节点。20 高于公开表里散热器到结构约 1.5 W/K、铝件到铝件约 10 W/K 的数量级，只用来挡住更大的误输入，不是材料极限，也不是已接受的科学输入。
	BodyRadiatorConductanceMaxWPerK = 20
	// ArrayBodyConductanceMaxWPerK 是可选帆板到本体导热的假定上界，单位 W/K。
	// 0 表示帆板节点仍不与本体交换热量。20 只用来挡住更大的误输入，不是铰链测量，也不是已接受的科学输入。
	ArrayBodyConductanceMaxWPerK = 20
	// ConductanceNetworkMaxWPerK 是已发表线性导热网络里一条导体的假定上界，单位 W/K。
	// 与两条单项导热共用 20 这一挡住误输入的圆整上界，不是材料极限，也不是已接受的科学输入。
	ConductanceNetworkMaxWPerK = 20
	NodeArray                  = "array"
	NodeBody                   = "body"
	NodeRadiator               = "radiator"
)

// Scheme 是一份可冻结的参数化方案。几何以这里的尺寸、法向和属性为准。
// 导出的网格只是它的显示副本。
type Scheme struct {
	Schema           string `json:"schema"`
	ID               string `json:"id"`
	Name             string `json:"name"`
	Note             string `json:"note"`
	ScientificStatus string `json:"scientific_status"`
	OutputMarking    string `json:"output_marking"`
	Orbit            Orbit  `json:"orbit"`
	// Launch 是可选的已发表发射约束。nil 或 JSON 缺省表示这份方案不携带它。
	// omitempty 使缺省不进入冻结身份。它不进入能量账，也不改写 Orbit 里的高度和 LTAN。
	Launch      *LaunchConstraint `json:"launch,omitempty"`
	Assumptions Assumptions       `json:"assumptions"`
	Body        Body              `json:"body"`
	SolarArrays []SolarArray      `json:"solar_arrays"`
	Radiators   []Radiator        `json:"radiators"`
}

// Quantity 是带单位和来源的标量。缺字段由校验拒绝，不用零值顶上。
type Quantity struct {
	Value  float64 `json:"value"`
	Unit   string  `json:"unit"`
	Source string  `json:"source"`
}

// Orbit 只含本切片要对照的两项轨道输入。
type Orbit struct {
	AltitudeM       Quantity       `json:"altitude_m"`
	NodalLocalTimeH NodalLocalTime `json:"nodal_local_time_h"`
}

// LaunchConstraint 是已发表的发射设计约束：质量、矩形包络，以及入轨高度和升交点地方时。
// 它不是火箭飞行程序，也不是质量、质心、惯量。入轨假定不替换 Orbit。
type LaunchConstraint struct {
	Note      string          `json:"note"`
	MassKg    Quantity        `json:"mass_kg"`
	EnvelopeM LaunchEnvelope  `json:"envelope_m"`
	Injection LaunchInjection `json:"injection"`
}

// LaunchEnvelope 是假定的矩形包络。三个边长单位 m。它不是由展开帆板算出的收纳外形。
type LaunchEnvelope struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Z      float64 `json:"z"`
	Unit   string  `json:"unit"`
	Source string  `json:"source"`
	Note   string  `json:"note"`
}

// LaunchInjection 是已发表的入轨假定。高度和 LTAN 与方案轨道对照，不写回 Orbit。
type LaunchInjection struct {
	Note            string         `json:"note"`
	AltitudeM       Quantity       `json:"altitude_m"`
	NodalLocalTimeH NodalLocalTime `json:"nodal_local_time_h"`
}

// NodalLocalTime 是升交点地方时 LTAN。NodeKind 只能是 ltan。
// LTDN 不是本切片的方案输入。
type NodalLocalTime struct {
	Value    float64 `json:"value"`
	Unit     string  `json:"unit"`
	Source   string  `json:"source"`
	NodeKind string  `json:"node_kind"`
	Note     string  `json:"note"`
}
