package core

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
