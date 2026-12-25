import { caseKeyFromHash, factorKeyFromHash } from "./audit-keys.ts";
import { hashRouteId } from "./ui/hash-route.ts";

/** 树最多三层：根、子卡、再进一层。 */
export type TreeView = "root" | "imaging" | "playback" | "compare" | "records" | "basis" | "geometry" | "launch" | "coverage" | "conductance-network" | "isl" | "validation";

const TREE_VIEWS: readonly TreeView[] = ["root", "imaging", "playback", "compare", "records", "basis", "geometry", "launch", "coverage", "conductance-network", "isl", "validation"];

export function isTreeView(value: string | undefined): value is TreeView {
  return value !== undefined && (TREE_VIEWS as readonly string[]).includes(value);
}

export interface TreeCrumb {
  view: TreeView;
  label: string;
}

/** 空哈希停在四张根卡。深链接把树展到对应节点。 */
/** `#compare` 专属对照表、参数差异与扫频。`#factors` 等对照层深链接不在此列。 */
export function hashNeedsCompareLead(hash: string): boolean {
  const id = hashRouteId(hash);
  return id === "compare" || id === "eclipse-energy" || id === "temperature";
}

export function treeViewFromHash(hash: string): TreeView {
  const id = hashRouteId(hash);
  if (id === "access") return "playback";
  if (id === "access-region" || id === "access-pass" || id === "access-bus") return "imaging";
  if (id === "coverage") return "coverage";
  if (id === "provenance" || id === "evidence") return "basis";
  if (id === "validation") return "validation";
  if (id === "geometry") return "geometry";
  if (id === "launch") return "launch";
  if (id === "conductance-network") return "conductance-network";
  if (id === "isl") return "isl";
  if (id === "ledger" || id === "reference-eclipse" || id === "unchanged" || id === "domains" || id === "refinement") return "records";
  if (
    id === "compare" ||
    id === "eclipse-energy" ||
    id === "temperature" ||
    id === "schemes" ||
    id === "factors" ||
    id === "cases"
  ) {
    return "compare";
  }
  if (factorKeyFromHash(hash) !== undefined || caseKeyFromHash(hash) !== undefined) return "compare";
  return "root";
}

export function treeParent(view: TreeView): TreeView {
  switch (view) {
    case "playback":
    case "coverage":
      return "imaging";
    case "records":
    case "launch":
    case "conductance-network":
    case "isl":
      return "compare";
    case "validation":
      return "basis";
    case "imaging":
    case "compare":
    case "basis":
    case "geometry":
      return "root";
    case "root":
      return "root";
  }
}

/** 点开一枝时写进地址栏的哈希。根层不带哈希，导出仍是主对照。 */
export function treeHash(view: TreeView): string {
  switch (view) {
    case "root":
      return "";
    case "imaging":
      return "#access-region";
    case "playback":
      return "#access";
    case "coverage":
      return "#coverage";
    case "compare":
      return "#compare";
    case "records":
      return "#ledger";
    case "basis":
      return "#provenance";
    case "geometry":
      return "#geometry";
    case "launch":
      return "#launch";
    case "conductance-network":
      return "#conductance-network";
    case "isl":
      return "#isl";
    case "validation":
      return "#validation";
  }
}

export function treeCrumbs(view: TreeView): TreeCrumb[] {
  const root: TreeCrumb = { view: "root", label: "工作台" };
  switch (view) {
    case "root":
      return [root];
    case "imaging":
      return [root, { view: "imaging", label: "区域成像" }];
    case "playback":
      return [root, { view: "imaging", label: "区域成像" }, { view: "playback", label: "过境" }];
    case "coverage":
      return [root, { view: "imaging", label: "区域成像" }, { view: "coverage", label: "覆盖与重访" }];
    case "compare":
      return [root, { view: "compare", label: "方案对照" }];
    case "records":
      return [root, { view: "compare", label: "方案对照" }, { view: "records", label: "账本与记录" }];
    case "launch":
      return [root, { view: "compare", label: "方案对照" }, { view: "launch", label: "发射约束" }];
    case "conductance-network":
      return [root, { view: "compare", label: "方案对照" }, { view: "conductance-network", label: "导热网络" }];
    case "isl":
      return [root, { view: "compare", label: "方案对照" }, { view: "isl", label: "星间视线" }];
    case "basis":
      return [root, { view: "basis", label: "依据" }];
    case "validation":
      return [root, { view: "basis", label: "依据" }, { view: "validation", label: "验证清单" }];
    case "geometry":
      return [root, { view: "geometry", label: "方案几何" }];
  }
}
