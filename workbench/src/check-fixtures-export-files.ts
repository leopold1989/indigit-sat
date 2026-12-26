import { expect, fixtures } from "./check-fixtures-shared.ts";
import { ACCESS_EXPORT_FILE, ACCESS_EXPORT_IDS, CASE_EXPORT_FILES, COMPARE_EXPORT_FILE, CONDUCTANCE_NETWORK_EXPORT_FILE, COVERAGE_EXPORT_FILE, FACTOR_EXPORT_FILES, ISL_EXPORT_FILE, LAUNCH_EXPORT_FILE, REFERENCE_EXPORT_FILE, VALIDATION_EXPORT_FILE, currentNavHref, exportControlName, exportControlText, exportFile, exportViewFromHash, loadedExportFromFixture } from "./export-view.ts";
import { CASE_VIEWS, FACTOR_VIEWS } from "./partition.ts";
import type { DisplayFixture } from "./types.ts";
import { readFileSync } from "node:fs";
import { join } from "node:path";

export function runCheckFixturesExportPayloadFiles(fixture: DisplayFixture): void {
  const accessText = readFileSync(join(fixtures, ACCESS_EXPORT_FILE), "utf8");
  const accessBytes = readFileSync(join(fixtures, ACCESS_EXPORT_FILE));
  const referenceText = readFileSync(join(fixtures, REFERENCE_EXPORT_FILE), "utf8");
  const loaded = loadedExportFromFixture(fixture, accessText, referenceText);
  expect(loaded.compareText === fixture.cli_text, "导出主对照没有使用已加载的命令行原文");
  expect(exportViewFromHash("").kind === "compare" && exportViewFromHash("#compare").kind === "compare", "主对照锚点没有导出主对照");
  expect(exportViewFromHash("#ledger").kind === "compare" && exportViewFromHash("#temperature").kind === "compare", "主对照分区被当成了另一份夹具");
  expect(exportViewFromHash("#factors").kind === "compare" && exportViewFromHash("#cases").kind === "compare", "分区标题被当成了单因素或工况");
  const compareFile = exportFile({ kind: "compare" }, loaded);
  expect(compareFile?.filename === COMPARE_EXPORT_FILE && compareFile.body === readFileSync(join(fixtures, COMPARE_EXPORT_FILE), "utf8"), "主对照导出与 compare.txt 不一致");
  expect(compareFile !== undefined && compareFile.body.includes("scientific_status: unverified") && compareFile.body.includes("output_marking: simulated"), "主对照导出丢掉了未验证或 simulated 标记");
  expect(compareFile?.mediaType === "text/plain", "主对照导出的类型不对");
  expect(Buffer.from(compareFile?.body ?? "", "utf8").equals(readFileSync(join(fixtures, COMPARE_EXPORT_FILE))), "主对照导出字节与夹具文件不一致");

  expect(Object.keys(FACTOR_EXPORT_FILES).length === FACTOR_VIEWS.length, "单因素导出没有覆盖全部因素");
  for (const view of FACTOR_VIEWS) {
    const filename = FACTOR_EXPORT_FILES[view.key];
    const disk = readFileSync(join(fixtures, filename));
    const text = disk.toString("utf8");
    const hashed = exportViewFromHash(`#factor-${view.key}`);
    expect(hashed.kind === "factor" && hashed.key === view.key, `${view.key} 的锚点没有指向这一单因素`);
    const file = exportFile({ kind: "factor", key: view.key }, loaded);
    expect(file?.filename === filename && file.body === text && file.body === fixture.factors[view.key].cli_text, `${view.key} 导出与已发表夹具不一致`);
    expect(file !== undefined && Buffer.from(file.body, "utf8").equals(disk), `${view.key} 导出字节与夹具文件不一致`);
    expect(exportControlName({ kind: "factor", key: view.key }).includes(view.label), `${view.key} 的导出控件没有可访问名称`);
    expect(currentNavHref({ kind: "factor", key: view.key }) === `#factor-${view.key}`, `${view.key} 的当前项链接不对`);
  }
  expect(FACTOR_EXPORT_FILES.battery_capacity === "compare-battery.txt", "蓄电池导出改用了新文件名");
  expect(FACTOR_EXPORT_FILES.radiator_area === "compare-radiator.txt", "散热面积导出改用了新文件名");

  for (const view of CASE_VIEWS) {
    const filename = CASE_EXPORT_FILES[view.key];
    const disk = readFileSync(join(fixtures, filename));
    const text = disk.toString("utf8");
    const hashed = exportViewFromHash(`#case-${view.key}`);
    expect(hashed.kind === "case" && hashed.key === view.key, `${view.key} 的锚点没有指向这一工况`);
    const file = exportFile({ kind: "case", key: view.key }, loaded);
    expect(file?.filename === filename && file.body === text && file.body === fixture.cases[view.key].cli_text, `${view.key} 导出与已发表夹具不一致`);
    expect(file !== undefined && Buffer.from(file.body, "utf8").equals(disk), `${view.key} 导出字节与夹具文件不一致`);
    expect(exportControlText({ kind: "case", key: view.key }).includes(view.label), `${view.key} 的导出按钮没有名称`);
  }

  const accessView = exportViewFromHash("#access");
  expect(accessView.kind === "access", "成像过境锚点不对");
  for (const id of ACCESS_EXPORT_IDS) {
    expect(exportViewFromHash(`#${id}`).kind === "access", `${id} 没有导出成像过境原文`);
    expect(currentNavHref({ kind: "access" }, `#${id}`) === `#${id}`, `${id} 的当前项没有跟着哈希`);
  }
  const accessFile = exportFile({ kind: "access" }, loaded);
  const reserialized = JSON.stringify(JSON.parse(accessText));
  expect(accessText !== reserialized, "成像 JSON 夹具应保留原文空白，测试才能发现重新序列化");
  expect(accessFile?.filename === ACCESS_EXPORT_FILE && accessFile.mediaType === "application/json" && accessFile.body === accessText, "成像过境导出与 imaging-access.json 不一致");
  expect(accessFile !== undefined && Buffer.from(accessFile.body, "utf8").equals(accessBytes), "成像过境导出字节与夹具文件不一致");
  expect(exportFile({ kind: "access" }, { ...loaded, accessText: undefined }) === undefined, "成像夹具缺失时仍导出了内容");

  const referenceView = exportViewFromHash("#reference-eclipse");
  expect(referenceView.kind === "reference-eclipse", "地影参考锚点不对");
  const referenceFile = exportFile({ kind: "reference-eclipse" }, loaded);
  expect(referenceFile?.filename === REFERENCE_EXPORT_FILE && referenceFile.body === referenceText, "地影参考导出与 reference-eclipse.txt 不一致");
  expect(referenceFile !== undefined && Buffer.from(referenceFile.body, "utf8").equals(readFileSync(join(fixtures, REFERENCE_EXPORT_FILE))), "地影参考导出字节与夹具文件不一致");
  expect(exportFile({ kind: "reference-eclipse" }, { ...loaded, referenceText: undefined }) === undefined, "地影参考缺失时仍导出了内容");
  const launchDisk = readFileSync(join(fixtures, LAUNCH_EXPORT_FILE));
  const launchBody = launchDisk.toString("utf8");
  expect(exportViewFromHash("#launch").kind === "launch", "发射约束锚点被当成了主对照");
  expect(exportViewFromHash("#compare").kind === "compare" && exportViewFromHash("#ledger").kind === "compare", "主对照锚点被改成了发射约束");
  const launchFile = exportFile({ kind: "launch" }, { ...loaded, launchText: launchBody });
  expect(launchFile?.filename === LAUNCH_EXPORT_FILE && launchFile.body === launchBody, "发射约束导出与 launch-constraint.txt 不一致");
  expect(launchFile !== undefined && Buffer.from(launchFile.body, "utf8").equals(launchDisk), "发射约束导出字节与夹具文件不一致");
  expect(exportFile({ kind: "launch" }, { ...loaded, launchText: undefined }) === undefined, "发射约束缺失时仍导出了内容");
  expect(exportControlText({ kind: "launch" }) === "导出发射约束" && exportControlName({ kind: "launch" }).includes("launch-constraint"), "发射约束导出控件没有写明原文");
  expect(currentNavHref({ kind: "launch" }) === "#launch", "发射约束的当前项链接不对");
  const coverageDisk = readFileSync(join(fixtures, COVERAGE_EXPORT_FILE));
  const coverageBody = coverageDisk.toString("utf8");
  expect(exportViewFromHash("#coverage").kind === "coverage", "覆盖锚点被当成了主对照或成像过境");
  expect(exportViewFromHash("#access").kind === "access" && exportViewFromHash("#access-region").kind === "access" && exportViewFromHash("#compare").kind === "compare", "已有导出锚点被改成了覆盖");
  const coverageFile = exportFile({ kind: "coverage" }, { ...loaded, coverageText: coverageBody });
  expect(coverageFile?.filename === COVERAGE_EXPORT_FILE && coverageFile.body === coverageBody, "覆盖导出与 coverage.txt 不一致");
  expect(coverageFile !== undefined && Buffer.from(coverageFile.body, "utf8").equals(coverageDisk), "覆盖导出字节与夹具文件不一致");
  expect(exportFile({ kind: "coverage" }, { ...loaded, coverageText: undefined }) === undefined, "覆盖夹具缺失时仍导出了内容");
  expect(exportControlText({ kind: "coverage" }) === "导出覆盖与重访" && exportControlName({ kind: "coverage" }).includes("coverage"), "覆盖导出控件没有写明原文");
  expect(currentNavHref({ kind: "coverage" }) === "#coverage", "覆盖的当前项链接不对");
  const networkDisk = readFileSync(join(fixtures, CONDUCTANCE_NETWORK_EXPORT_FILE));
  const networkBody = networkDisk.toString("utf8");
  expect(exportViewFromHash("#conductance-network").kind === "conductance-network", "导热网络锚点被当成了主对照");
  const networkFile = exportFile({ kind: "conductance-network" }, { ...loaded, networkText: networkBody });
  expect(networkFile?.filename === CONDUCTANCE_NETWORK_EXPORT_FILE && networkFile.body === networkBody, "导热网络导出与 compare-conductance-network.txt 不一致");
  expect(networkFile !== undefined && Buffer.from(networkFile.body, "utf8").equals(networkDisk), "导热网络导出字节与夹具文件不一致");
  expect(exportFile({ kind: "conductance-network" }, { ...loaded, networkText: undefined }) === undefined, "导热网络缺失时仍导出了内容");
  expect(exportControlText({ kind: "conductance-network" }) === "导出导热网络" && exportControlName({ kind: "conductance-network" }).includes("compare-conductance-network"), "导热网络导出控件没有写明原文");
  expect(currentNavHref({ kind: "conductance-network" }) === "#conductance-network", "导热网络的当前项链接不对");
  const islDisk = readFileSync(join(fixtures, ISL_EXPORT_FILE));
  const islBody = islDisk.toString("utf8");
  expect(exportViewFromHash("#isl").kind === "isl", "星间视线锚点被当成了主对照");
  expect(exportViewFromHash("#compare").kind === "compare" && exportViewFromHash("#launch").kind === "launch", "已有导出锚点被改成了星间视线");
  const islFile = exportFile({ kind: "isl" }, { ...loaded, islText: islBody });
  expect(islFile?.filename === ISL_EXPORT_FILE && islFile.body === islBody, "星间视线导出与 isl.txt 不一致");
  expect(islFile !== undefined && Buffer.from(islFile.body, "utf8").equals(islDisk), "星间视线导出字节与夹具文件不一致");
  expect(exportFile({ kind: "isl" }, { ...loaded, islText: undefined }) === undefined, "星间视线缺失时仍导出了内容");
  expect(exportControlText({ kind: "isl" }) === "导出星间视线" && exportControlName({ kind: "isl" }).includes("isl"), "星间视线导出控件没有写明原文");
  expect(currentNavHref({ kind: "isl" }) === "#isl", "星间视线的当前项链接不对");
  const validationDisk = readFileSync(join(fixtures, VALIDATION_EXPORT_FILE));
  const validationBody = validationDisk.toString("utf8");
  expect(exportViewFromHash("#validation").kind === "validation", "验证清单锚点被当成了主对照");
  expect(exportViewFromHash("#provenance").kind === "compare" && exportViewFromHash("#evidence").kind === "compare", "来源或证据被改成了验证清单导出");
  const validationFile = exportFile({ kind: "validation" }, { ...loaded, validationText: validationBody });
  expect(validationFile?.filename === VALIDATION_EXPORT_FILE && validationFile.body === validationBody, "验证清单导出与 validation-record.txt 不一致");
  expect(validationFile !== undefined && Buffer.from(validationFile.body, "utf8").equals(validationDisk), "验证清单导出字节与夹具文件不一致");
  expect(exportFile({ kind: "validation" }, { ...loaded, validationText: undefined }) === undefined, "验证清单缺失时仍导出了内容");
  expect(exportControlText({ kind: "validation" }) === "导出验证清单" && exportControlName({ kind: "validation" }).includes("validation-record"), "验证清单导出控件没有写明原文");
  expect(currentNavHref({ kind: "validation" }) === "#validation", "验证清单的当前项链接不对");
  expect(currentNavHref({ kind: "compare" }) === "#compare" && currentNavHref({ kind: "access" }) === "#access" && currentNavHref({ kind: "reference-eclipse" }) === "#reference-eclipse", "主对照、成像过境或地影参考的当前项链接不对");
  expect(exportControlName({ kind: "compare" }).includes("命令行原文") && exportControlName({ kind: "access" }).includes("JSON") && exportControlName({ kind: "reference-eclipse" }).includes("地影参考"), "导出控件的可访问名称没有写明夹具种类");

}