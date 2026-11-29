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

// Assumptions 是估算用的设计假设。它们不是测量，也不是已验收的环境合同。
type Assumptions struct {
	Note                string        `json:"note"`
	Attitude            string        `json:"attitude"`
	AttitudeMode        AttitudeMode  `json:"attitude_mode"`
	ArrayPointing       ArrayPointing `json:"array_pointing"`
	EarthRadiusM        Quantity      `json:"earth_radius_m"`
	MuM3S2              Quantity      `json:"mu_m3_s2"`
	J2                  Quantity      `json:"j2"`
	SunSyncPeriodS      Quantity      `json:"sun_sync_period_s"`
	SolarConstantWM2    Quantity      `json:"solar_constant_w_m2"`
	SolarDeclinationRad Quantity      `json:"solar_declination_rad"`
	Albedo              Quantity      `json:"albedo"`
	EarthIRWM2          Quantity      `json:"earth_ir_w_m2"`
	SunlitLoadW         SunlitLoad    `json:"sunlit_load_w"`
	EclipseLoadW        EclipseLoad   `json:"eclipse_load_w"`
	// IamB0 是可选的入射角修正系数，无量纲，来源 assumed，范围 [0, IamB0Max]。
	// 0 或 JSON 缺省表示在已有入射余弦之外不再乘修正。
	// omitempty 使 0 不进入冻结身份，与缺省字段相同。
	IamB0 float64 `json:"iam_b0,omitempty"`
	// LineLossFraction 是可选的线损分数，无量纲，来源 assumed，范围 [0, 1)。
	// 0 或 JSON 缺省表示送到母线的电功率不再另乘 (1 − 分数)。
	// omitempty 使 0 不进入冻结身份，与缺省字段相同。
	LineLossFraction float64 `json:"line_loss_fraction,omitempty"`
	// EOLDegradation 是可选的寿命末期退化分数，无量纲，来源 assumed，范围 [0, 1)。
	// 0 或 JSON 缺省表示仍用寿初电池效率。非零时有效效率为 cell_efficiency 乘 (1 − 分数)。
	// omitempty 使 0 不进入冻结身份，与缺省字段相同。
	EOLDegradation float64 `json:"eol_degradation,omitempty"`
	// DesignMarginFraction 是可选的设计裕度分数，无量纲，来源 assumed，范围 [0, 1)。
	// 0 或 JSON 缺省表示不再把已经算出的电功率乘 (1 − 分数)。
	// 它是规划降额，不是热项。omitempty 使 0 不进入冻结身份，与缺省字段相同。
	DesignMarginFraction float64 `json:"design_margin_fraction,omitempty"`
	// BodyRadiatorConductanceWPerK 是可选的本体到散热面线性导热，单位 W/K，来源 assumed。
	// 0 或 JSON 缺省表示散热面仍留在本体节点，不进入冻结身份。
	// 正数把散热面拆成第三个稳态节点。这不是测量，也不是视角系数。
	BodyRadiatorConductanceWPerK float64 `json:"body_radiator_conductance_w_per_k,omitempty"`
	// ArrayBodyConductanceWPerK 是可选的帆板到本体线性导热，单位 W/K，来源 assumed。
	// 0 或 JSON 缺省表示帆板节点仍不与本体交换热量，不进入冻结身份。
	// 正数按 Q = G (T_array - T_body) 耦合。这不是测量，也不是视角系数，也不是辐射导体。
	ArrayBodyConductanceWPerK float64 `json:"array_body_conductance_w_per_k,omitempty"`
	// ConductanceNetwork 是已发表的线性导热网络。nil 或全部导体为 0 时不进入冻结身份。
	// 节点只允许本体、帆板，以及方案里已经有散热面时的散热面。它不是第三十一个授权因素。
	ConductanceNetwork *ConductanceNetwork `json:"conductance_network,omitempty"`
	// RecordedBusLoadW 不是方案输入。方案 JSON 若仍写 bus_load_w，只把它留在这里，
	// 供运行时核对与合成结果是否一致。json:"-" 使它不进入冻结身份，也不参与单因素分类。
	RecordedBusLoadW *Quantity `json:"-"`
	Battery          Battery   `json:"battery"`
}

// ConductanceNetwork 是本体、帆板和散热面之间已经发表的线性导体。
// 缺省、空列表或每条导体都是 0 时，与没有这一对象相同。
// 这不是任意 N 节点网络，也不是视角系数，也不是辐射导体。
type ConductanceNetwork struct {
	Note      string                `json:"note"`
	Couplings []ConductanceCoupling `json:"couplings,omitempty"`
}

// ConductanceCoupling 是两个已授权节点之间的一条线性导热。
// 单位 W/K，来源 assumed。方向不区分 from 与 to。
type ConductanceCoupling struct {
	From             string  `json:"from"`
	To               string  `json:"to"`
	ConductanceWPerK float64 `json:"conductance_w_per_k"`
}

// SunlitLoad 是日照区间负载。单位 W。
// 它与地影负载按已发表的日照分数合成轨道平均 bus_load_w。
// 它不是瓦特端口。Note 不能为空。说明文字不参与单因素分类。
type SunlitLoad struct {
	Value  float64 `json:"value"`
	Unit   string  `json:"unit"`
	Source string  `json:"source"`
	Note   string  `json:"note"`
}

// EclipseLoad 是地影区间负载。单位 W。
// 地影焦耳抽取只使用它，不使用日照负载。
// 它不是瓦特端口。它只通过合成后的轨道平均 bus_load_w 进入瓦特账和电热残差。
// 示例方案的默认值与日照负载同为 30 W，因此不改这两段时合成负载仍是 30 W。
// Note 不能为空。说明文字不参与单因素分类。
type EclipseLoad struct {
	Value  float64 `json:"value"`
	Unit   string  `json:"unit"`
	Source string  `json:"source"`
	Note   string  `json:"note"`
}

// Battery 是冻结的蓄电池能量容量、一次地影可用比例和充放电效率。
// 容量单位 J。可用比例与充放电效率都无量纲，来源 assumed，范围 (0, 1]。
// 效率默认 1。现有单圈账只把它乘进可用能量，不分成充电与放电两个因素。
// 它不是充电控制器，也不表示温度、佩克特定律或健康状态已经验证。
type Battery struct {
	EnergyCapacityJ           Quantity `json:"energy_capacity_j"`
	UsableFraction            Quantity `json:"usable_fraction"`
	ChargeDischargeEfficiency Quantity `json:"charge_discharge_efficiency"`
	Note                      string   `json:"note"`
}

// AttitudeMode 是冻结的运动学模式词。它不是姿态控制输出，也不是六自由度状态。
// Attitude 仍是假定的本体坐标 nadir_body_axes。Mode 选择法向如何写进那套坐标。
type AttitudeMode struct {
	Mode   string `json:"mode"`
	Source string `json:"source"`
	Note   string `json:"note"`
}

// ArrayPointing 是冻结的帆板指向词。它作用在姿态模式已经写进假定 nadir_body_axes 的法向之后。
// 它不是帆板驱动机构，也不是姿态控制律。body_fixed 继续使用存储法向。
type ArrayPointing struct {
	Mode   string `json:"mode"`
	Source string `json:"source"`
	Note   string `json:"note"`
}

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
