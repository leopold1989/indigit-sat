import { quantityLabel, SIMULATED_QUANTITIES } from "./labels.ts";
import type { EvidenceRow, ScreenFixture } from "./types.ts";

export function buildEvidence(fixture: ScreenFixture): EvidenceRow[] {
  const status = fixture.compare.scientificStatus === "unverified" ? "未验证" : fixture.compare.scientificStatus;
  const rows: EvidenceRow[] = [
    {
      item: "轨道高度",
      source: "方案 orbit.altitude_m。来源类别见右侧「来源」。",
      mark: "assumed",
      status,
    },
    {
      item: "升交点地方时 LTAN（词 ltan）",
      source: "方案 orbit.nodal_local_time_h。小时的来源类别是 assumed。LTDN 不是方案输入。",
      mark: "assumed",
      status,
    },
    {
      item: "姿态模式",
      source: "方案 assumptions.attitude_mode。示例来源类别是 assumed。不是姿态控制输出。",
      mark: "assumed",
      status,
    },
    {
      item: "帆板指向",
      source: "方案 assumptions.array_pointing。示例来源类别是 assumed。不是帆板驱动机构。",
      mark: "assumed",
      status,
    },
    {
      item: "蓄电池能量容量、可用比例与充放电效率",
      source: "方案 assumptions.battery。示例来源类别是 assumed。充放电效率默认 1，只乘进可用能量。不是分开的充电与放电、温度模型、佩克特定律或健康状态。",
      mark: "assumed",
      status,
    },
    {
      item: "日照区间负载",
      source: "方案 assumptions.sunlit_load_w。示例来源类别是 assumed。与地影负载合成轨道平均 bus_load_w。不是工作模式库，也不是负载调度器。",
      mark: "assumed",
      status,
    },
    {
      item: "地影区间负载",
      source: "方案 assumptions.eclipse_load_w。示例来源类别是 assumed。地影焦耳只使用它。它不是瓦特端口，只通过合成后的 bus_load_w 影响瓦特账。不是充电控制器，也不是多圈荷电状态。",
      mark: "assumed",
      status,
    },
    {
      item: "轨道平均负载",
      source: "Go 命令行合成的 bus_load_w。等于日照负载乘已发表的日照分数，再加上地影负载乘地影分数。不是假定输入，也不是测量。",
      mark: "simulated",
      status,
    },
    {
      item: "示例常数（地球半径、引力参数、J2、太阳同步周期、太阳常数、赤纬、反照率、地球红外）",
      source: "方案 assumptions。数值保持方案所写，不用 docs/references 替换。轨道平均 bus_load_w 不在这些假定常数里。",
      mark: "assumed",
      status,
    },
  ];
  for (const name of SIMULATED_QUANTITIES) {
    rows.push({
      item: quantityLabel(name),
      source: "Go 命令行 compare 的显示夹具",
      mark: "simulated",
      status,
    });
  }
  rows.push(
    {
      item: "能量/功率账本",
      source: "Go 命令行 ledger 段。系统合计只加功率端口。",
      mark: "simulated",
      status,
    },
    {
      item: "地影能量",
      source: "Go 命令行 eclipse_energy 段，单位是焦耳（J），契约名 eclipse_joule。不加入 power_margin_w。",
      mark: "simulated",
      status,
    },
    {
      item: "一轨采样与时间细化",
      source: "Go 命令行 refinement 段。360 与 720 是方法参数。",
      mark: "simulated",
      status,
    },
  );
  rows.push(
    {
      item: "命名工况假定值",
      source: "Go 命令行 case_factors。最热、最冷和整轨断电只组合已经授权的因素，来源是 assumed。不是单因素结论，也不是工作模式库。",
      mark: "assumed",
      status,
    },
    {
      item: "成像访问的目标、万向架限度和机动时长",
      source: "configs/access/imaging-access-b.json。来源类别是 assumed。不是历元，也不是姿态控制。",
      mark: "assumed",
      status,
    },
    {
      item: "成像访问样本发电与功率裕度",
      source: "Go 命令行 sat access 的采样。同一 ψ 的巡航姿态对照也在序列里。不是轨道平均账本。",
      mark: "simulated",
      status,
    },
    {
      item: "成像访问地面示意格网",
      source: "Go 采样序列里的 schematic_map。不是测量影像。",
      mark: "simulated",
      status,
    },
    {
      item: "足迹分辨率",
      source: "成像访问没有已验证的地面采样距离。",
      mark: "缺失",
      status,
    },
    {
      item: "glTF 网格",
      source: "Go 命令行 export-gltf 的显示夹具。几何权威是参数化方案。",
      mark: "simulated",
      status,
    },
    {
      item: "已登记公开来源",
      source: "docs/REFERENCES.md 与 docs/references/。本屏数字不取自这里。",
      mark: "公开登记",
      status,
    },
    {
      item: "质量、质心、惯量",
      source: "本切片方案没有这些输入。",
      mark: "缺失",
      status,
    },
    {
      item: "发射约束的质量、包络与入轨假定",
      source: "方案里已发表的假定。docs/REFERENCES.md 没有本方案的运载包络。",
      mark: "assumed",
      status,
    },
    {
      item: "发射约束与方案轨道的一致性结论",
      source: "sat launch-constraint 写出的原文。工作台不重判。",
      mark: "simulated",
      status,
    },
    {
      item: "同一假定区域的成像访问",
      source: "configs/access 里已经写下的访问。沿轨角和跨轨角相同。不是地名，也没有历元。",
      mark: "assumed",
      status,
    },
    {
      item: "同一假定区域的几何覆盖结论",
      source: "sat coverage 写出的原文。工作台不重算覆盖，也不重算重访。",
      mark: "simulated",
      status,
    },
    {
      item: "重访间隔",
      source: "已发表的成像访问没有重访间隔。不从轨道周期或星历目录推导。",
      mark: "缺失",
      status,
    },
    {
      item: "星间视线的沿轨相位",
      source: "方案没有沿轨相位，也没有历元。sat isl 把 ψ 写成 0，也就是已有定义里的轨道正午。",
      mark: "assumed",
      status,
    },
    {
      item: "星间视线的距离与地球遮挡",
      source: "sat isl 写出的原文。工作台不求解距离或遮挡，也不预报下一次建链。",
      mark: "simulated",
      status,
    },
    {
      item: "电源台架与热物性实测",
      source: "数据合同当前没有这些输入。",
      mark: "缺失",
      status,
    },
  );
  return rows;
}
