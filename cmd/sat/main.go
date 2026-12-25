// Command sat 运行两个冻结方案的差值，或导出 glTF。
//
// 打印出来的光照、地影、功率裕度和温度包络是 simulated，科学状态是 unverified。
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/leopold1989/indigit-sat/internal/adapters/atomicfile"
	"github.com/leopold1989/indigit-sat/internal/adapters/gltf"
	"github.com/leopold1989/indigit-sat/internal/adapters/schemejson"
	"github.com/leopold1989/indigit-sat/internal/application"
	"github.com/leopold1989/indigit-sat/internal/core"
)

func main() {
	os.Exit(Execute(os.Args[1:], os.Stdout, os.Stderr))
}

// Execute 是命令入口。失败时不往 stdout 写结果。
func Execute(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	switch args[0] {
	case "compare":
		return cmdCompare(args[1:], stdout, stderr)
	case "compare-report":
		return cmdCompareReport(args[1:], stdout, stderr)
	case "sweep":
		return cmdSweep(args[1:], stdout, stderr)
	case "sweep-grid":
		return cmdSweepGrid(args[1:], stdout, stderr)
	case "batch-compare":
		return cmdBatchCompare(args[1:], stdout, stderr)
	case "doctor":
		return cmdDoctor(args[1:], stdout, stderr)
	case "trade-pack":
		return cmdTradePack(args[1:], stdout, stderr)
	case "diff-pack":
		return cmdDiffPack(args[1:], stdout, stderr)
	case "diff-scheme":
		return cmdDiffScheme(args[1:], stdout, stderr)
	case "verify-pack":
		return cmdVerifyPack(args[1:], stdout, stderr)
	case "show-pack":
		return cmdShowPack(args[1:], stdout, stderr)
	case "validate":
		return cmdValidate(args[1:], stdout, stderr)
	case "init-scheme":
		return cmdInitScheme(args[1:], stdout, stderr)
	case "init-pack":
		return cmdInitPack(args[1:], stdout, stderr)
	case "show-scheme":
		return cmdShowScheme(args[1:], stdout, stderr)
	case "list-presets":
		return cmdListPresets(args[1:], stdout, stderr)
	case "list-packs":
		return cmdListPacks(args[1:], stdout, stderr)
	case "pack-diff":
		return cmdPackDiff(args[1:], stdout, stderr)
	case "compare-factor":
		return cmdFactor(args[1:], stdout, stderr)
	case "run":
		return cmdRun(args[1:], stdout, stderr)
	case "access":
		return cmdAccess(args[1:], stdout, stderr)
	case "export-gltf":
		return cmdExport(args[1:], stdout, stderr)
	case "reference-eclipse":
		return cmdReferenceEclipse(args[1:], stdout, stderr)
	case "launch-constraint":
		return cmdLaunchConstraint(args[1:], stdout, stderr)
	case "coverage":
		return cmdCoverage(args[1:], stdout, stderr)
	case "isl":
		return cmdISL(args[1:], stdout, stderr)
	case "validation-record":
		return cmdValidationRecord(args[1:], stdout, stderr)
	case "cases":
		return cmdCases(args[1:], stdout, stderr)
	case "apply-case":
		return cmdApplyCase(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		usage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "未知命令: %s\n", args[0])
		usage(stderr)
		return 2
	}
}

func usage(w io.Writer) {
	fmt.Fprintf(w, `用法:
  sat compare (--a 方案A.json | --a-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) (--b 方案B.json | --b-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--out 对照.txt]
  sat compare-report (--a 方案A.json | --a-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) (--b 方案B.json | --b-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--format md|markdown|json] [--sweep 扫频.json ...] [--out 报告]
  sat sweep (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --param altitude_m|ltan_hours|battery_capacity_j|array_cell_efficiency|sunlit_load_w|eclipse_load_w --from 起点 --to 终点 --step 步长 [--format markdown|json|csv] [--out 报告]
  sat sweep-grid (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --x-param 参数 --x-min 值 --x-max 值 --x-steps 整数 --y-param 参数 --y-min 值 --y-max 值 --y-steps 整数 [--format markdown|json|csv] [--out 报告]
  sat batch-compare (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [(--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) ...] [--format markdown|json|csv] [--out 报告]
  sat doctor [--root 目录] [--dist 目录] [--pack 目录] [--format md|json] [--out 报告]
  sat trade-pack (--spec 清单.json | --preset default-sso|6u-sso) --out-dir 输出目录 [--root 基准目录]
  sat diff-pack --base 资料包目录 --head 资料包目录 [--format md|json] [--out 报告]
  sat diff-scheme (--base 方案A.json | --base-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) (--head 方案B.json | --head-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--format markdown|json] [--out 报告]
  sat verify-pack --dir 资料包目录 [--format text|json] [--out 报告]
  sat show-pack --dir 资料包目录 [--format text|markdown|json] [--out 报告]
  sat validate (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--format text|json] [--out 报告]
  sat init-scheme --out 方案.json [--from scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am] [--id 编号] [--name 名称] [--force]
  sat init-pack --out 规范.json [--from default-sso|6u-sso] [--force]
  sat show-scheme (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--format markdown|json] [--out 报告]
  sat list-presets [--format text|markdown|json] [--out 报告]
  sat list-packs [--format text|markdown|md|json] [--out 报告]
  sat pack-diff --a 资料包目录 --b 资料包目录 [--format text|markdown|md|json] [--out 报告]
  sat compare-factor (--base 方案.json | --base-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) (--other 方案.json | --other-preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --factor altitude|ltan|attitude|array_pointing|battery_capacity|battery_usable_fraction|battery_charge_discharge_efficiency|radiator_area|radiator_emissivity|radiator_solar_absorptance|array_area|array_cell_efficiency|array_efficiency_temperature_coeff|array_packing_factor|iam|eol|line_loss|design_margin|body_radiator_conductance|array_body_conductance|array_solar_absorptance|array_substrate_solar_absorptance|array_ir_emissivity|body_solar_absorptance|body_ir_emissivity|eclipse_load|sunlit_load|solar_declination|albedo|earth_ir [--out 对照.txt]
  sat run (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--out 运行.txt]
  sat cases
  sat apply-case --case hottest|coldest|unpowered (--base 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--out 工况.txt]
  sat access (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --access 访问.json [--out 访问.json]
  sat export-gltf (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --out 方案.gltf
  sat reference-eclipse (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --reference 地影参考.json [--out 参考.txt]
  sat launch-constraint (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [--out 约束.txt]
  sat coverage (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --access 访问.json [(--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) --access 访问.json ...] [--out 覆盖.txt]
  sat isl (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [(--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am)] [--out 视线.txt]
  sat validation-record (--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) [(--scheme 方案.json | --preset scheme-a|scheme-b|scheme-6u-dd|scheme-6u-am) ...] [--out 清单.txt]

差值是未验证估算。计算量标记为 simulated。节点地方时是升交点地方时 LTAN。
同时改变高度和 LTAN 的对照是方案差值。compare-factor 只改一项授权参数：高度、升交点地方时 LTAN、姿态模式、帆板指向、蓄电池能量容量、蓄电池可用比例、蓄电池充放电效率、第一块散热面的宽度、第一块散热面的红外发射率、第一块散热面的太阳吸收率、各翼共同的帆板宽度、各翼共同的电池效率、各翼共同的效率温度系数、各翼共同的装填因子、可选入射角修正系数、可选寿命末期退化分数、可选线损分数、可选设计裕度分数、可选本体到散热面导热、可选帆板到本体导热、各翼共同的帆板太阳吸收率、各翼共同的基板太阳吸收率、各翼共同的帆板红外发射率、六个本体面共同的太阳吸收率、六个本体面共同的红外发射率、地影区间负载、日照区间负载、太阳赤纬，或假定地球反照率。默认温度是两个稳态节点。帆板节点拥有帆板平面，本体节点拥有暴露本体面和散热面。默认这两个节点不交换热量：可选帆板到本体导热为 0 或 JSON 缺省时没有这条路径，也不算视角系数，所以节点之间的辐射交换不写入。遮挡本体面不计入。帆板只用已有的一面平面面积。这不是多层隔热网络，也不是视角系数库，也不是飞行预测，也不是 Thermal Desktop。可选本体到散热面导热 body_radiator_conductance_w_per_k 单位 W/K，来源 assumed，范围 [0, 20]，默认 0。0 不写入 JSON，也不进入冻结身份。正数把散热面拆成第三个稳态节点 radiator_node。耦合是 Q = G (T_body - T_radiator)，单位 W。没有视角系数，也没有辐射导体。这一项为 0 时帆板节点仍不交换热量。示例 1 W/K 是假定圆整值。Selvadurai 等 2022 表 6 把散热器到结构写成 1.5 W/K，作者把它归到航天器热控手册的螺栓界面表，不是本方案的测量，也不写入求解器。1.5 W/K 在方案 A 上已经超过 1 K，所以 1 不是为了跨过门槛而故意加大的陡峭假设。这不是一般热网络，也不是光线追踪辐射交换。Totani 等 2014 只作为先做双节点再做多节点的流程参考，不是已接受的科学输入。可选帆板到本体导热 array_body_conductance_w_per_k 单位 W/K，来源 assumed，范围 [0, 20]，默认 0。0 不写入 JSON，也不进入冻结身份。0 时帆板节点仍不交换热量，本体到散热面的路径与原先相同。正数按 Q = G (T_array - T_body) 耦合，没有视角系数，也没有辐射导体。两条导热都为正时解三个节点。只有这一项为正时，散热面仍留在本体节点。示例 0.04 W/K 是偏陡的假定 what-if。Fernández-Soler 等 2023 把展开帆板铰链每处写成 0.0021 W/K，三处并列是 0.0063 W/K。0.0063 W/K 在方案 A 上四端都不到 1 K。同一文估计的导热索是展开帆板 0.2 W/K。0.2 W/K 在方案 A 上已经超过 5 K，所以 0.04 不是把示例抬到这条导热索。0.03 W/K 的本体高值差不到 1 K，所以 0.04 是四端都跨过 1 K 的最小 0.01 步。这些数不写入求解器。方案 B 上同一 0.04 会让原本缺失的帆板低值出现一个很冷的数，那是不确定度大的外推，不是可靠的冷况预测，所以不改用方案 B，也不加大示例。效率温度系数仍不写回直射残差；导热为正时，它读取的是该样本上耦合后的帆板节点温度，不是孤立帆板温度。这不是新的热电迭代，也不是 DET。这不是一般热网络，也不是 Thermal Desktop。方案还可以发表 assumptions.conductance_network，节点只允许 array、body，以及已经有散热面时的 radiator。缺省或全部为 0 时不进入冻结身份，也不改变上面的路径。正的帆板到散热面导热才由 Go 解这个网络。这不是第三十一个授权因素，也不是任意 N 节点网络。合成后的 bus_load_w 只加在本体节点上。帆板红外发射率无量纲，来源 assumed，范围 [0, 1]，默认两翼都是 0.85。本体面太阳吸收率无量纲，来源 assumed，范围 [0, 1]，默认六个面都是 0.5。本体面红外发射率无量纲，来源 assumed，范围 [0, 1]，默认六个面都是 0.8。这三个因素只改各自的共享光学值。温度包络要出现至少 1 K 的差才发表；帆板和本体的红外发射率要求两端都达到。它们不进入帆板发电。可用比例无量纲，来源 assumed，范围 (0, 1]，默认 0.8。它已经把假定容量读成一次地影的可用能量，只改 assumptions.battery.usable_fraction.value，并保持能量容量和充放电效率。它不进入瓦特账，也不进入温度包络。它不是充放电效率，也不是电池 I-V 库，也不是多圈荷电状态。充放电效率无量纲，来源 assumed，范围 (0, 1]，默认 1。现有单圈地影账只有可用能量这一处可以乘入它，所以充电与放电合成一个因素。它只改 assumptions.battery.charge_discharge_efficiency.value，并保持能量容量和可用比例。它不进入瓦特账，也不进入温度包络。发表要求可用能量和地影能量余量的绝对差都至少 1 J。面积是该宽度乘以保持不变的高度。红外发射率同时用于该散热面的热辐射和地球红外吸收。太阳吸收率只缩放该散热面的太阳直射吸收和反照吸收，不进入帆板发电或地影焦耳。电池效率无量纲，来源 assumed，两翼必须相同，进入帆板发电，直射残差的电池区含 (1-cell_efficiency)；装填因子、太阳吸收率、基板太阳吸收率、宽度、高度和帆板指向保持不变。它不是温度相关效率，也不是电池曲线库。效率温度系数单位 1/K，来源 assumed，范围 [-0.006, 0]，默认 0。0 是常效率，不读取温度。非零时发电使用 η = cell_efficiency × (1 + coeff × (T_array − 300 K))。这条线性关系是靠近 300 K 的一阶形式，不是飞行预测。T_array 是常效率残差下该样本的帆板节点温度，不是本体温度。300 K 和示例系数 -0.005 都是假定圆整值，不是数据表，也不是已接受的科学输入。-0.005 是偏陡的假定灵敏度，不是百分之 30 这一类电池的估计。修正不写回直射残差，也不再解温度。离 300 K 大约 60 K 的结果只是线性外推，不确定度大，不是可靠的冷况增益。这不是电池 I-V 库，也不是 DET 电压模型。Gomez-San-Juan 等 IEEE TAES 2020 只作为流程边界。入射角修正系数 iam_b0 无量纲，来源 assumed，范围 [0, 5]，默认 0。0 不写入 JSON，也不进入冻结身份。非零时在已有入射余弦之外再乘 1 - iam_b0 * (1/cos - 1)，式子为负时取 0。它不替换余弦。同一修正写进帆板直射热残差，帆板温度可以跟着变。反照、地球红外、本体面和散热面不乘它。线损仍不写回残差。效率温度系数的公式和范围不改。示例系数是假定圆整值，不是盖板测量，也不是讲义百分数。正入射时修正为 1。NASA MSFC 立方星电源讲义只说明入射角在损耗栈里的位置；本因素不是寿命末期，也不是设计裕度。寿命末期退化分数 eol_degradation 无量纲，来源 assumed，范围 [0, 1)，默认 0。0 不写入 JSON，也不进入冻结身份。非零时有效电池效率等于 cell_efficiency 乘 (1 − eol_degradation)。发电和帆板直射残差的电池区使用同一有效效率，帆板温度可以跟着变。基板区、反照、地球红外、本体面和散热面不乘它。它排在入射角之后、线损之前。效率温度系数的公式和范围不改，修正仍不写回残差。线损仍不写回残差。示例 0.03 是假定圆整值，不是讲义百分数。讲义算例的剩余 93 百分对应少 7 百分，在方案 A 上高于 1 W，所以 0.03 不是故意加大的陡峭假设。NASA MSFC 立方星电源讲义只说明寿命末期在损耗栈里的位置；本因素不是入射角，不是线损那一组，也不是设计裕度。线损分数 line_loss_fraction 无量纲，来源 assumed，范围 [0, 1)，默认 0。0 不写入 JSON，也不进入冻结身份。非零时送到母线的电功率再乘 (1 − line_loss_fraction)。它不写回直射热残差，也不改温度包络。示例 0.05 是假定圆整值，不是讲义百分数。NASA MSFC 立方星电源讲义只说明线损在损耗栈里的位置；本因素不是入射角，不是寿命末期，也不是设计裕度。设计裕度分数 design_margin_fraction 无量纲，来源 assumed，范围 [0, 1)，默认 0。0 不写入 JSON，也不进入冻结身份。非零时，线损已经缩放过的电功率再乘 (1 − design_margin_fraction)。它是规划降额，不写回直射热残差，也不改温度包络。示例 0.03 是假定圆整值，不是讲义百分数。讲义量级的裕度在方案 A 上高于 1 W，所以 0.03 不是故意加大的陡峭假设。NASA MSFC 立方星电源讲义只说明设计裕度在损耗栈最后；本因素不是入射角，不是寿命末期，也不是线损那一组，也不改面积或负载。装填因子无量纲，来源 assumed，范围 (0, 1]，两翼必须相同，进入帆板发电，并按电池区 F_p 与基板区 (1-F_p) 拆分直射热残差；电池效率、太阳吸收率、基板太阳吸收率、宽度、高度和帆板指向保持不变。它不是遮挡模型，也不是电池曲线库。帆板太阳吸收率无量纲，来源 assumed，默认两翼都是 0.92，两翼必须相同。它是直射残差里电池区的 α_sc，也仍缩放未拆分的整面反照，不进入帆板发电；电池效率、装填因子、基板太阳吸收率、红外发射率、宽度、高度和帆板指向保持不变。它不是视角系数，也不是多节点热网络。基板太阳吸收率 substrate_solar_absorptance 无量纲，来源 assumed，范围 (0, 1]，默认两翼都是 0.4，两翼必须相同。直射残差按电池区 solar_absorptance*(1-cell_efficiency)*packing_factor 与基板区 substrate_solar_absorptance*(1-packing_factor) 拆分，不再把负残差记 0。反照不拆分。发电不乘太阳吸收率，所以残差不是功率账瓦特的补数。它不进入帆板发电；电池效率、装填因子、太阳吸收率、红外发射率、宽度、高度和帆板指向保持不变。温度包络两端都要出现至少 1 K 的差才发表；瓦特量若同时移动，绝对差也至少 1 W。它不是视角系数，也不是夹胶因子，也不是温度相关效率，也不是多节点热网络。文献只告知残差写法，不是已接受的科学输入。电热残差仍使用合成后的轨道平均 bus_load_w，不把发电余量当作热输入。轨道平均 bus_load_w 由日照负载与地影负载按已发表的日照分数合成。地影焦耳仍只使用地影区间负载。太阳赤纬单位 rad，来源 assumed，只改 assumptions.solar_declination_rad.value。它进入已有的 LTAN β 公式，不是精密星历，不是带日期的季节模型，也不引入历元。
sat cases 列出命名工况。sat apply-case 把其中一份套到它声明的初态上。--base 与 --preset 严格互斥且二选一必填。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --base 输出与原先逐字节一致。同时传入或都未传入 --base/--preset、未知 --preset 或多余位置参数返回 2。工况只组合已经授权的因素，并写出每一项的假定值。difference_class 是 named_case，不是单因素结论。最热和最冷的初态是方案 A，因为当前圆柱本影里方案 A 的地影时长为 0，这两份工况不靠改高度或 LTAN 制造地影。整轨断电的初态是方案 B，只把日照负载和地影负载设为 0 W；没有授权因素可以关掉帆板发电。输出标记仍是 simulated，科学状态仍是 unverified。SAT-REQ-007 仍是 not_satisfied，Stage F 仍是 not_met。
命令行会打印能量/功率账本，并在账本旁打印地影焦耳收支。这些焦耳数不加入 power_margin_w。glTF 只是参数方案的显示副本。
sat access 发表一次成像访问的采样序列。--scheme 与 --preset 严格互斥且二选一必填。--access 仍然必填。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --scheme 输出与原先逐字节一致。同时传入或都未传入 --scheme/--preset、未知 --preset、缺少 --access 或多余位置参数返回 2。访问夹具绑定 scheme_id；6U 预设配方案 A 或方案 B 的访问夹具时，与对应磁盘 JSON 一样拒绝。本体姿态和相机万向架分开。目标、万向架限度和机动时长是 assumed。样本发电和样本功率裕度是 simulated，不是轨道平均账本。
sat reference-eclipse 只打印一份可选的地影参考对照。--scheme 与 --preset 严格互斥且二选一必填。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --scheme 输出与原先逐字节一致。同时传入或都未传入 --scheme/--preset、未知 --preset、缺少 --reference 或多余位置参数返回 2。权威地影时长仍是已发表的圆柱本影。参考时长单独标记，不写回光照、地影或能量账。不运行这条命令时，对照、因素、工况和冻结身份与以前相同。这不是阶段 F，也不是飞行预测。
sat launch-constraint 只打印方案里已经写下的发射约束，以及入轨假定相对方案轨道高度和升交点地方时 LTAN 的一致性结论。--scheme 与 --preset 严格互斥且二选一必填。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --scheme 输出与原先逐字节一致。同时传入或都未传入 --scheme/--preset、未知 --preset 或多余位置参数返回 2。高度和 LTAN 仍是方案输入，不因入轨约束改写。质量、包络和入轨假定不进入能量账，也不是授权的单因素。JSON 缺省没有 launch 时，方案 A 的冻结身份不变。没有这一字段的方案会被拒绝，不写出半成品。输出标记 simulated，科学状态 unverified。这不是火箭飞行，也不是运载选型。
sat coverage 读取至少两份已经写下的成像访问。--scheme 与 --preset 均可重复且可混用。方案来源按它们在命令行中出现的先后顺序排列，第 n 个来源配第 n 个 --access。至少两份来源，来源数必须等于 --access 数。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --scheme 输出与原先逐字节一致。沿轨角和跨轨角必须相同，这才是同一个假定区域。它用现有的 sat access 发表序列，只抄 geometry_reachable、光照结论，以及方案里的高度和升交点地方时 LTAN。重访间隔在访问夹具里没有发表时写成 missing，不从轨道周期、TLE 或公开星历目录推导。访问夹具绑定 scheme_id；6U 预设配方案 A 或方案 B 的访问夹具时，与对应磁盘 JSON 一样拒绝。同一份覆盖报告里方案不能重复。未知 --preset、来源不足两份、来源数与 --access 数不一致、缺少 --access 或多余位置参数返回 2，且不创建或改写 --out。高度和 LTAN 仍是方案输入。覆盖不进入能量账，也不是授权因素。输出标记 simulated，科学状态 unverified。SAT-REQ-007 仍是 not_satisfied，Stage F 仍是 not_met。这不是星座运行台，也不是星历预报，也不是星间链路。
sat isl 读取两份或三份已经写下的方案设计轨道。--scheme 与 --preset 均可重复且可混用。方案来源按它们在命令行中出现的先后顺序排列。来源数必须是两份或三份。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --scheme 输出与原先逐字节一致。它只使用轨道高度、升交点地方时 LTAN，以及方案里已经写下的地球半径和太阳赤纬。地球半径和太阳赤纬必须相同。样本是各轨道的 ψ = 0，也就是已有定义里的轨道正午，来源 assumed，因为方案没有沿轨相位，也没有历元。距离单位 m。地球遮挡沿用球地球射线上的相交。不读取 TLE 或公开星历目录，不预报下一次建链。同一份星间视线报告里方案不能重复。未知 --preset、来源不足两份、来源超过三份或多余位置参数返回 2，且不创建或改写 --out。高度和 LTAN 仍是方案输入。视线不进入能量账，也不是授权因素。输出标记 simulated，科学状态 unverified。SAT-REQ-007 仍是 not_satisfied，Stage F 仍是 not_met。这不是星座运行台，也不是路由或调度。
sat compare 读取两份方案并打印方案差值。每一侧 --a 与 --a-preset、--b 与 --b-preset 严格互斥且二选一必填。--a-preset 与 --b-preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --a-preset 与 --b-preset 时，既有 --a / --b 输出与原先逐字节一致。任一侧同时传入或都未传入路径与预设、未知预设或多余位置参数返回 2。输出标记 simulated，科学状态 unverified。SAT-REQ-007 仍是 not_satisfied，Stage F 仍是 not_met。这不是科学验收。
sat compare-factor 从两份方案派生单因素对照。每一侧 --base 与 --base-preset、--other 与 --other-preset 严格互斥且二选一必填。--base-preset 与 --other-preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --base-preset 与 --other-preset 时，既有 --base / --other 输出与原先逐字节一致。任一侧同时传入或都未传入路径与预设、未知预设、缺少 --factor 或多余位置参数返回 2。单因素对照不满足单一因素约束或文件错误返回 1。失败时不写出 --out。输出标记 simulated，科学状态 unverified。SAT-REQ-007 仍是 not_satisfied，Stage F 仍是 not_met。这不是科学验收。
sat compare-report 读取两份方案，走与 compare 相同的权威对照路径，写出可存档的中文 Markdown 或 JSON 报告。每一侧 --a 与 --a-preset、--b 与 --b-preset 严格互斥且二选一必填。--a-preset 与 --b-preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --a-preset 与 --b-preset 时，既有 --a / --b 输出与原先逐字节一致。默认格式是 md。markdown 与 md 写出同一份 Markdown。数值只抄已经发表的对照，不另算。缺值保持 missing。差值为 0 写成不变。方向只由已发表差值的符号决定。可选、可重复的 --sweep 读取 sat sweep --format json 已经写出的扫频报告，按传入顺序附到同一份简报；不重算扫频数值，不排名，不涂通过或失败。不传 --sweep 时输出与原先逐字节一致。任一侧同时传入或都未传入路径与预设、未知预设、非法 --format 或多余位置参数返回 2。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。
sat sweep 读取一份方案，沿 altitude_m、ltan_hours、battery_capacity_j、array_cell_efficiency、sunlit_load_w 或 eclipse_load_w 做一维扫频。--scheme 与 --preset 严格互斥且二选一必填。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --scheme 输出与原先逐字节一致。battery_capacity_j 改 assumptions.battery.energy_capacity_j，单位 J。array_cell_efficiency 同步改各翼共同的 cell_efficiency。每个采样点克隆方案并只改这一项，再走现有 Run。默认格式是 markdown。CSV 用 --format csv，每一行都带 output_marking、scientific_status、sat_req_007 和 stage_f。点数上限 50。缺值保持 missing。同时传入或都未传入 --scheme/--preset、未知 --preset、非法 --format 或多余位置参数返回 2。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。
sat sweep-grid 读取一份方案，在两个不同的已授权扫频参数上做二维网格。--scheme 与 --preset 严格互斥且二选一必填。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --scheme 输出与原先逐字节一致。每轴用 min、max 和 steps。两轴参数必须不同，且都在 altitude_m、ltan_hours、battery_capacity_j、array_cell_efficiency、sunlit_load_w、eclipse_load_w 之内。每轴步数必须在 2 到 11 之间，总网格点数不超过 64。每个网格点克隆方案并只改两轴参数，再走现有 Run。默认格式是 markdown。CSV 用 --format csv，每一行是一个 (x, y) 网格点，并带 output_marking、scientific_status、sat_req_007 和 stage_f。缺值保持 missing。同时传入或都未传入 --scheme/--preset、未知 --preset、非法 --format、参数非法或多余位置参数返回 2。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。
sat batch-compare 读取至少两份已经写下的冻结方案，按 --scheme 与 --preset 在命令行中出现的先后顺序逐份走现有 Run，写出中立工程权衡表。--scheme 与 --preset 均可重复且可混用。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --scheme 输出与原先逐字节一致。默认格式是 markdown。CSV 用 --format csv，每一行都带 output_marking、scientific_status、sat_req_007 和 stage_f。方案数上限 20。缺值保持 missing。不排名，不写推荐方案，也不另作判定。总数不足 2 份、超过 20 份、未知 --preset、非法 --format 或多余位置参数返回 2。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。
sat doctor 对 --root 指向的仓库根做只读自检。默认根目录是当前目录。默认格式是 md。它核对 Go 运行时、四份预设方案与方案 A/B 冻结身份、三十项授权因素、工作台关键夹具，以及 batch-compare.json、sweep-altitude.json、sweep-ltan.json、sweep-grid-altitude-ltan.json 与当前 Go 计算结果的逐字节一致性。可选 --dist 只读核验离线静态演示包的入口、资源目录、体积预算与关键夹具逐字节一致性。可选 --pack 只读核验离线权衡资料包的目录与清单、产物数与 SHA-256 完整性，以及诚实边界。不传 --dist 且不传 --pack 时输出与原先逐字节一致。不改仓库文件，也不改演示包或资料包目录。全部通过返回 0；任一检查项失败仍先打印完整报告，再返回非 0。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。
sat trade-pack 读取一份声明式 JSON 清单或内置资料包预设，按清单复用现有对照报告、多方案权衡、一维扫频、可选二维网格、可选方案摘要和可选方案参数差异，写出可归档的工程资料包。--spec 与 --preset 严格互斥且二选一必填。--preset 只接受 default-sso 或 6u-sso，从嵌入清单与 configs/schemes 同源嵌入方案加载，不依赖当前工作目录，也不读取磁盘上的清单或方案文件。--spec 指向清单，--out-dir 指向输出目录。不传 --preset 时，既有纯文件路径 --spec 输出与原先逐字节一致。清单里的方案引用可以是相对清单或 --root 的路径、绝对路径，或 preset:scheme-a、preset:scheme-b、preset:scheme-6u-dd、preset:scheme-6u-am，且可在同一份规范里混用。preset: 引用从嵌入预设加载，不依赖当前工作目录。方案相对路径默认相对清单所在目录解析；传入 --root 时相对该基准目录解析。--preset 不能与 --root 同时使用。清单至少包含 compare、batch_compare、sweeps、sweep_grids、scheme_summaries 或 scheme_diffs 之一。未写 sweep_grids、scheme_summaries 与 scheme_diffs 时产物与原先逐字节一致。成功时先在内存中算完全部产物，再创建输出目录并写出 compare.md、compare.json、batch-compare.md、batch-compare.json、batch-compare.csv、sweep-<id>.md、sweep-<id>.json、sweep-<id>.csv、sweep-grid-<id>.md、sweep-grid-<id>.json、sweep-grid-<id>.csv、scheme-summary-<id>.md、scheme-summary-<id>.json、scheme-diff-<id>.md、scheme-diff-<id>.json，以及总索引 README.md 与 manifest.json。同时传入或都未传入 --spec/--preset、未知 --preset、--preset 与 --root 同传、缺少 --out-dir、多余位置参数或非法 preset: 引用返回 2。失败时返回非 0，不留下半成品，也不改源方案文件。输出写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。
sat diff-pack 只读对比两份已经写出的离线权衡资料包。--base 与 --head 必填。默认格式是 md。JSON 用 --format json。--out 写出文件，stdout 仍打印同一份报告。它严格读取两侧 manifest.json，核对清单相对路径与磁盘字节及 SHA-256，再按方案编号和相对路径列出 unchanged、changed、added 或 removed。不改 --base 或 --head 目录内的任何文件。失败时返回非 0，不写出 --out，也不产出半份报告。报告只记录逻辑身份、清单元信息与相对路径，不含时间戳、主机名或绝对磁盘路径。它只反映离线仿真资料包的字节与清单差异。输出写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。
sat diff-scheme 只读对比两份方案 JSON 的全部参数字段。每一侧 --base 与 --base-preset、--head 与 --head-preset 严格互斥且二选一必填。--base-preset 与 --head-preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。默认格式是 markdown。JSON 用 --format json。--out 写出文件，stdout 仍打印同一份报告。它复用既有方案解析、core.Validate、core.Identity 与源字节 SHA-256，不跑物理求解，不改写源文件。报告列出两侧路径标签（预设写成 preset:scheme-a）、scheme_id、源 SHA-256、冻结身份、是否完全一致、变更条目数，以及按字典序排列的 path / base / head。不作主观排名或优劣评判。任一侧同时传入或都未传入路径与预设、未知预设、非法 --format 或多余位置参数返回 2。文件不存在、JSON 解析失败或方案校验不通过返回 1，失败时不写出 --out。无论有无差异，正常对比返回 0。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。
sat verify-pack 只读核验一份已经写出的离线权衡资料包。--dir 必填。默认格式是 text。JSON 用 --format json。--out 写出文件，stdout 仍打印同一份报告。它严格读取 manifest.json，拒绝未知字段，核对清单相对路径、磁盘字节与 SHA-256，扫描未登记的多余文件，并核验 manifest 与 JSON 产物仍保留 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。不改 --dir 目录内的任何文件。--out 不能指向被核验资料包目录内部。全部通过返回 0；任一检查项失败仍先打印完整报告并写出 --out，再返回非 0。参数错误或目录、清单无法读取时把中文错误写到 stderr 并返回非 0，且不创建或改写 --out。报告不含时间戳或绝对磁盘路径。这不是科学验收。
sat show-pack 只读展示一份已经写出的离线权衡资料包的静态清单摘要与产物索引。--dir 必填。默认格式是 text。Markdown 用 --format markdown。JSON 用 --format json。--out 写出文件，stdout 仍打印同一份报告。它严格读取 manifest.json，拒绝未知字段、畸形 JSON、绝对路径、路径穿越与空字段，汇总资料包名称、spec_sha256、产物数量、总字节数、按 kind 排序的分组计数、方案冻结身份与相对路径索引。文本与 Markdown 只展示 SHA-256 前缀，JSON 保留完整 SHA-256。不核验磁盘哈希，不改 --dir 目录内的任何文件。缺少 --dir、非法 --format 或多余位置参数返回 2。目录、清单读取、解析或校验失败返回 1，失败时不写出 --out。正常返回 0。报告写明本命令仅展示静态清单摘要，完整性与磁盘哈希校验请运行 sat verify-pack，以及 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。
sat validate 只读校验一份方案 JSON。--scheme 与 --preset 严格互斥且二选一必填。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --scheme 输出与原先逐字节一致。默认格式是 text。JSON 用 --format json。--out 写出文件，stdout 仍打印同一份报告。它复用既有方案解析、core.Validate 与规范冻结身份，不执行完整仿真，不改源文件。校验通过时打印方案 ID、名称、轨道高度、升交点地方时 LTAN、母线负载与帆板/电池关键输入摘要，以及源 JSON SHA-256 和冻结身份。解析或字段不合法时仍把完整诊断写到 stdout 并返回 1。参数错误或文件无法读取时，默认 text 把中文错误写到 stderr 并返回 2；--format json 仍先写出完整 JSON 报告，再返回非 0。同时传入或都未传入 --scheme/--preset、未知 --preset、非法 --format 或多余位置参数返回 2。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。校验通过只代表输入格式与工程约束成立，不是科学验收。
sat init-scheme 从仓库四套预设克隆一份干净的方案 JSON。--out 必填。默认 --from scheme-a。--from 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，也接受不带 scheme- 前缀的 a、b、6u-dd、6u-am。--id 与 --name 若提供则只替换这两项，其余参数与结构保持预设原文。写出前经 schemejson.Decode 与 core.Validate 校验。目标已存在且未传 --force 时拒绝覆盖，不改原文件。成功时在 stdout 打印模板来源、方案 ID、名称、source_sha256、frozen_identity 和诚实边界。输出不含时间戳、主机名或绝对磁盘路径。生成文件仍标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这不是科学验收。
sat init-pack 从内置资料包预设写出可跨目录运行的规范 JSON。--out 必填。默认 --from default-sso。--from 只接受 default-sso 或 6u-sso。写出时把仓内相对方案路径改成 preset:scheme-a、preset:scheme-b、preset:scheme-6u-dd 或 preset:scheme-6u-am，因此生成文件可在 /tmp 等仓外目录直接配合 sat trade-pack --spec 运行。目标已存在且未传 --force 时拒绝覆盖，不改原文件。目标是目录、缺少 --out、非法 --from 或多余位置参数返回 2。成功时在 stdout 打印模板来源、标题、source_sha256 和诚实边界。输出不含时间戳、主机名或绝对磁盘路径。生成文件仍标记 simulated，科学状态 unverified。SAT-REQ-007: not_satisfied。Stage F: not_met。这不是科学验收。
sat show-scheme 只读展示一份方案的静态输入参数与冻结身份卡。--scheme 与 --preset 严格互斥且二选一必填。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am。默认格式是 markdown。JSON 用 --format json。--out 写出文件，stdout 仍打印同一份报告。它复用既有方案解析、core.Validate、core.Identity 与源字节 SHA-256，不跑物理求解，不改写任何文件。报告按轨道、能源、热控、载荷/成像、姿态、结构/几何分组列出关键参数，并写明仅展示静态方案输入参数、未运行仿真求解、simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。同时传入或都未传入 --scheme/--preset、未知 --preset、非法 --format 或多余位置参数返回 2。文件不存在或方案校验不通过返回 1，失败时不写出 --out。正常返回 0。这不是科学验收。
sat list-presets 只读列出仓库四套内置预设的索引与冻结身份。默认格式是 text。Markdown 用 --format markdown。JSON 用 --format json。--out 写出文件，stdout 仍打印同一份报告。它按固定顺序遍历嵌入的 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，复用既有方案解析、core.Validate、core.Identity 与源字节 SHA-256，不跑物理求解，不改写任何文件。每条记录列出 preset_id、scheme_id、名称、轨道高度、升交点地方时 LTAN、总质量（未发表时为 missing）、源 SHA-256 与冻结身份。非法 --format 或多余位置参数返回 2。失败时不写出 --out。正常返回 0。报告写明仅展示内置静态预设方案元数据与冻结身份、未运行仿真求解、simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。
sat list-packs 只读列出仓库两套内置权衡资料包模板的结构摘要与 SHA-256 身份。默认格式是 text。Markdown 用 --format markdown 或 --format md。JSON 用 --format json。--out 写出文件，stdout 仍打印同一份报告。它按固定顺序遍历嵌入的 default-sso 与 6u-sso，复用 GenerateInitTradePack 同源逻辑，使 init_spec_sha256 与 sat init-pack 实测 source_sha256 严格一致。每条记录列出 id、title、source_sha256、init_spec_sha256、compare_a、compare_b、batch_count、sweep_count、sweep_grid_count、scheme_summary_count 与 scheme_diff_count。不跑物理求解，不改写任何文件，不依赖当前工作目录。非法 --format、多余位置参数或 --out 指向目录返回 2。失败时不写出 --out。正常返回 0。报告写明仅展示内置权衡资料包模板的结构摘要与 SHA-256 身份、未运行仿真求解、simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。
sat pack-diff 只读对比两份已经写出的离线权衡资料包目录。--a 与 --b 必填。默认格式是 text。Markdown 用 --format markdown 或 --format md。JSON 用 --format json。--out 写出文件，stdout 仍打印同一份报告。它只读解析两侧 manifest.json，按产物相对路径列出 added、removed、changed 或 unchanged，并汇总产物数、总字节、delta_bytes 与 identical。不核验磁盘哈希，不改 --a 或 --b 目录内的任何文件，不依赖当前工作目录。缺少 --a 或 --b、目录不存在、非法 --format、多余位置参数或 --out 指向目录返回 2。缺少 manifest.json 或 JSON 非法返回 1，失败时不写出 --out。无论有无差异，正常对比返回 0。报告不含时间戳、主机名或绝对磁盘路径。报告写明 simulated、unverified、SAT-REQ-007: not_satisfied 和 Stage F: not_met。这不是科学验收。
sat run 读取一份方案并走现有 Run。--scheme 与 --preset 严格互斥且二选一必填。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --scheme 输出与原先逐字节一致。--out 写出文件，stdout 仍打印同一份运行文本。同时传入或都未传入 --scheme/--preset、未知 --preset 或多余位置参数返回 2。输出标记 simulated，科学状态 unverified。SAT-REQ-007 仍是 not_satisfied，Stage F 仍是 not_met。这不是科学验收。
sat export-gltf 把一份方案的参数化几何写成 glTF。--scheme 与 --preset 严格互斥且二选一必填。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --scheme 写出的 glTF 与原先逐字节一致。几何权威仍是带单位的方案参数，不是网格文件。同时传入或都未传入 --scheme/--preset、未知 --preset、缺少 --out 或多余位置参数返回 2，且不写出不完整的目标文件。输出标记 simulated，科学状态 unverified。SAT-REQ-007 仍是 not_satisfied，Stage F 仍是 not_met。这不是科学验收。
sat validation-record 只读已经写下的方案，把已发表的对照量、辅助量、能量账和地影焦耳抄进验证台账。--scheme 与 --preset 均可重复且可混用。方案来源按它们在命令行中出现的先后顺序排列。至少一份来源。--preset 只接受 scheme-a、scheme-b、scheme-6u-dd、scheme-6u-am，从嵌入预设加载，不依赖当前工作目录。不传 --preset 时，既有 --scheme 输出与原先逐字节一致。--preset scheme-a --preset scheme-b 时，输出与对应磁盘方案路径以及已发表夹具逐字节一致。6U 预设与对应磁盘 JSON 一样成功。同一份验证清单里方案不能重复。未知 --preset、没有来源或多余位置参数返回 2，且不创建或改写 --out。模型输出仍标 simulated，科学状态仍是 unverified。参考测量、误差和不确定度写成 missing。校准来源与验证来源分开，两侧都是 missing。已登记文献仍是 input，不升为校准集或独立验证集。仿真不写成测量，也不当作 SAT-REQ-007 的参考。可选地影参考和时间细化的绝对差不写入误差。精度门仍是 pending_owner_and_domain_review。sat_req_007 写成 not_satisfied，stage_f_exit 写成 not_met。不改写轨道输入，不改写能量账，不新增授权因素。这不是科学验收。
失败时不写出半成品，也不替换已有输出。
`)
}

func cmdCompare(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("compare", stderr)
	a := fs.String("a", "", "方案 A 的 JSON")
	aPreset := fs.String("a-preset", "", "内置方案 A 预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	b := fs.String("b", "", "方案 B 的 JSON")
	bPreset := fs.String("b-preset", "", "内置方案 B 预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	out := fs.String("out", "", "可选的对照文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "compare", stdout, stderr); stop {
		return code
	}
	aPath, aPresetID, code := resolveExclusivePathOrPreset(fs, "a", "a-preset", *a, *aPreset, stderr)
	if code != 0 {
		return code
	}
	bPath, bPresetID, code := resolveExclusivePathOrPreset(fs, "b", "b-preset", *b, *bPreset, stderr)
	if code != 0 {
		return code
	}
	var cmp application.Comparison
	if aPresetID == "" && bPresetID == "" {
		_, _, published, loadCode := runPublishedCompare(aPath, bPath, stderr)
		if loadCode != 0 {
			return loadCode
		}
		cmp = published
	} else {
		var err error
		cmp, err = application.CompareFromSources(
			application.SchemeSource{Path: aPath, Preset: aPresetID},
			application.SchemeSource{Path: bPath, Preset: bPresetID},
		)
		if err != nil {
			return failCompareReport(err, stderr)
		}
	}
	return publish(application.FormatCompare(cmp), *out, stdout, stderr)
}

func cmdCompareReport(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("compare-report", stderr)
	a := fs.String("a", "", "方案 A 的 JSON")
	aPreset := fs.String("a-preset", "", "内置方案 A 预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	b := fs.String("b", "", "方案 B 的 JSON")
	bPreset := fs.String("b-preset", "", "内置方案 B 预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	format := fs.String("format", application.ReportFormatMD, "md、markdown 或 json")
	var sweeps stringList
	fs.Var(&sweeps, "sweep", "sat sweep --format json 写出的扫频报告，可重复")
	out := fs.String("out", "", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "compare-report", stdout, stderr); stop {
		return code
	}
	aSource, code := resolveCompareReportCLISide(fs, "a", "a-preset", *a, *aPreset, stderr)
	if code != 0 {
		return code
	}
	bSource, code := resolveCompareReportCLISide(fs, "b", "b-preset", *b, *bPreset, stderr)
	if code != 0 {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, compareReportOutputFormat, "md、markdown 或 json", stderr)
	if !ok {
		return 2
	}
	var report application.CompareReport
	var err error
	if aSource.Preset == "" && bSource.Preset == "" {
		as, bs, cmp, loadCode := runPublishedCompare(aSource.Path, bSource.Path, stderr)
		if loadCode != 0 {
			return loadCode
		}
		report, err = application.BuildCompareReport(as, bs, cmp)
		if err != nil {
			return failEstimate(err, stderr)
		}
	} else {
		report, err = application.CompareReportSources(aSource, bSource)
		if err != nil {
			return failCompareReport(err, stderr)
		}
	}
	if len(sweeps) > 0 {
		loaded, code := loadSweepReports(sweeps, stderr)
		if code != 0 {
			return code
		}
		report, err = application.AttachCompareReportSweeps(report, loaded)
		if err != nil {
			return failRun(err, stderr)
		}
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatCompareReport(report, textFormat)
	}, failRun, *out, stdout, stderr)
}

func cmdSweep(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("sweep", stderr)
	schemePath := fs.String("scheme", "", "方案 JSON")
	preset := fs.String("preset", "", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	param := fs.String("param", "", "altitude_m、ltan_hours、battery_capacity_j、array_cell_efficiency、sunlit_load_w 或 eclipse_load_w")
	fromRaw := fs.String("from", "", "扫频起点")
	toRaw := fs.String("to", "", "扫频终点")
	stepRaw := fs.String("step", "", "扫频步长，必须大于 0")
	format := fs.String("format", application.ReportFormatMarkdown, "markdown、json 或 csv")
	out := fs.String("out", "", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "sweep", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *schemePath, *preset, stderr)
	if code != 0 {
		return code
	}
	if code := rejectMissingFlags(stderr, *param == "" || *fromRaw == "" || *toRaw == "" || *stepRaw == ""); code != 0 {
		return code
	}
	if rejectReportFormat(*format, true, stderr) {
		return 2
	}
	from, code := parseSweepFloatCode("from", *fromRaw, 1, stderr)
	if code != 0 {
		return code
	}
	to, code := parseSweepFloatCode("to", *toRaw, 1, stderr)
	if code != 0 {
		return code
	}
	step, code := parseSweepFloatCode("step", *stepRaw, 1, stderr)
	if code != 0 {
		return code
	}
	params := application.SweepParams{
		Param: *param,
		From:  from,
		To:    to,
		Step:  step,
	}
	var report application.SweepReport
	var err error
	if resolvedPreset != "" {
		report, err = application.RunSweepFromSource(application.SweepSchemeSource{Preset: resolvedPreset}, params)
	} else {
		scheme, hash, loadErr := loadScheme(resolvedPath, stderr)
		if loadErr != nil {
			return 1
		}
		params.Scheme = scheme
		params.SourceSHA256 = hash
		report, err = application.RunSweep(params)
	}
	if err != nil {
		return failRun(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatSweepReport(report, *format)
	}, failRun, *out, stdout, stderr)
}

func cmdSweepGrid(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("sweep-grid", stderr)
	schemePath := fs.String("scheme", "", "方案 JSON")
	preset := fs.String("preset", "", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	xParam := fs.String("x-param", "", "X 轴参数")
	xMinRaw := fs.String("x-min", "", "X 轴最小值")
	xMaxRaw := fs.String("x-max", "", "X 轴最大值")
	xStepsRaw := fs.String("x-steps", "", "X 轴步数，2 到 11")
	yParam := fs.String("y-param", "", "Y 轴参数")
	yMinRaw := fs.String("y-min", "", "Y 轴最小值")
	yMaxRaw := fs.String("y-max", "", "Y 轴最大值")
	yStepsRaw := fs.String("y-steps", "", "Y 轴步数，2 到 11")
	format := fs.String("format", application.ReportFormatMarkdown, "markdown、json 或 csv")
	out := fs.String("out", "", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "sweep-grid", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *schemePath, *preset, stderr)
	if code != 0 {
		return code
	}
	if code := rejectMissingFlags(stderr, *xParam == "" || *xMinRaw == "" || *xMaxRaw == "" || *xStepsRaw == "" || *yParam == "" || *yMinRaw == "" || *yMaxRaw == "" || *yStepsRaw == ""); code != 0 {
		return code
	}
	if rejectReportFormat(*format, true, stderr) {
		return 2
	}
	xMin, code := parseSweepGridFloat("x-min", *xMinRaw, stderr)
	if code != 0 {
		return code
	}
	xMax, code := parseSweepGridFloat("x-max", *xMaxRaw, stderr)
	if code != 0 {
		return code
	}
	xSteps, code := parseSweepGridSteps("x-steps", *xStepsRaw, stderr)
	if code != 0 {
		return code
	}
	yMin, code := parseSweepGridFloat("y-min", *yMinRaw, stderr)
	if code != 0 {
		return code
	}
	yMax, code := parseSweepGridFloat("y-max", *yMaxRaw, stderr)
	if code != 0 {
		return code
	}
	ySteps, code := parseSweepGridSteps("y-steps", *yStepsRaw, stderr)
	if code != 0 {
		return code
	}
	params := application.SweepGridParams{
		XParam: *xParam,
		XMin:   xMin,
		XMax:   xMax,
		XSteps: xSteps,
		YParam: *yParam,
		YMin:   yMin,
		YMax:   yMax,
		YSteps: ySteps,
	}
	var report application.SweepGridReport
	var err error
	if resolvedPreset != "" {
		report, err = application.RunSweepGridFromSource(application.SweepSchemeSource{Preset: resolvedPreset}, params)
	} else {
		scheme, hash, loadErr := loadScheme(resolvedPath, stderr)
		if loadErr != nil {
			return 1
		}
		params.Scheme = scheme
		params.SourceSHA256 = hash
		report, err = application.RunSweepGrid(params)
	}
	if err != nil {
		return failSweepGrid(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatSweepGridReport(report, *format)
	}, failSweepGrid, *out, stdout, stderr)
}

func cmdBatchCompare(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("batch-compare", stderr)
	var sources []application.BatchCompareSource
	varMultiSourceSchemePreset(fs, &sources, "方案 JSON，可重复。可与 --preset 混用。至少两份，最多 20 份", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am，可重复，可与 --scheme 混用")
	format := fs.String("format", application.ReportFormatMarkdown, "markdown、json 或 csv")
	out := fs.String("out", "", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "batch-compare", stdout, stderr); stop {
		return code
	}
	if !flagPassed(fs, "preset") {
		return runBatchCompareFromSchemePaths(multiSourcePaths(sources), *format, *out, stdout, stderr)
	}
	if code := rejectBatchCompareCountAndFormat(len(sources), *format, stderr); code != 0 {
		return code
	}
	resolved, code := resolvePathPresetPresets(sources, stderr)
	if code != 0 {
		return code
	}
	report, err := application.BatchCompareSources(resolved)
	if err != nil {
		return failCompareReport(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatBatchCompareReport(report, *format)
	}, failRun, *out, stdout, stderr)
}

func runBatchCompareFromSchemePaths(schemes []string, format, out string, stdout, stderr io.Writer) int {
	if code := rejectBatchCompareCountAndFormat(len(schemes), format, stderr); code != 0 {
		return code
	}
	inputs := make([]application.BatchSchemeInput, 0, len(schemes))
	for _, path := range schemes {
		scheme, hash, err := loadScheme(path, stderr)
		if err != nil {
			return 1
		}
		inputs = append(inputs, application.BatchSchemeInput{
			Scheme:       scheme,
			SourceSHA256: hash,
			Label:        scheme.ID,
		})
	}
	report, err := application.RunBatchCompare(inputs)
	if err != nil {
		return failRun(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatBatchCompareReport(report, format)
	}, failRun, out, stdout, stderr)
}

func rejectBatchCompareCountAndFormat(count int, format string, stderr io.Writer) int {
	if code := rejectMissingFlags(stderr, count < 2); code != 0 {
		return code
	}
	if rejectReportFormat(format, true, stderr) {
		return 2
	}
	if count > application.MaxBatchCompareSchemes {
		fmt.Fprintf(stderr, "拒绝输入: scheme: 方案数 %d 超过上限 %d\n", count, application.MaxBatchCompareSchemes)
		return 2
	}
	return 0
}

func cmdDoctor(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("doctor", stderr)
	root := fs.String("root", ".", "仓库根目录")
	dist := fs.String("dist", "", "可选的离线静态演示包目录")
	pack := fs.String("pack", "", "可选的离线权衡资料包目录")
	format := fs.String("format", "md", "md 或 json")
	out := fs.String("out", "", "可选的报告文件")
	if code, stop := prepareCommand(fs, args, "doctor", stdout, stderr); stop {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, doctorOutputFormat, "md 或 json", stderr)
	if !ok {
		return 2
	}
	if strings.TrimSpace(*root) == "" {
		fmt.Fprintf(stderr, "拒绝输入: --root 不能为空\n")
		return 2
	}
	distDir := strings.TrimSpace(*dist)
	if flagPassed(fs, "dist") && distDir == "" {
		fmt.Fprintf(stderr, "拒绝输入: --dist 不能为空\n")
		return 2
	}
	packDir := strings.TrimSpace(*pack)
	if flagPassed(fs, "pack") && packDir == "" {
		fmt.Fprintf(stderr, "拒绝输入: --pack 不能为空\n")
		return 2
	}
	report := application.RunDoctorWithOptions(*root, application.DoctorOptions{DistDir: distDir, PackDir: packDir})
	text, code := formatMarkdownOrJSON(textFormat, func() (string, error) {
		return application.FormatDoctorReportJSON(report)
	}, func() string {
		return application.FormatDoctorReportMarkdown(report)
	}, stderr)
	if code != 0 {
		return code
	}
	if code := publish(text, *out, stdout, stderr); code != 0 {
		return code
	}
	if !report.OK {
		return 1
	}
	return 0
}

func cmdTradePack(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("trade-pack", stderr)
	spec := fs.String("spec", "", "声明式权衡资料包清单 JSON")
	preset := fs.String("preset", "", "内置资料包预设 default-sso 或 6u-sso")
	outDir := fs.String("out-dir", "", "资料包输出目录")
	root := fs.String("root", "", "可选的方案相对路径基准目录")
	if code, stop := prepareCommand(fs, args, "trade-pack", stdout, stderr); stop {
		return code
	}
	specSet := flagPassed(fs, "spec")
	presetSet := flagPassed(fs, "preset")
	if specSet == presetSet {
		fmt.Fprintf(stderr, "拒绝输入: --spec 与 --preset 必须二选一\n")
		usage(stderr)
		return 2
	}
	if strings.TrimSpace(*outDir) == "" {
		usage(stderr)
		return 2
	}
	var pack application.TradePack
	var err error
	if presetSet {
		if flagPassed(fs, "root") {
			fmt.Fprintf(stderr, "拒绝输入: --preset 不能与 --root 同时使用\n")
			return 2
		}
		id, resolveErr := application.ResolveTradePackPreset(*preset)
		if resolveErr != nil {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", resolveErr)
			return 2
		}
		pack, err = application.BuildTradePackFromPreset(id, *outDir)
	} else {
		if strings.TrimSpace(*spec) == "" {
			usage(stderr)
			return 2
		}
		pack, err = application.RunTradePack(*spec, *root, *outDir)
	}
	if err != nil {
		if application.IsTradePackPresetRefError(err) {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
			return 2
		}
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			fmt.Fprintf(stderr, "读取失败: %s\n", err)
			return 1
		}
		return failRun(err, stderr)
	}
	fmt.Fprintf(stdout, "权衡资料包已写出\n")
	fmt.Fprintf(stdout, "产物数: %d\n", len(pack.Files))
	fmt.Fprintf(stdout, "输出目录: %s\n", *outDir)
	return 0
}

func cmdDiffPack(args []string, stdout, stderr io.Writer) int {
	base, head, textFormat, out, code, stop := parseBaseHeadReportFlags(
		args, "diff-pack", "基线资料包目录", "对照资料包目录", "md", "md 或 json", "md 或 json",
		doctorOutputFormat, stdout, stderr,
	)
	if stop {
		return code
	}
	diff, err := application.DiffTradePackDirs(base, head)
	if err != nil {
		return failRun(err, stderr)
	}
	return publishMarkdownJSON(textFormat, out, func() (string, error) {
		body, formatErr := application.FormatTradePackDirsDiffJSON(diff)
		return string(body), formatErr
	}, func() string {
		return application.FormatTradePackDirsDiffMarkdown(diff)
	}, stdout, stderr)
}

func cmdDiffScheme(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("diff-scheme", stderr)
	base := fs.String("base", "", "基线方案 JSON")
	basePreset := fs.String("base-preset", "", "内置基线预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	head := fs.String("head", "", "对照方案 JSON")
	headPreset := fs.String("head-preset", "", "内置对照预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	format := fs.String("format", application.ReportFormatMarkdown, "markdown 或 json")
	out := fs.String("out", "", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "diff-scheme", stdout, stderr); stop {
		return code
	}
	baseSource, code := resolveDiffSchemeCLISide(fs, "base", "base-preset", *base, *basePreset, stderr)
	if code != 0 {
		return code
	}
	headSource, code := resolveDiffSchemeCLISide(fs, "head", "head-preset", *head, *headPreset, stderr)
	if code != 0 {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, schemeDiffOutputFormat, "markdown 或 json", stderr)
	if !ok {
		return 2
	}
	report, err := application.DiffSchemeSources(baseSource, headSource)
	if err != nil {
		return failRun(err, stderr)
	}
	return publishMarkdownJSON(textFormat, *out, func() (string, error) {
		return application.FormatSchemeDiffReport(report, application.ReportFormatJSON)
	}, func() string {
		return application.FormatSchemeDiffReportMarkdown(report)
	}, stdout, stderr)
}

func cmdVerifyPack(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("verify-pack", stderr)
	dir := fs.String("dir", "", "资料包目录")
	format := fs.String("format", "text", "text 或 json")
	out := fs.String("out", "", "可选的报告文件")
	if code, stop := prepareCommand(fs, args, "verify-pack", stdout, stderr); stop {
		return code
	}
	if code := rejectMissingFlags(stderr, strings.TrimSpace(*dir) == ""); code != 0 {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, verifyPackOutputFormat, "text 或 json", stderr)
	if !ok {
		return 2
	}
	if err := application.RequireTradePackVerifyOutOutside(*dir, *out); err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 2
	}
	report, err := application.VerifyTradePack(*dir)
	if err != nil {
		return failRun(err, stderr)
	}
	text, code := formatMarkdownOrJSON(textFormat, func() (string, error) {
		body, formatErr := application.FormatTradePackVerifyJSON(report)
		return string(body), formatErr
	}, func() string {
		return application.FormatTradePackVerifyText(report)
	}, stderr)
	if code != 0 {
		return code
	}
	if code := publish(text, *out, stdout, stderr); code != 0 {
		return code
	}
	if !report.OK {
		return 1
	}
	return 0
}

func cmdShowPack(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("show-pack", stderr)
	dir := fs.String("dir", "", "资料包目录")
	format := fs.String("format", application.ReportFormatText, "text、markdown 或 json")
	out := fs.String("out", "", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "show-pack", stdout, stderr); stop {
		return code
	}
	if code := rejectMissingFlags(stderr, strings.TrimSpace(*dir) == ""); code != 0 {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, listPresetsOutputFormat, "text、markdown 或 json", stderr)
	if !ok {
		return 2
	}
	summary, err := application.BuildTradePackSummary(*dir)
	if err != nil {
		return failRun(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatTradePackSummaryReport(summary, textFormat)
	}, failRun, *out, stdout, stderr)
}

func cmdShowScheme(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("show-scheme", stderr)
	schemePath := fs.String("scheme", "", "方案 JSON")
	preset := fs.String("preset", "", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	format := fs.String("format", application.ReportFormatMarkdown, "markdown 或 json")
	out := fs.String("out", "", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "show-scheme", stdout, stderr); stop {
		return code
	}
	schemeSet := flagPassed(fs, "scheme")
	presetSet := flagPassed(fs, "preset")
	if schemeSet == presetSet {
		usage(stderr)
		return 2
	}
	if schemeSet && strings.TrimSpace(*schemePath) == "" {
		usage(stderr)
		return 2
	}
	if presetSet && strings.TrimSpace(*preset) == "" {
		usage(stderr)
		return 2
	}
	textFormat, ok := requireNamedFormat(*format, schemeDiffOutputFormat, "markdown 或 json", stderr)
	if !ok {
		return 2
	}
	var report application.SchemeSummaryReport
	var err error
	if presetSet {
		if _, resolveErr := application.ResolveShowSchemePreset(*preset); resolveErr != nil {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", resolveErr)
			return 2
		}
		report, err = application.BuildSchemeSummaryFromPreset(*preset)
	} else {
		report, err = application.BuildSchemeSummaryFromFile(*schemePath)
	}
	if err != nil {
		return failRun(err, stderr)
	}
	return publishMarkdownJSON(textFormat, *out, func() (string, error) {
		return application.FormatSchemeSummaryReport(report, application.ReportFormatJSON)
	}, func() string {
		return application.FormatSchemeSummaryReportMarkdown(report)
	}, stdout, stderr)
}

func cmdListPresets(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("list-presets", stderr)
	format := fs.String("format", application.ReportFormatText, "text、markdown 或 json")
	out := fs.String("out", "", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "list-presets", stdout, stderr); stop {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, listPresetsOutputFormat, "text、markdown 或 json", stderr)
	if !ok {
		return 2
	}
	report, err := application.BuildPresetCatalog()
	if err != nil {
		return failRun(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatPresetCatalogReport(report, textFormat)
	}, failRun, *out, stdout, stderr)
}

func listPresetsOutputFormat(format string) (string, bool) {
	switch format {
	case application.ReportFormatText, "":
		return application.ReportFormatText, true
	case application.ReportFormatMarkdown:
		return application.ReportFormatMarkdown, true
	case application.ReportFormatJSON:
		return application.ReportFormatJSON, true
	default:
		return "", false
	}
}

func cmdListPacks(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("list-packs", stderr)
	format := fs.String("format", application.ReportFormatText, "text、markdown、md 或 json")
	out := fs.String("out", "", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "list-packs", stdout, stderr); stop {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, listPacksOutputFormat, "text、markdown、md 或 json", stderr)
	if !ok {
		return 2
	}
	if strings.TrimSpace(*out) != "" {
		if info, err := os.Stat(*out); err == nil && info.IsDir() {
			fmt.Fprintf(stderr, "拒绝输入: 目标路径是目录，拒绝写入\n")
			return 2
		}
	}
	report, err := application.ListPackPresets()
	if err != nil {
		return failRun(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatPackPresets(report, textFormat)
	}, failRun, *out, stdout, stderr)
}

func listPacksOutputFormat(format string) (string, bool) {
	switch format {
	case application.ReportFormatText, "":
		return application.ReportFormatText, true
	case application.ReportFormatMarkdown, application.ReportFormatMD:
		return application.ReportFormatMarkdown, true
	case application.ReportFormatJSON:
		return application.ReportFormatJSON, true
	default:
		return "", false
	}
}

func cmdPackDiff(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("pack-diff", stderr)
	dirA := fs.String("a", "", "资料包目录 A")
	dirB := fs.String("b", "", "资料包目录 B")
	format := fs.String("format", application.ReportFormatText, "text、markdown、md 或 json")
	out := fs.String("out", "", "可选的报告文件。失败时不写出")
	if code, stop := prepareCommand(fs, args, "pack-diff", stdout, stderr); stop {
		return code
	}
	if code := rejectMissingFlags(stderr, strings.TrimSpace(*dirA) == "" || strings.TrimSpace(*dirB) == ""); code != 0 {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, listPacksOutputFormat, "text、markdown、md 或 json", stderr)
	if !ok {
		return 2
	}
	if strings.TrimSpace(*out) != "" {
		if info, err := os.Stat(*out); err == nil && info.IsDir() {
			fmt.Fprintf(stderr, "拒绝输入: 目标路径是目录，拒绝写入\n")
			return 2
		}
	}
	if code := rejectMissingPackDiffDir(*dirA, "a", stderr); code != 0 {
		return code
	}
	if code := rejectMissingPackDiffDir(*dirB, "b", stderr); code != 0 {
		return code
	}
	report, err := application.DiffTradePacks(*dirA, *dirB)
	if err != nil {
		return failRun(err, stderr)
	}
	return publishFormattedReport(func() (string, error) {
		return application.FormatTradePackDiff(report, textFormat)
	}, failRun, *out, stdout, stderr)
}

func rejectMissingPackDiffDir(dir, label string, stderr io.Writer) int {
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(stderr, "拒绝输入: %s: 目录不存在\n", label)
			return 2
		}
		fmt.Fprintf(stderr, "拒绝输入: %s: 无法读取目录\n", label)
		return 2
	}
	if !info.IsDir() {
		fmt.Fprintf(stderr, "拒绝输入: %s: 路径不是目录\n", label)
		return 2
	}
	return 0
}

func cmdInitScheme(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("init-scheme", stderr)
	out := fs.String("out", "", "新方案 JSON 输出路径")
	from := fs.String("from", "scheme-a", "scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	id := fs.String("id", "", "可选的新方案 ID")
	name := fs.String("name", "", "可选的新方案名称")
	force := fs.Bool("force", false, "目标已存在时允许覆盖")
	if code, stop := prepareCommand(fs, args, "init-scheme", stdout, stderr); stop {
		return code
	}
	if code := rejectMissingFlags(stderr, strings.TrimSpace(*out) == ""); code != 0 {
		return code
	}
	if _, err := application.ResolveInitSchemeFrom(*from); err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 2
	}
	result, err := application.InitScheme(*out, *force, application.InitSchemeRequest{
		From: *from,
		ID:   *id,
		Name: *name,
	})
	if err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 1
	}
	fmt.Fprint(stdout, application.FormatInitSchemeSummary(result))
	return 0
}

func cmdInitPack(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("init-pack", stderr)
	out := fs.String("out", "", "新资料包规范 JSON 输出路径")
	from := fs.String("from", "default-sso", "default-sso 或 6u-sso")
	force := fs.Bool("force", false, "目标已存在时允许覆盖")
	if code, stop := prepareCommand(fs, args, "init-pack", stdout, stderr); stop {
		return code
	}
	if code := rejectMissingFlags(stderr, strings.TrimSpace(*out) == ""); code != 0 {
		return code
	}
	if _, err := application.ResolveInitTradePackFrom(*from); err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 2
	}
	if info, err := os.Stat(*out); err == nil && info.IsDir() {
		fmt.Fprintf(stderr, "拒绝输入: 目标路径是目录，拒绝写入\n")
		return 2
	}
	result, err := application.InitTradePack(*out, *force, application.InitTradePackRequest{From: *from})
	if err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 1
	}
	fmt.Fprint(stdout, application.FormatInitTradePackSummary(result))
	return 0
}

func cmdValidate(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("validate", stderr)
	schemePath := fs.String("scheme", "", "方案 JSON")
	preset := fs.String("preset", "", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	format := fs.String("format", "text", "text 或 json")
	out := fs.String("out", "", "可选的报告文件")
	if code, stop := prepareCommand(fs, args, "validate", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *schemePath, *preset, stderr)
	if code != 0 {
		return code
	}
	textFormat, ok := requireNamedFormat(*format, verifyPackOutputFormat, "text 或 json", stderr)
	if !ok {
		return 2
	}
	if textFormat == "json" {
		var diag application.SchemeValidationDiagnostic
		if resolvedPreset != "" {
			presetDiag, err := application.DiagnoseSchemePreset(resolvedPreset)
			if err != nil {
				fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
				return 2
			}
			diag = presetDiag
		} else {
			diag = application.DiagnoseSchemeFile(resolvedPath)
		}
		body, formatErr := application.FormatSchemeValidationDiagnosticJSON(diag)
		if formatErr != nil {
			return failEstimate(formatErr, stderr)
		}
		if code := publish(string(body), *out, stdout, stderr); code != 0 {
			return code
		}
		if diag.Valid {
			return 0
		}
		if diag.ReadFailed {
			return 2
		}
		return 1
	}
	var report *application.SchemeValidationReport
	var err error
	if resolvedPreset != "" {
		report, err = application.ValidateSchemePreset(resolvedPreset)
		if err != nil {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
			return 2
		}
	} else {
		report, err = application.ValidateSchemeFile(resolvedPath)
		if err != nil {
			fmt.Fprintf(stderr, "读取失败: %s\n", err)
			return 2
		}
	}
	if code := publish(application.FormatSchemeValidationText(report), *out, stdout, stderr); code != 0 {
		return code
	}
	if !report.OK {
		return 1
	}
	return 0
}

func verifyPackOutputFormat(format string) (string, bool) {
	switch format {
	case "text", "":
		return "text", true
	case application.ReportFormatJSON:
		return "json", true
	default:
		return "", false
	}
}

func doctorOutputFormat(format string) (string, bool) {
	switch format {
	case "md", "markdown", "":
		return "md", true
	case application.ReportFormatJSON:
		return "json", true
	default:
		return "", false
	}
}

func compareReportOutputFormat(format string) (string, bool) {
	switch format {
	case "", application.ReportFormatMD, application.ReportFormatMarkdown:
		return application.ReportFormatMarkdown, true
	case application.ReportFormatJSON:
		return application.ReportFormatJSON, true
	default:
		return "", false
	}
}

func schemeDiffOutputFormat(format string) (string, bool) {
	switch format {
	case application.ReportFormatMarkdown, "":
		return application.ReportFormatMarkdown, true
	case application.ReportFormatJSON:
		return application.ReportFormatJSON, true
	default:
		return "", false
	}
}

func rejectReportFormat(format string, allowCSV bool, stderr io.Writer) bool {
	if format == application.ReportFormatMarkdown || format == application.ReportFormatJSON {
		return false
	}
	if allowCSV && format == application.ReportFormatCSV {
		return false
	}
	if allowCSV {
		rejectFormat(stderr, "markdown、json 或 csv")
	} else {
		rejectFormat(stderr, "markdown 或 json")
	}
	return true
}

func parseSweepFloat(name, raw string) (float64, error) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("%s: 必须是有限数", name)
	}
	return value, nil
}

func parseSweepGridInt(name, raw string) (int, error) {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: 必须是整数", name)
	}
	return value, nil
}

func parseSweepFloatCode(name, raw string, failCode int, stderr io.Writer) (float64, int) {
	value, err := parseSweepFloat(name, raw)
	if err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 0, failCode
	}
	return value, 0
}

func parseSweepGridFloat(name, raw string, stderr io.Writer) (float64, int) {
	return parseSweepFloatCode(name, raw, 2, stderr)
}

func parseSweepGridSteps(name, raw string, stderr io.Writer) (int, int) {
	value, err := parseSweepGridInt(name, raw)
	if err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 0, 2
	}
	return value, 0
}

func publishFormattedReport(
	format func() (string, error),
	fail func(error, io.Writer) int,
	outPath string,
	stdout, stderr io.Writer,
) int {
	text, err := format()
	if err != nil {
		return fail(err, stderr)
	}
	return publish(text, outPath, stdout, stderr)
}

func failSweepGrid(err error, stderr io.Writer) int {
	var input *core.InputError
	if errors.As(err, &input) {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return 2
	}
	fmt.Fprintf(stderr, "估算未完成: %s\n", err)
	return 1
}

func cmdFactor(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("compare-factor", stderr)
	base := fs.String("base", "", "初态方案 JSON")
	basePreset := fs.String("base-preset", "", "内置初态预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	other := fs.String("other", "", "提供那一项新数值的方案 JSON")
	otherPreset := fs.String("other-preset", "", "内置对照侧预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	factor := fs.String("factor", "", "altitude、ltan、attitude、array_pointing、battery_capacity、battery_usable_fraction、battery_charge_discharge_efficiency、radiator_area、radiator_emissivity、radiator_solar_absorptance、array_area、array_cell_efficiency、array_efficiency_temperature_coeff、array_packing_factor、iam、eol、line_loss、design_margin、body_radiator_conductance、array_body_conductance、array_solar_absorptance、array_substrate_solar_absorptance、array_ir_emissivity、body_solar_absorptance、body_ir_emissivity、eclipse_load、sunlit_load、solar_declination、albedo 或 earth_ir")
	out := fs.String("out", "", "可选的对照文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "compare-factor", stdout, stderr); stop {
		return code
	}
	basePath, basePresetID, code := resolveExclusivePathOrPreset(fs, "base", "base-preset", *base, *basePreset, stderr)
	if code != 0 {
		return code
	}
	otherPath, otherPresetID, code := resolveExclusivePathOrPreset(fs, "other", "other-preset", *other, *otherPreset, stderr)
	if code != 0 {
		return code
	}
	if code := rejectMissingFlags(stderr, strings.TrimSpace(*factor) == ""); code != 0 {
		return code
	}
	var cmp application.Comparison
	if basePresetID == "" && otherPresetID == "" {
		baseScheme, baseHash, otherScheme, _, loadCode := loadSchemePair(basePath, otherPath, stderr)
		if loadCode != 0 {
			return loadCode
		}
		derived, err := application.DeriveSingleFactor(baseScheme, otherScheme, *factor)
		if err != nil {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
			return 1
		}
		derivedHash, err := application.CanonicalSource(derived)
		if err != nil {
			return failEstimate(err, stderr)
		}
		baseResult, err := application.Run(baseScheme, baseHash)
		if err != nil {
			return failRun(err, stderr)
		}
		derivedResult, err := application.Run(derived, derivedHash)
		if err != nil {
			return failRun(err, stderr)
		}
		cmp, err = application.CompareDerived(baseScheme, otherScheme, derived, baseResult, derivedResult, *factor)
		if err != nil {
			return failEstimate(err, stderr)
		}
	} else {
		var err error
		cmp, err = application.CompareFactorFromSources(
			application.SchemeSource{Path: basePath, Preset: basePresetID},
			application.SchemeSource{Path: otherPath, Preset: otherPresetID},
			*factor,
		)
		if err != nil {
			return failCompareReport(err, stderr)
		}
	}
	return publish(application.FormatCompare(cmp), *out, stdout, stderr)
}

func cmdCases(args []string, stdout, stderr io.Writer) int {
	if wantsHelp(args) {
		usage(stdout)
		return 0
	}
	if len(args) != 0 {
		usage(stderr)
		return 2
	}
	fmt.Fprint(stdout, application.FormatCaseList())
	return 0
}

func cmdApplyCase(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("apply-case", stderr)
	id := fs.String("case", "", "hottest、coldest 或 unpowered")
	base := fs.String("base", "", "工况声明的初态方案 JSON")
	preset := fs.String("preset", "", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	out := fs.String("out", "", "可选的工况对照文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "apply-case", stdout, stderr); stop {
		return code
	}
	if code := rejectMissingFlags(stderr, *id == ""); code != 0 {
		return code
	}
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "base", "preset", *base, *preset, stderr)
	if code != 0 {
		return code
	}
	var cmp application.Comparison
	var err error
	if resolvedPreset != "" {
		cmp, err = application.ApplyCaseFromSource(application.SchemeSource{Preset: resolvedPreset}, *id)
	} else {
		scheme, hash, loadErr := loadScheme(resolvedPath, stderr)
		if loadErr != nil {
			return 1
		}
		cmp, err = application.CompareAnalysisCase(scheme, hash, *id)
	}
	if err != nil {
		var input *core.InputError
		if errors.As(err, &input) {
			fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		} else {
			return failEstimate(err, stderr)
		}
		return 1
	}
	return publish(application.FormatCompare(cmp), *out, stdout, stderr)
}

func cmdRun(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("run", stderr)
	path := fs.String("scheme", "", "方案 JSON")
	preset := fs.String("preset", "", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	out := fs.String("out", "", "可选的运行文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "run", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *path, *preset, stderr)
	if code != 0 {
		return code
	}
	var result application.Result
	var err error
	if resolvedPreset != "" {
		result, err = application.RunFromSource(application.SchemeSource{Preset: resolvedPreset})
	} else {
		s, hash, loadErr := loadScheme(resolvedPath, stderr)
		if loadErr != nil {
			return 1
		}
		result, err = application.Run(s, hash)
	}
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(application.FormatRun(result), *out, stdout, stderr)
}

func loadSweepReports(paths []string, stderr io.Writer) ([]application.SweepReport, int) {
	loaded := make([]application.SweepReport, 0, len(paths))
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			failLoad(err, stderr)
			return nil, 1
		}
		sweep, err := application.ParseSweepReportJSON(raw)
		if err != nil {
			return nil, failRun(err, stderr)
		}
		loaded = append(loaded, sweep)
	}
	return loaded, 0
}

func publish(text, outPath string, stdout, stderr io.Writer) int {
	if outPath != "" {
		if err := atomicfile.Write(outPath, []byte(text)); err != nil {
			fmt.Fprintf(stderr, "写出失败: %s\n", err)
			return 1
		}
	}
	fmt.Fprint(stdout, text)
	return 0
}

func cmdAccess(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("access", stderr)
	schemePath := fs.String("scheme", "", "方案 JSON")
	preset := fs.String("preset", "", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	accessPath := fs.String("access", "", "成像访问的假定输入 JSON")
	out := fs.String("out", "", "可选的序列 JSON。失败时不写出")
	if code, stop := prepareCommand(fs, args, "access", stdout, stderr); stop {
		return code
	}
	if flagPassed(fs, "preset") {
		resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *schemePath, *preset, stderr)
		if code != 0 {
			return code
		}
		if code := rejectMissingFlags(stderr, *accessPath == ""); code != 0 {
			return code
		}
		access, err := loadAccessFile(*accessPath, stderr)
		if err != nil {
			return 1
		}
		body, err := application.PublishImagingAccessFromSource(application.SchemeSource{Path: resolvedPath, Preset: resolvedPreset}, access)
		if err != nil {
			return failRun(err, stderr)
		}
		return publish(string(body), *out, stdout, stderr)
	}
	if code := rejectMissingFlags(stderr, *schemePath == "" || *accessPath == ""); code != 0 {
		return code
	}
	scheme, hash, err := loadScheme(*schemePath, stderr)
	if err != nil {
		return 1
	}
	access, err := loadAccessFile(*accessPath, stderr)
	if err != nil {
		return 1
	}
	body, err := application.PublishImagingAccess(scheme, hash, access)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(string(body), *out, stdout, stderr)
}

func cmdReferenceEclipse(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("reference-eclipse", stderr)
	schemePath := fs.String("scheme", "", "方案 JSON")
	preset := fs.String("preset", "", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	referencePath := fs.String("reference", "", "已记录的地影参考 JSON")
	out := fs.String("out", "", "可选的参考对照文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "reference-eclipse", stdout, stderr); stop {
		return code
	}
	if flagPassed(fs, "preset") {
		resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *schemePath, *preset, stderr)
		if code != 0 {
			return code
		}
		if code := rejectMissingFlags(stderr, *referencePath == ""); code != 0 {
			return code
		}
		fixture, err := os.ReadFile(*referencePath)
		if err != nil {
			fmt.Fprintf(stderr, "读取失败: %s\n", err)
			return 1
		}
		text, err := application.ReferenceEclipseFromSource(application.SchemeSource{Path: resolvedPath, Preset: resolvedPreset}, fixture)
		if err != nil {
			return failRun(err, stderr)
		}
		return publish(text, *out, stdout, stderr)
	}
	if code := rejectMissingFlags(stderr, *schemePath == "" || *referencePath == ""); code != 0 {
		return code
	}
	s, hash, err := loadScheme(*schemePath, stderr)
	if err != nil {
		return 1
	}
	fixture, err := os.ReadFile(*referencePath)
	if err != nil {
		fmt.Fprintf(stderr, "读取失败: %s\n", err)
		return 1
	}
	text, err := application.FormatEclipseReference(s, hash, fixture)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, *out, stdout, stderr)
}

func cmdLaunchConstraint(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("launch-constraint", stderr)
	path := fs.String("scheme", "", "携带发射约束的方案 JSON")
	preset := fs.String("preset", "", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	out := fs.String("out", "", "可选的约束文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "launch-constraint", stdout, stderr); stop {
		return code
	}
	if flagPassed(fs, "preset") {
		resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *path, *preset, stderr)
		if code != 0 {
			return code
		}
		text, err := application.LaunchConstraintFromSource(application.SchemeSource{Path: resolvedPath, Preset: resolvedPreset})
		if err != nil {
			return failRun(err, stderr)
		}
		return publish(text, *out, stdout, stderr)
	}
	if code := rejectMissingFlags(stderr, *path == ""); code != 0 {
		return code
	}
	s, hash, err := loadScheme(*path, stderr)
	if err != nil {
		return 1
	}
	text, err := application.FormatLaunchConstraint(s, hash)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, *out, stdout, stderr)
}

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }

func (s *stringList) Set(value string) error {
	if value == "" {
		return fmt.Errorf("不能为空")
	}
	*s = append(*s, value)
	return nil
}

func cmdCoverage(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("coverage", stderr)
	var sources []application.SchemeSource
	var accesses stringList
	varMultiSourceSchemePreset(fs, &sources, "方案 JSON，可重复。可与 --preset 混用。第 n 个来源配第 n 个 --access", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am，可重复，可与 --scheme 混用")
	fs.Var(&accesses, "access", "成像访问 JSON，可重复。第 n 个配第 n 个方案来源")
	out := fs.String("out", "", "可选的覆盖文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "coverage", stdout, stderr); stop {
		return code
	}
	if !flagPassed(fs, "preset") {
		return runCoverageFromSchemePaths(multiSourcePaths(sources), accesses, *out, stdout, stderr)
	}
	if code := rejectMissingFlags(stderr, len(sources) < 2 || len(sources) != len(accesses)); code != 0 {
		return code
	}
	resolvedSources, code := resolvePathPresetPresets(sources, stderr)
	if code != 0 {
		return code
	}
	resolved := make([]application.CoverageSource, 0, len(resolvedSources))
	for i, src := range resolvedSources {
		access, err := loadAccessFile(accesses[i], stderr)
		if err != nil {
			return 1
		}
		resolved = append(resolved, application.CoverageSource{
			Path:   src.Path,
			Preset: src.Preset,
			Access: access,
		})
	}
	text, err := application.FormatCoverageFromSources(resolved)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, *out, stdout, stderr)
}

func runCoverageFromSchemePaths(schemes []string, accesses []string, out string, stdout, stderr io.Writer) int {
	if code := rejectMissingFlags(stderr, len(schemes) < 2 || len(schemes) != len(accesses)); code != 0 {
		return code
	}
	inputs := make([]application.CoverageInput, 0, len(schemes))
	for i := range schemes {
		scheme, hash, err := loadScheme(schemes[i], stderr)
		if err != nil {
			return 1
		}
		access, err := loadAccessFile(accesses[i], stderr)
		if err != nil {
			return 1
		}
		inputs = append(inputs, application.CoverageInput{
			Scheme:       scheme,
			SourceSHA256: hash,
			Access:       access,
		})
	}
	text, err := application.FormatCoverage(inputs)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, out, stdout, stderr)
}

func cmdISL(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("isl", stderr)
	var sources []application.SchemeSource
	varMultiSourceSchemePreset(fs, &sources, "方案 JSON，可重复。可与 --preset 混用。两份或三份设计轨道", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am，可重复，可与 --scheme 混用")
	out := fs.String("out", "", "可选的星间视线文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "isl", stdout, stderr); stop {
		return code
	}
	if !flagPassed(fs, "preset") {
		return runISLFromSchemePaths(multiSourcePaths(sources), *out, stdout, stderr)
	}
	if code := rejectMissingFlags(stderr, len(sources) < 2 || len(sources) > 3); code != 0 {
		return code
	}
	resolved, code := resolvePathPresetPresets(sources, stderr)
	if code != 0 {
		return code
	}
	text, err := application.FormatISLFromSources(resolved)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, *out, stdout, stderr)
}

func runISLFromSchemePaths(schemes []string, out string, stdout, stderr io.Writer) int {
	if code := rejectMissingFlags(stderr, len(schemes) < 2 || len(schemes) > 3); code != 0 {
		return code
	}
	inputs := make([]application.ISLInput, 0, len(schemes))
	for _, path := range schemes {
		scheme, hash, err := loadScheme(path, stderr)
		if err != nil {
			return 1
		}
		inputs = append(inputs, application.ISLInput{Scheme: scheme, SourceSHA256: hash})
	}
	text, err := application.FormatISL(inputs)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, out, stdout, stderr)
}

func cmdValidationRecord(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("validation-record", stderr)
	var sources []application.SchemeSource
	varMultiSourceSchemePreset(fs, &sources, "方案 JSON，可重复。可与 --preset 混用。至少一份已经写下的方案", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am，可重复，可与 --scheme 混用")
	out := fs.String("out", "", "可选的验证清单文本。失败时不写出")
	if code, stop := prepareCommand(fs, args, "validation-record", stdout, stderr); stop {
		return code
	}
	if !flagPassed(fs, "preset") {
		return runValidationRecordFromSchemePaths(multiSourcePaths(sources), *out, stdout, stderr)
	}
	if code := rejectMissingFlags(stderr, len(sources) == 0); code != 0 {
		return code
	}
	resolved, code := resolvePathPresetPresets(sources, stderr)
	if code != 0 {
		return code
	}
	text, err := application.FormatValidationRecordFromSources(resolved)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, *out, stdout, stderr)
}

func runValidationRecordFromSchemePaths(schemes []string, out string, stdout, stderr io.Writer) int {
	if code := rejectMissingFlags(stderr, len(schemes) == 0); code != 0 {
		return code
	}
	inputs := make([]application.ValidationInput, 0, len(schemes))
	for _, path := range schemes {
		scheme, hash, err := loadScheme(path, stderr)
		if err != nil {
			return 1
		}
		inputs = append(inputs, application.ValidationInput{Scheme: scheme, SourceSHA256: hash})
	}
	text, err := application.FormatValidationRecord(inputs)
	if err != nil {
		return failRun(err, stderr)
	}
	return publish(text, out, stdout, stderr)
}

func cmdExport(args []string, stdout, stderr io.Writer) int {
	fs := commandFlagSet("export-gltf", stderr)
	path := fs.String("scheme", "", "方案 JSON")
	preset := fs.String("preset", "", "内置预设 scheme-a、scheme-b、scheme-6u-dd 或 scheme-6u-am")
	out := fs.String("out", "", "glTF 输出路径")
	if code, stop := prepareCommand(fs, args, "export-gltf", stdout, stderr); stop {
		return code
	}
	resolvedPath, resolvedPreset, code := resolveExclusivePathOrPreset(fs, "scheme", "preset", *path, *preset, stderr)
	if code != 0 {
		return code
	}
	if code := rejectMissingFlags(stderr, *out == ""); code != 0 {
		return code
	}
	if resolvedPreset != "" {
		result, err := application.ExportGLTFFromSource(application.SchemeSource{Preset: resolvedPreset}, *out)
		if err != nil {
			return failExport(err, stderr)
		}
		printExportSummary(stdout, result.SchemeID, result.FrozenIdentity, result.SourceSHA256, *out, result.Bytes)
		return 0
	}
	s, hash, err := loadScheme(resolvedPath, stderr)
	if err != nil {
		return 1
	}
	identity, n, err := gltf.WriteFile(s, *out)
	if err != nil {
		return failExport(err, stderr)
	}
	printExportSummary(stdout, s.ID, identity, hash, *out, n)
	return 0
}

func printExportSummary(stdout io.Writer, schemeID, identity, hash, outPath string, n int) {
	fmt.Fprintf(stdout, "indigit-sat export-gltf\n")
	fmt.Fprintf(stdout, "scientific_status: %s\n", core.ScientificStatusUnverified)
	fmt.Fprintf(stdout, "output_marking: %s\n", core.OutputMarkingSimulated)
	fmt.Fprintf(stdout, "geometry_authority: parametric_scheme\n")
	fmt.Fprintf(stdout, "model_id: %s\n", core.GltfModelID)
	fmt.Fprintf(stdout, "scheme_id: %s\n", schemeID)
	fmt.Fprintf(stdout, "frozen_identity: sha256:%s\n", identity)
	fmt.Fprintf(stdout, "source_sha256: sha256:%s\n", hash)
	fmt.Fprintf(stdout, "gltf: %s\n", outPath)
	fmt.Fprintf(stdout, "bytes: %d\n", n)
}

func failExport(err error, stderr io.Writer) int {
	var input *core.InputError
	if errors.As(err, &input) {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
	} else {
		fmt.Fprintf(stderr, "写出失败: %s\n", err)
	}
	return 1
}

func loadScheme(path string, stderr io.Writer) (core.Scheme, string, error) {
	s, hash, err := schemejson.Load(path)
	if err != nil {
		failLoad(err, stderr)
		return core.Scheme{}, "", err
	}
	if err := application.CheckRecordedBusLoad(s); err != nil {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
		return core.Scheme{}, "", err
	}
	return s, hash, nil
}

func failCompareReport(err error, stderr io.Writer) int {
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		failLoad(err, stderr)
		return 1
	}
	return failRun(err, stderr)
}

func failRun(err error, stderr io.Writer) int {
	var input *core.InputError
	if errors.As(err, &input) {
		fmt.Fprintf(stderr, "拒绝输入: %s\n", err)
	} else {
		fmt.Fprintf(stderr, "估算未完成: %s\n", err)
	}
	return 1
}
