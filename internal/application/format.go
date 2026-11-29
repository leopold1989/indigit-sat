package application

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/battery"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

// Caveats 是每次打印都带上的限制。它们不是验收结论。
func Caveats() []string {
	return []string{
		"scientific_status 为 unverified。这些数字不是测量，也不是独立验证。",
		"光照、地影、功率裕度、温度包络、能量/功率账本、地影焦耳收支和 glTF 标记为 simulated。",
		"节点地方时是升交点地方时 LTAN，词为 ltan，单位 h，范围 [0, 24)。",
		"LTDN 是降交点地方时，不是方案输入。圆轨道太阳同步轨道上，它与 LTAN 通常约差 12 小时；这是派生说明，不是另一项冻结输入，也不是已核对的结论。",
		"beta 使用 sin β = cos δ sin i sin(Ω−α) + sin δ cos i，其中 Ω−α = (LTAN − 12) × π/12。本切片不计算 LTDN 一支。",
		"光照是日照时间分数，单位 1。地影是每轨地影时长，单位 s。二者是 simulated。",
		"轨道部分只使用圆轨道、球地球、圆柱本影和 J2 太阳同步倾角，没有半影、大气或精密星历。",
		"姿态参考系仍是假定的对地本体轴 nadir_body_axes：+X 沿迹，+Y 轨道法向，+Z 天底。attitude_mode 是冻结的运动学模式词，不是姿态控制，也不是六自由度。nadir_pointing 不旋转法向。velocity_roll_to_zenith 把本体向量 (x, y, z) 写成 (x, z, -y)，本体 +Y 指向假定天顶。地影不使用这个旋转。glTF 网格仍在本体坐标。",
		"array_pointing 是冻结的帆板指向词，作用在姿态模式已经写进假定 nadir_body_axes 的法向之后。body_fixed 保持那些存储法向。sun_facing 在每个 ψ 把发电表面的法向换成同一坐标里的太阳方向，日照样本上的入射余弦为 1；两翼独立指向同一方向，不是共用铰链。本体面和散热面不改指向。地影几何不使用这个指向，地影样本发电仍为 0。表面中心不移动。glTF 仍使用存储法向。这不是帆板驱动，也不是六自由度。",
		"默认温度是两个稳态节点的包络，单位 K。帆板节点拥有帆板平面，所有者 array_node。本体节点拥有暴露本体面和散热面，所有者 body_node。默认这两个节点不交换热量：可选帆板到本体导热为 0 或 JSON 缺省时没有这条路径，节点之间的辐射交换需要视角系数，本切片不算视角系数，所以这一项不写入。这不是内外结构那一对节点，也不是热有限元，也不是多层隔热网络，也不是飞行预测，也不是 Thermal Desktop。可选本体到散热面导热大于 0 时，散热面成为第三个稳态节点 radiator_node，只与本体节点做假定线性导热，没有视角系数；0 或 JSON 缺省时散热面仍留在本体节点。可选帆板到本体导热大于 0 时，耦合是 Q = G (T_array - T_body)，没有视角系数，也没有辐射导体；两条导热都为正时才是三个节点。0 或 JSON 缺省时帆板节点仍不交换热量。方案还可以发表一条线性导热网络，节点只允许本体、帆板，以及已经有散热面时的散热面；缺省或全部为 0 时不进入冻结身份，也不改变上面的路径。正的帆板到散热面导热才由 Go 解这个网络。这不是第三十一个授权因素，也不是任意 N 节点网络。遮挡本体面不吸收，也不发射。帆板只用方案里已有的一面平面面积，不是背面发射率。合成后的 bus_load_w 只加在本体节点上。缺温度不写成 0 K。Totani 等 2014 只作为先做双节点再做多节点的流程参考，不是已接受的科学输入。",
		"散热面的平面面积是 width_m 乘 height_m，单位 m²，不是带厚度的网格表面积。SAT-REQ-005 的 radiator_area 只改 radiators[0].width_m，单位 m，并保持该面的 height_m。这块面积不进入帆板发电、power_margin_w 或地影焦耳。",
		"第一块散热面的红外发射率同时用于该面的热辐射和地球红外吸收，温度包络是这两项的净结果。SAT-REQ-005 的 radiator_emissivity 只改 radiators[0].ir_emissivity，并保持太阳吸收率、宽度、高度和法向。默认方案保持 0.85。这不是涂覆库，没有视角系数，也不是多节点热网络。",
		"第一块散热面的太阳吸收率只缩放该面的太阳直射吸收和反照吸收，不缩放地球红外吸收，也不进入帆板发电。SAT-REQ-005 的 radiator_solar_absorptance 只改 radiators[0].solar_absorptance，无量纲，来源 assumed，并保持红外发射率、宽度、高度和法向。默认方案保持 0.2。入射余弦为 0 的样本不因这一吸收率改变热流。这不是涂覆库，没有视角系数，也不是多节点热网络。",
		"假定地球反照率 assumptions.albedo 无量纲，来源 assumed，默认方案为 0.3。它已经缩放进该面所在节点的稳态包络里各面在日照样本上的反照吸收，反照项还乘该面朝向天底的分量。SAT-REQ-005 的 albedo 只改 assumptions.albedo.value，并保持太阳常数、地球红外通量、几何、光学属性和负载不变。它不进入帆板发电，也不改动日照分数与地影时长。这不是视角系数库，也不是多节点热网络。",
		"假定地球红外通量 assumptions.earth_ir_w_m2 单位 W/m2，来源 assumed，默认方案为 230。它已经缩放进该面所在节点的稳态包络里各面的地球红外吸收，吸收项还乘该面的红外发射率和朝向天底的分量。SAT-REQ-005 的 earth_ir 只改 assumptions.earth_ir_w_m2.value，并保持太阳常数、反照率、几何、光学属性和负载不变。它不进入帆板发电，也不改动日照分数与地影时长。这不是视角系数库，也不是多节点热网络。",
		"帆板的平面面积是 width_m 乘 height_m，单位 m²，不是带厚度的网格表面积。SAT-REQ-005 的 array_area 只改各翼共同的 width_m，单位 m，并保持 height_m。两翼宽度必须相同。这一面积进入帆板发电。",
		"帆板电池效率 cell_efficiency 无量纲，来源 assumed。默认方案两翼都是 0.3。SAT-REQ-005 的 array_cell_efficiency 只改各翼共同的 cell_efficiency，并保持 packing_factor、太阳吸收率、基板太阳吸收率、宽度、高度、厚度、法向和帆板指向。两翼效率必须相同。这一效率进入帆板发电。它不是温度相关效率，也不是电池 I-V 曲线库。直射热残差的电池区含 (1-cell_efficiency)。电热残差仍使用合成后的轨道平均 bus_load_w，不把发电余量当作热输入。地影样本发电仍是 0 W，所以地影焦耳不随这一效率改变。",
		"可选效率温度系数 efficiency_temperature_coeff_per_k 单位 1/K，来源 assumed，范围 [-0.006, 0]。默认两翼都是 0，JSON 可以不写；0 不进入冻结身份。SAT-REQ-005 的 array_efficiency_temperature_coeff 只改各翼共同的这一系数。0 是常效率，发电仍是 cell_efficiency 乘 packing_factor 乘入射太阳，不读取温度。非零时 η = cell_efficiency × (1 + coeff × (T_array − 300 K))。这条线性关系是靠近 300 K 的一阶形式，不是飞行预测。T_array 是常效率残差下该 ψ 的帆板节点温度，不是本体节点温度。300 K 和示例系数 -0.005 1/K 都是假定圆整值，不是数据表温度，也不是已接受的科学输入。-0.005 1/K 是偏陡的假定灵敏度，不是 30% 这一类电池的估计。温度缺失的样本不把修正写成 0 K；地影样本仍是 0 W。修正后的效率不写回直射残差，温度也不再解一次。这是一次电修正，不是耦合迭代，也不是电池 I-V 库，也不是 DET 电压模型。离 300 K 大约 60 K、帆板约 240 K 的结果只是线性外推，不确定度大，不是可靠的冷况增益。Gomez-San-Juan 等 IEEE TAES 2020 只作为流程边界。成像访问样本仍用常效率。输出标记 simulated，科学状态 unverified。",
		"可选入射角修正系数 assumptions.iam_b0 无量纲，来源 assumed，范围 [0, 5]。默认 0，JSON 可以不写；0 不进入冻结身份。SAT-REQ-005 的 iam 只改这一系数。0 时修正恒为 1，发电仍只乘入射余弦。非零时，余弦为正的样本上修正等于 1 - iam_b0 * (1/cos - 1)；式子为负时取 0，不把负透过率写进功率或热流。它不替换余弦。同一修正乘在发电和帆板直射热残差已经使用的直射项上，所以帆板节点温度可以跟着变。反照、地球红外、本体面和散热面不乘这一修正。它排在线损之前，也排在可选温度修正之前。线损仍只缩放已经算出的电功率，不写回残差。效率温度系数的公式、范围 [-0.006, 0] 和既有适用文字不改，修正仍不写回残差。正入射时修正为 1，sun_facing 的日照样本不因这一系数改变。地影样本仍是 0 W。示例系数是假定圆整值，用来让方案 A 的发电跨过 1 W，不是盖板测量，也不是讲义里的百分数，也不是已接受的科学输入。常被引用的 0.05 或 0.1 这一量级不写入求解器。NASA MSFC 立方星电源讲义把入射角写在寿命末期、线损那一组和设计裕度之前。本因素只取入射角修正，不取寿命末期，也不取设计裕度。成像访问样本使用同一修正；字段缺省时已发表序列不改。输出标记 simulated，科学状态 unverified。",
		"可选线损分数 assumptions.line_loss_fraction 无量纲，来源 assumed，范围 [0, 1)。默认 0，JSON 可以不写；0 不进入冻结身份。SAT-REQ-005 的 line_loss 只改这一分数。0 时送到母线的电功率与缺省发电相同。非零时该电功率再乘 (1 − line_loss_fraction)。它排在电池效率、装填因子、入射余弦、可选入射角修正和可选温度修正之后，不写回直射热残差，也不进入温度包络。地影样本仍是 0 W。示例 0.05 是假定圆整值，用来让发电跨过 1 W，不是讲义里的百分数，也不是已接受的科学输入。NASA MSFC 立方星电源讲义把线损写在入射角和寿命末期之后、设计裕度之前，并与 MPPT 和二极管合在一组。本因素只取线损，不取那一组，不取入射角，不取寿命末期，也不取设计裕度。成像访问样本使用同一乘数；字段缺省时已发表序列不改。输出标记 simulated，科学状态 unverified。",
		"可选寿命末期退化分数 assumptions.eol_degradation 无量纲，来源 assumed，范围 [0, 1)。默认 0，JSON 可以不写；0 不进入冻结身份。SAT-REQ-005 的 eol 只改这一分数。0 时仍用寿初电池效率，发电与缺省相同。非零时有效电池效率等于 cell_efficiency × (1 − eol_degradation)。发电使用这一有效效率。帆板直射热残差的电池区使用同一有效效率，少转换的阳光留在残差里，帆板节点温度可以跟着变。基板区、反照、地球红外、本体面和散热面不乘这一分数。它排在入射余弦和可选入射角修正之后、线损之前。效率温度系数的公式、范围 [-0.006, 0] 和既有适用文字不改，修正仍不写回残差；系数非零时公式仍从 cell_efficiency 出发，再乘 (1 − eol_degradation)。线损仍只缩放已经算出的电功率，不写回残差。入射角修正的公式、范围和残差写回不改。地影样本仍是 0 W。示例 0.03 是假定圆整值，用来让方案 A 的发电跨过 1 W，不是讲义里的百分数，也不是已接受的寿命末期估计。NASA MSFC 立方星电源讲义的算例把寿命末期环境写成剩余 93%，少掉的 7% 在方案 A 上是 3.061027 W，高于 1 W，所以 0.03 不是为了跨过门槛而故意加大的陡峭假设。本因素只取寿命末期，不取入射角，不取线损那一组，也不取设计裕度。成像访问样本使用同一有效效率；字段缺省时已发表序列不改。输出标记 simulated，科学状态 unverified。",
		"可选设计裕度分数 assumptions.design_margin_fraction 无量纲，来源 assumed，范围 [0, 1)。默认 0，JSON 可以不写；0 不进入冻结身份。SAT-REQ-005 的 design_margin 只改这一分数。0 时送到母线的电功率与缺省发电相同。非零时，线损已经缩放过的电功率再乘 (1 − design_margin_fraction)。它排在线损之后，不写回直射热残差，也不进入温度包络。地影样本仍是 0 W。示例 0.03 是假定圆整值，用来让方案 A 的发电跨过 1 W，不是讲义里的百分数，也不是已接受的科学输入。讲义量级的裕度在方案 A 上高于 1 W，所以 0.03 不是为了跨过门槛而故意加大的陡峭假设。NASA MSFC 立方星电源讲义把 growth margin 与 designers margin 写在线损那一组之后。本因素只取设计裕度，不取那一组，不取入射角，不取寿命末期，也不把负载或帆板面积改成另一项因素。线损、寿命末期和入射角修正的公式、范围和残差划分不改。效率温度系数的公式、范围 [-0.006, 0] 和既有适用文字不改。成像访问样本使用同一乘数；字段缺省时已发表序列不改。输出标记 simulated，科学状态 unverified。",
		"帆板装填因子 packing_factor 无量纲，来源 assumed，范围是 (0, 1]。默认方案两翼都是 0.9。SAT-REQ-005 的 array_packing_factor 只改各翼共同的 packing_factor，并保持 cell_efficiency、太阳吸收率、基板太阳吸收率、宽度、高度、厚度、法向和帆板指向。两翼装填因子必须相同。这一装填因子进入帆板发电，也按电池区 F_p 与基板区 (1-F_p) 拆分直射热残差。它不是遮挡模型，也不是电池 I-V 曲线库。电热残差仍使用合成后的轨道平均 bus_load_w，不把发电余量当作热输入。地影样本发电仍是 0 W，所以地影焦耳不随这一装填因子改变。",
		"帆板太阳吸收率 solar_absorptance 无量纲，来源 assumed。默认方案两翼都是 0.92。它是直射残差里电池区的 α_sc，也仍缩放未拆分的整面反照。直射残差是 solar_absorptance*(1-cell_efficiency)*packing_factor 加上 substrate_solar_absorptance*(1-packing_factor)，不再把吸收低于电转换的部分记 0。SAT-REQ-005 的 array_solar_absorptance 只改各翼共同的 solar_absorptance，并保持 cell_efficiency、packing_factor、基板太阳吸收率、红外发射率、宽度、高度、厚度、法向和帆板指向。两翼吸收率必须相同。这一吸收率不进入帆板发电。它不是视角系数，也不是多节点热网络，也不是涂覆库。电热残差仍使用合成后的轨道平均 bus_load_w，不把发电余量当作热输入。",
		"帆板基板太阳吸收率 substrate_solar_absorptance 无量纲，来源 assumed，范围是 (0, 1]。默认方案两翼都是 0.4。这是假定的圆整值，低于电池区已有的 0.92，用来区分基板区，不是登记过的材料光谱，也不是已接受的科学输入。两翼共享同一值。直射残差的基板区是它乘 (1-packing_factor)；电池区是 solar_absorptance*(1-cell_efficiency)*packing_factor。反照仍用整面 solar_absorptance，不拆分，也不乘 (1-cell_efficiency)。发电不乘太阳吸收率，所以残差不是功率账瓦特的补数。SAT-REQ-005 的 array_substrate_solar_absorptance 只改各翼共同的 substrate_solar_absorptance，并保持 cell_efficiency、packing_factor、太阳吸收率、红外发射率、宽度、高度、厚度、法向和帆板指向。它不进入帆板发电。温度包络两端都要出现至少 1 K 的差才发表；瓦特量若同时移动，绝对差也至少 1 W。它不是视角系数，也不是夹胶因子，也不是温度相关效率，也不是多节点热网络。电热残差仍使用合成后的轨道平均 bus_load_w，不把发电余量当作热输入。",
		"帆板红外发射率 ir_emissivity 无量纲，来源 assumed，范围是 [0, 1]。默认方案两翼都是 0.85。两翼共享同一值。它进入该翼在帆板节点里的热辐射，也在天底分量不为 0 时进入地球红外吸收。发射使用已有的一面平面面积，不是背面发射率。SAT-REQ-005 的 array_ir_emissivity 只改各翼共同的 ir_emissivity，并保持 cell_efficiency、packing_factor、太阳吸收率、基板太阳吸收率、宽度、高度、厚度、法向和帆板指向。它不进入帆板发电。帆板节点温度包络两端都要出现至少 1 K 的差才发表。本体节点不与帆板节点交换热量。这不是视角系数，也不是多节点热网络，也不是多层隔热网络。Totani 等 2014 只作为流程参考，不是已接受的科学输入。",
		"本体面太阳吸收率 solar_absorptance 无量纲，来源 assumed，范围是 [0, 1]。默认方案六个面都是 0.5。六个面共享同一值。它只缩放暴露本体面的太阳直射吸收和反照吸收，不进入红外发射，也不进入帆板发电。遮挡面的数值一起改变，使共享值保持一个数，但仍不进入热账。SAT-REQ-005 的 body_solar_absorptance 只改这一共同太阳吸收率，并保持红外发射率和 thermal_role。本体节点温度包络出现至少 1 K 的差才发表。帆板节点不随这一吸收率改变。这不是视角系数，也不是多节点热网络，也不是涂覆库。",
		"本体面红外发射率 ir_emissivity 无量纲，来源 assumed，范围是 [0, 1]。默认方案六个面都是 0.8。六个面共享同一值。暴露面的这一发射率同时用于本体节点的热辐射和地球红外吸收。遮挡面的数值一起改变，但仍不进入吸收或发射。SAT-REQ-005 的 body_ir_emissivity 只改这一共同红外发射率，并保持太阳吸收率和 thermal_role。它不进入帆板发电。本体节点温度包络两端都要出现至少 1 K 的差才发表。帆板节点不与本体节点交换热量。这不是视角系数，也不是多节点热网络，也不是多层隔热网络。",
		"太阳赤纬 assumptions.solar_declination_rad 单位 rad，来源 assumed。默认方案保持 0。它进入已有的 LTAN β 公式，不是精密星历，不是带日期的季节模型，也不引入历元。SAT-REQ-005 的 solar_declination 只改 assumptions.solar_declination_rad.value，并保持高度、LTAN、姿态、帆板指向、帆板与散热几何、电池效率、装填因子和光学属性。日照分数、地影时长、发电、功率裕度、地影焦耳和温度包络按实际差值读取。两段负载相等时，合成的 bus_load_w 不因日照分数改变。合成公式不改。",
		"蓄电池可用比例 assumptions.battery.usable_fraction 无量纲，来源 assumed，范围 (0, 1]。默认方案是 0.8。它已经把假定容量读成一次地影的可用能量。SAT-REQ-005 的 battery_usable_fraction 只改 assumptions.battery.usable_fraction.value，并保持能量容量和充放电效率。它不进入瓦特账，也不进入温度包络。这不是充放电效率，也不是电池 I-V 库，也不是多圈荷电状态。",
		"蓄电池充放电效率 assumptions.battery.charge_discharge_efficiency 无量纲，来源 assumed，范围 (0, 1]。默认方案是 1。此前账本没有这一项，等价于不另计损耗，所以默认不改变已有焦耳数。现有单圈地影账只有可用能量这一处可以乘入效率：地影发电在当前模型里是 0 J，也没有日照充电能量项，因此充电与放电合成一个因素，不分成两个授权路径。SAT-REQ-005 的 battery_charge_discharge_efficiency 只改 assumptions.battery.charge_discharge_efficiency.value，并保持能量容量和可用比例。它不进入瓦特账，也不进入温度包络。发表要求可用能量和地影能量余量的绝对差都至少 1 J，不用 1 W 或 1 K 当作门槛。这不是电池 I-V 库，也不是多圈荷电状态，也不是峰值负载时段。",
		"地球红外吸收使用热发射率，并假定只有朝向天底的分量看见地球。",
		"功率裕度是轨道平均发电减去合成的 bus_load_w，单位 W。bus_load_w = sunlit_load_w × illumination_sunlit_fraction + eclipse_load_w × (1 - illumination_sunlit_fraction)。日照分数用已经发表的圆轨道圆柱本影结果，不另建照度模型。合成结果标记 simulated，不是第三个独立假定输入。默认方案的日照负载与地影负载都是 30 W，所以合成后的 bus_load_w 仍是 30 W。assumptions.sunlit_load_w 与 assumptions.eclipse_load_w 都不是瓦特端口；它们只通过合成后的 bus_load_w 进入瓦特账。电热残差使用这一合成负载，所以只改其中一段时温度包络可能跟着变。地影焦耳抽取只使用 eclipse_load_w，不使用日照负载。地影区间的负载抽取、地影发电、可用能量和余量写在账本旁，单位 J。负载抽取等于 eclipse_load_w 乘几何地影时长。地影发电等于地影样本功率的平均乘同一时长；当前模型里这些样本是 0 W，所以地影发电能量是 0 J。可用能量等于假定容量乘假定可用比例再乘假定充放电效率。默认效率是 1。余量等于可用能量加地影发电再减负载抽取。余量大于或等于 0 时 eclipse_verdict 为 carries，小于 0 时为 deficit。这些焦耳数不加入 power_margin_w。若方案 JSON 仍写 assumptions.bus_load_w，它只作为与上述合成一致的记录，来源必须是 simulated；不一致则拒绝，不发表结果。这不是充电控制器，也不是多圈荷电状态，也不是工作模式库，也不是已验证的供电结论。",
		"轨道平均使用固定的 360 个样本。这是方法参数，不是精度门。",
		"采样覆盖一个交点周期。共享采样时刻是同一组 ψ，不是 UTC。发表用的轨道平均使用 360 个样本。时间细化用 720 个样本，并记录绝对差。这是工程证据，不是精度门。",
		ledger.SignConvention(),
		"每个参与模型的适用域写在 domain 行，其中包括 circular SSO approximation、no epoch 和 assumed nadir_body_axes，以及本切片已经声明的简化。这是工程记录，不是领域评审通过。",
		"失败的对照或导出不写出已接受状态，也不留下半成品文件。",
		"权威几何是方案参数，单位 m。glTF 只是显示副本，元数据保持 simulated 与 unverified。",
		"本切片没有历元，也不使用 UTC、TT、TDB 或 UT1。",
	}
}

// FormatRun 打印一个方案。计算行带 simulated，节点地方时带 ltan。
func FormatRun(result Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "indigit-sat run\n")
	writeIdentity(&b, result)
	fmt.Fprintf(&b, "column\tquantity\tunit\tmarking\tvalue\n")
	for _, row := range result.Values {
		fmt.Fprintf(&b, "value\t%s\t%s\t%s\t%s\n", row.Name, row.Unit, row.Marking, cell(row.Present, row.Value))
	}
	fmt.Fprintf(&b, "auxiliary\n")
	for _, row := range result.Auxiliary {
		fmt.Fprintf(&b, "auxiliary\t%s\t%s\t%s\t%s\n", row.Name, row.Unit, row.Marking, cell(row.Present, row.Value))
	}
	writeAudit(&b, result.Domains, result.Ledger.Terms, result.Eclipse, result.Refinement)
	writeNotes(&b, append(append([]string{}, Caveats()...), result.Notes...))
	return b.String()
}

// FormatCompare 打印方案 B 减方案 A。
func FormatCompare(cmp Comparison) string {
	var b strings.Builder
	headline := cmp.Headline
	if headline == "" {
		headline = "indigit-sat compare"
	}
	fmt.Fprintf(&b, "%s\n", headline)
	fmt.Fprintf(&b, "model_id: %s\n", core.EstimateModelID)
	fmt.Fprintf(&b, "scientific_status: %s\n", core.ScientificStatusUnverified)
	fmt.Fprintf(&b, "output_marking: %s\n", core.OutputMarkingSimulated)
	fmt.Fprintf(&b, "node_kind: %s\n", cmp.A.NodeKind)
	fmt.Fprintf(&b, "beta_mapping: %s\n", core.NodeKindLTAN)
	fmt.Fprintf(&b, "difference_class: %s\n", cmp.Class)
	if cmp.SingleFactor == "" {
		fmt.Fprintf(&b, "single_factor: none\n")
	} else {
		fmt.Fprintf(&b, "single_factor: %s\n", cmp.SingleFactor)
	}
	if cmp.AnalysisCase != "" {
		fmt.Fprintf(&b, "analysis_case: %s\n", cmp.AnalysisCase)
		fmt.Fprintf(&b, "analysis_case_label: %s\n", cmp.AnalysisCaseLabel)
		fmt.Fprintf(&b, "case_base: %s\n", cmp.CaseBase)
	}
	writeSide(&b, "scheme_a", cmp.A)
	writeSide(&b, "scheme_b", cmp.B)
	if len(cmp.Changed) == 0 {
		fmt.Fprintf(&b, "changed_inputs: none\n")
	} else {
		fmt.Fprintf(&b, "changed_inputs: %s\n", strings.Join(cmp.Changed, " "))
	}
	if cmp.DerivedFactor != "" {
		fmt.Fprintf(&b, "derived_factor: %s\n", cmp.DerivedFactor)
		fmt.Fprintf(&b, "derived_base: %s\n", cmp.DerivedBase)
		fmt.Fprintf(&b, "derived_other: %s\n", cmp.DerivedOther)
		fmt.Fprintf(&b, "derived_source: %s\n", cmp.DerivedSource)
	}
	if len(cmp.UnchangedQuantities) > 0 {
		fmt.Fprintf(&b, "unchanged_quantities: %s\n", strings.Join(cmp.UnchangedQuantities, " "))
	}
	writeSampleHeader(&b, cmp.SamplesPerOrbit, cmp.RefinementSamples, cmp.SampleSpan, cmp.SampleFormula, cmp.SampleTimesSHA256, cmp.SamplePsiFirst, cmp.SamplePsiLast)
	if len(cmp.CaseFactors) > 0 {
		fmt.Fprintf(&b, "case_factors\n")
		for _, factor := range cmp.CaseFactors {
			fmt.Fprintf(&b, "case_factor\t%s\t%s\t%s\t%s\t%s\n", factor.Factor, factor.Path, formatAssumed(factor.Value), factor.Unit, factor.Source)
		}
	}
	fmt.Fprintf(&b, "column\tquantity\tunit\tmarking\tscheme_a\tscheme_b\tdifference\n")
	for _, row := range cmp.Rows {
		fmt.Fprintf(&b, "value\t%s\t%s\t%s\t%s\t%s\t%s\n", row.Name, row.Unit, row.Marking, cell(row.APresent, row.A), cell(row.BPresent, row.B), cell(row.DiffPresent, row.Diff))
	}
	fmt.Fprintf(&b, "auxiliary\n")
	for _, row := range cmp.Auxiliary {
		fmt.Fprintf(&b, "auxiliary\t%s\t%s\t%s\t%s\t%s\t%s\n", row.Name, row.Unit, row.Marking, cell(row.APresent, row.A), cell(row.BPresent, row.B), cell(row.DiffPresent, row.Diff))
	}
	writeCompareAudit(&b, cmp)
	writeNotes(&b, append(append([]string{}, Caveats()...), cmp.Notes...))
	return b.String()
}

func writeIdentity(b *strings.Builder, result Result) {
	fmt.Fprintf(b, "model_id: %s\n", result.ModelID)
	fmt.Fprintf(b, "scientific_status: %s\n", result.ScientificStatus)
	fmt.Fprintf(b, "output_marking: %s\n", result.OutputMarking)
	fmt.Fprintf(b, "node_kind: %s\n", result.NodeKind)
	fmt.Fprintf(b, "beta_mapping: %s\n", core.NodeKindLTAN)
	writeSide(b, "scheme", result)
	writeSampleHeader(b, result.SamplesPerOrbit, result.RefinementSamples, result.SampleSpan, result.SampleFormula, result.SampleTimesSHA256, result.SamplePsiFirst, result.SamplePsiLast)
}

func writeSampleHeader(b *strings.Builder, samples, refinement int, span, formula, hash string, first, last float64) {
	fmt.Fprintf(b, "samples_per_orbit: %d\n", samples)
	fmt.Fprintf(b, "sample_span: %s\n", span)
	fmt.Fprintf(b, "shared_sample_times: psi\n")
	fmt.Fprintf(b, "sample_psi_formula: %s\n", formula)
	fmt.Fprintf(b, "sample_times_sha256: sha256:%s\n", hash)
	fmt.Fprintf(b, "sample_psi_first_rad: %s\n", cell(true, first))
	fmt.Fprintf(b, "sample_psi_last_rad: %s\n", cell(true, last))
	fmt.Fprintf(b, "refinement_samples: %d\n", refinement)
	fmt.Fprintf(b, "refinement_marking: %s\n", core.OutputMarkingSimulated)
}

func writeCompareAudit(b *strings.Builder, cmp Comparison) {
	fmt.Fprintf(b, "applicability\n")
	for _, line := range cmp.Domains {
		fmt.Fprintf(b, "domain\t%s\t%s\n", line.Model, line.Text)
	}
	fmt.Fprintf(b, "ledger\n")
	for _, row := range cmp.Ledger {
		fmt.Fprintf(b, "ledger\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", row.Name, row.Unit, row.Role, row.Sign, row.Owner, row.Marking, cell(row.APresent, row.A), cell(row.BPresent, row.B), cell(row.DiffPresent, row.Diff))
	}
	writeEclipseCompare(b, cmp)
	fmt.Fprintf(b, "refinement\n")
	for _, row := range cmp.A.Refinement {
		writeRefinement(b, "scheme_a", row)
	}
	for _, row := range cmp.B.Refinement {
		writeRefinement(b, "scheme_b", row)
	}
}

func writeEclipseCompare(b *strings.Builder, cmp Comparison) {
	fmt.Fprintf(b, "eclipse_energy\n")
	for _, row := range cmp.Eclipse {
		fmt.Fprintf(b, "eclipse_energy\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", row.Name, row.Unit, row.Role, row.Sign, row.Owner, row.Marking, cell(row.APresent, row.A), cell(row.BPresent, row.B), cell(row.DiffPresent, row.Diff))
	}
	fmt.Fprintf(b, "eclipse_verdict\tscheme_a\t%s\t%s\n", cmp.VerdictA, core.OutputMarkingSimulated)
	fmt.Fprintf(b, "eclipse_verdict\tscheme_b\t%s\t%s\n", cmp.VerdictB, core.OutputMarkingSimulated)
}

func writeAudit(b *strings.Builder, domains []DomainLine, terms []ledger.Term, eclipse battery.Balance, refinement []RefinementRow) {
	fmt.Fprintf(b, "applicability\n")
	for _, line := range domains {
		fmt.Fprintf(b, "domain\t%s\t%s\n", line.Model, line.Text)
	}
	fmt.Fprintf(b, "ledger\n")
	for _, row := range terms {
		fmt.Fprintf(b, "ledger\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", row.Name, row.Unit, row.Role, row.Sign, row.Owner, row.Marking, cell(row.Present, row.Value))
	}
	fmt.Fprintf(b, "eclipse_energy\n")
	for _, row := range eclipse.Terms {
		fmt.Fprintf(b, "eclipse_energy\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", row.Name, row.Unit, row.Role, row.Sign, row.Owner, row.Marking, cell(row.Present, row.Value))
	}
	fmt.Fprintf(b, "eclipse_verdict\t%s\t%s\n", eclipse.Verdict, core.OutputMarkingSimulated)
	fmt.Fprintf(b, "refinement\n")
	for _, row := range refinement {
		fmt.Fprintf(b, "refinement\t%s\t%s\t%d\t%d\t%s\t%s\t%s\n", row.Name, row.Unit, row.BaseSamples, row.FineSamples, cell(row.BasePresent, row.Base), cell(row.FinePresent, row.Fine), cell(row.DeltaPresent, row.AbsDelta))
	}
}

func writeRefinement(b *strings.Builder, side string, row RefinementRow) {
	fmt.Fprintf(b, "refinement\t%s\t%s\t%s\t%d\t%d\t%s\t%s\t%s\n", row.Name, row.Unit, side, row.BaseSamples, row.FineSamples, cell(row.BasePresent, row.Base), cell(row.FinePresent, row.Fine), cell(row.DeltaPresent, row.AbsDelta))
}

func writeSide(b *strings.Builder, name string, result Result) {
	fmt.Fprintf(b, "%s.id: %s\n", name, result.SchemeID)
	fmt.Fprintf(b, "%s.frozen_identity: sha256:%s\n", name, result.FrozenIdentity)
	fmt.Fprintf(b, "%s.source_sha256: sha256:%s\n", name, result.SourceSHA256)
}

func writeNotes(b *strings.Builder, notes []string) {
	for _, note := range notes {
		fmt.Fprintf(b, "note: %s\n", note)
	}
}

func cell(present bool, value float64) string {
	if !present {
		return "missing"
	}
	return strconv.FormatFloat(value, 'f', 6, 64)
}
