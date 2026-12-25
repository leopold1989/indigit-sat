import { h } from "./dom.ts";
import {
  differenceIntro,
  GEOMETRY_AUTHORITY_NOTE,
  VIEWPORT_LIGHT_NOTE,
} from "./labels-first.ts";
import type { ParsedCompare, ScreenFixture } from "./types.ts";

const BROWSER_DOES_NOT_SOLVE =
  "同时改高度和 LTAN 的主对照仍是方案差值。浏览器不派生方案，不旋转法向，不把发电法向换成太阳方向，不把容量乘可用比例，不把可用比例乘进可用能量，不把充放电效率乘进可用能量，不把宽度乘高度，不把电池效率乘进发电，不把效率温度系数乘进发电，不把装填因子乘进发电，不把入射角修正乘进发电，不把寿命末期退化乘进发电，不把线损乘进发电，不把设计裕度乘进发电，不把本体到散热面导热写进温度，不把帆板到本体导热写进温度，不解已发表的线性导热网络，不把帆板太阳吸收率写进热残差，不把基板太阳吸收率写进热残差，不把帆板红外发射率、本体太阳吸收率或本体红外发射率写进热账，不把地影负载乘地影时长，不把发射率写进热辐射或地球红外吸收，不把太阳吸收率写进太阳直射或反照吸收，不把地球反照率写进包络反照吸收，不把假定地球红外通量写进包络地球红外吸收，不把赤纬写进 β，也不重算发电、地影能量或温度。";

export function fillDisclosure(host: HTMLDetailsElement, fixture: ScreenFixture, compare: ParsedCompare): void {
  if (host.querySelector("[data-disclosure-body]") !== null) return;
  const changed = compare.changedInputs.length === 0 ? "none" : compare.changedInputs.join(" ");
  const body = h("div", { attrs: { "data-disclosure-body": "true" } }, [
    h("p", { text: fixture.fixture.notice }),
    h("p", { text: "顶栏「未验证」在核对完成前不撤下。「仿真」表示本屏数值来自仿真，契约标记是 simulated。这两枚标记不再写在每个数字旁边。" }),
    h("p", { text: differenceIntro(compare) }),
    h("p", { text: "地影能量是命令行 eclipse_energy 段，单位是焦耳（J）。契约名是 eclipse_joule。这些焦耳不加入 power_margin_w。" }),
    h("p", { text: "「只改一项」切换已经发表的单因素原文，五组顺序不变。「来源」列出输入类别。冻结身份写在方案的哈希行上。不确定度在方案里没有字段，记为缺失。工作台不在这里冻结配置。" }),
    h("p", { text: "三十份对照按子系统分成五组：轨道与光照、姿态与指向、负载与蓄电池、帆板发电、热控。一次显示一项。用「只改一项」卡片里的按钮，或工作区里的同名链接，切换已经生成的 compare-factor 夹具。工况不占这三十个按钮。成像过境仍是 #access。" }),
    h("p", { text: BROWSER_DOES_NOT_SOLVE }),
    h("p", { text: "三份工况只组合已经授权的因素，假定值写在命令行 case_factors 里。用工况按钮切换 apply-case 夹具。方案列里的初态是套用前的方案，工况是套用后的派生方案。这不是单因素结论，也不是同时改高度和 LTAN 的方案差值。" }),
    h("p", { text: `${GEOMETRY_AUTHORITY_NOTE} ${VIEWPORT_LIGHT_NOTE}` }),
    h("p", { text: "公开登记、assumed 和 simulated 在这一屏都保持未验证。simulated 不进入验证参考。" }),
    h("p", { text: "地影参考是 sat reference-eclipse 的原文。它不是三十个授权因素之一，也不是三个命名工况之一。权威地影时长仍是圆柱本影。参考圆锥本影单独标记，不写回光照、地影或能量账。浏览器不重算。" }),
    h("p", { text: "发射约束在方案对照的下一层，锚点是 #launch。页面只显示已经发表的质量、包络、入轨假定和一致性结论。浏览器不求解运载能力，不重算入轨，也不改写轨道高度或 LTAN。" }),
    h("p", { text: "已发表线性导热网络在方案对照的下一层，锚点是 #conductance-network。页面只显示 Go 已经写出的方案对照。它不是第三十一个授权因素。浏览器不解这个网络，也不把样本瓦特写入轨道账。" }),
    h("p", { text: "星间视线在方案对照的下一层，锚点是 #isl。页面只显示已经发表的轨道正午距离和地球遮挡。浏览器不求解视线、距离或遮挡，也不根据星历目录预测下一次建链。" }),
    h("p", { text: "验证清单在依据的下一层，锚点是 #validation。页面只显示已经发表的台账。模型输出仍是仿真，科学状态仍是未验证。参考测量、误差和不确定度保持缺失。浏览器不计算误差、残差或验证。SAT-REQ-007 未满足，阶段 F 未退出。" }),
    h("p", { text: "多方案权衡汇总在 #compare 里，读取 Go 预计算的 batch-compare.json。页面只显示四套冻结预设方案已经发表的高度、升交点地方时 LTAN、日照分数、地影时长、发电、母线负载、功率裕度、地影结论和温度包络。浏览器不重算，不排名。缺值保持 missing。SAT-REQ-007: not_satisfied。Stage F: not_met。" }),
    h("p", { text: "参数扫频预览在 #compare 里，读取 Go 预计算的 sweep-altitude.json 与 sweep-ltan.json。页面只显示方案 A 沿轨道高度或升交点地方时 LTAN 已经发表的日照分数、地影时长、发电、母线负载、功率裕度、地影结论和温度包络。趋势图只映射这些已发表点位。浏览器不重算，不排名。缺值保持 missing。SAT-REQ-007: not_satisfied。Stage F: not_met。" }),
    h("p", { text: "二维权衡矩阵在 #compare 里，读取 Go 预计算的 sweep-grid-altitude-ltan.json。页面只显示方案 A 在轨道高度 × 升交点地方时 LTAN 网格上已经发表的日照分数、地影时长、功率裕度和本体/帆板温度包络低值。浏览器不重算，不排名。缺值保持 missing。SAT-REQ-007: not_satisfied。Stage F: not_met。" }),
    h("p", { text: "顶栏「冻结基线与已加载夹具」只读列出方案 A / 方案 B 的冻结身份、三十项授权因素，以及主对照、batch-compare.json、sweep-altitude.json、sweep-ltan.json、sweep-grid-altitude-ltan.json 的已加载、待读取或读取失败。浏览器不重算。" }),
    h("p", { text: "打开后第一屏只有四张根卡：区域成像、方案对照、依据、方案几何。点开一枝后路径更新，子卡换上，最多三层。Escape 返回上一层。区域成像里是区域、过境和这趟母线。过境是这一次已发表的访问，不是根据星历目录预测的下次过境，再进一层才是五拍播放。这趟母线的瓦特是稳住中点相对巡航姿态，不是轨道平均账本，不加入 power_margin_w，也不是方案级地影能量或温度包络。覆盖与重访在区域成像的下一层，锚点是 #coverage，打开后才读取已经发表的结论。浏览器不求解覆盖，不重算重访。方案对照里是功率裕度、地影能量和温度包络，只改一项和工况排在后面。轨道高度和升交点地方时 LTAN 仍是方案输入。" }),
    h("p", { text: "成像过境播放 Go 的采样，不另解轨道、姿态或成像几何。稳住中点的数字不是轨道平均账本。" }),
    h("p", { text: "适用域每一行是命令行 domain 段的原文。这是工程记录，不是领域评审通过。" }),
    metaList([
      ["model_id", compare.modelId],
      ["scientific_status", compare.scientificStatus],
      ["output_marking", compare.outputMarking],
      ["node_kind", compare.nodeKind],
      ["beta_mapping", compare.betaMapping],
      ["difference_class", compare.differenceClass],
      ["single_factor", compare.singleFactor],
      ["changed_inputs", changed],
    ]),
  ]);
  host.append(body);
}

function metaList(entries: [string, string][]): HTMLDListElement {
  const list = h("dl", { className: "meta" });
  for (const [term, value] of entries) {
    list.append(h("dt", { text: term }), h("dd", { text: value }));
  }
  return list;
}
