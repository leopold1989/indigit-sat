import type { AccessDocument } from "./parse-access.ts";
import { failedShell, setShellStatus } from "./render-shell.ts";
import type { WorkbenchView } from "./render-types.ts";
import type { WorkbenchViewHost } from "./render-view-types.ts";

/** 次级审计与成像过境的装填、失败与状态行。只呈现已发表原文。 */

export function workbenchViewSecondary(
  host: WorkbenchViewHost,
): Pick<
  WorkbenchView,
  | "armAccess"
  | "fillAccess"
  | "failAccess"
  | "armReference"
  | "fillReference"
  | "failReference"
  | "armLaunch"
  | "fillLaunch"
  | "failLaunch"
  | "armCoverage"
  | "fillCoverage"
  | "failCoverage"
  | "armNetwork"
  | "fillNetwork"
  | "failNetwork"
  | "armISL"
  | "fillISL"
  | "failISL"
  | "armValidation"
  | "fillValidation"
  | "failValidation"
> {
  const { nodes, views, ensureBranch } = host;
  return {
    armAccess: () => {
      setShellStatus(nodes.accessNode, "access-status", "正在读取成像访问原文…");
    },
    fillAccess: async (doc: AccessDocument, gltfUrl: string) => {
      const mod = await ensureBranch();
      return mod.fillAccess(doc, gltfUrl);
    },
    failAccess: async (message) => {
      const mod = await ensureBranch();
      await mod.failAccess(message);
    },
    armReference: () => {
      setShellStatus(nodes.referenceNode, "reference-status", "正在读取地影参考原文…");
    },
    fillReference: async (text) => {
      const mod = await ensureBranch();
      await mod.fillReference(text);
    },
    failReference: async (message) => {
      const mod = await ensureBranch();
      await mod.failReference(message);
    },
    armLaunch: () => {
      setShellStatus(nodes.launchNode, "launch-status", "正在读取发射约束原文…");
    },
    fillLaunch: async (text) => {
      const mod = await ensureBranch();
      await mod.fillLaunch(text);
    },
    failLaunch: (message, retry) => {
      const built = failedShell("launch", "发射约束", message, "card-span-6", retry);
      const index = views.launch.indexOf(nodes.launchNode);
      nodes.launchNode.replaceWith(built);
      nodes.launchNode = built;
      if (index >= 0) views.launch[index] = built;
    },
    armCoverage: () => {
      setShellStatus(nodes.coverageNode, "coverage-status", "正在读取覆盖与重访原文…");
    },
    fillCoverage: async (text) => {
      const mod = await ensureBranch();
      await mod.fillCoverage(text);
    },
    failCoverage: (message, retry) => {
      const built = failedShell("coverage", "覆盖与重访", message, "card-span-6", retry);
      const index = views.coverage.indexOf(nodes.coverageNode);
      nodes.coverageNode.replaceWith(built);
      nodes.coverageNode = built;
      if (index >= 0) views.coverage[index] = built;
    },
    armNetwork: () => {
      setShellStatus(nodes.networkNode, "network-status", "正在读取导热网络对照…");
    },
    fillNetwork: async (text) => {
      const mod = await ensureBranch();
      await mod.fillNetwork(text);
    },
    failNetwork: (message, retry) => {
      const built = failedShell("conductance-network", "导热网络", message, "card-span-6", retry);
      const index = views["conductance-network"].indexOf(nodes.networkNode);
      nodes.networkNode.replaceWith(built);
      nodes.networkNode = built;
      if (index >= 0) views["conductance-network"][index] = built;
    },
    armISL: () => {
      setShellStatus(nodes.islNode, "isl-status", "正在读取星间视线原文…");
    },
    fillISL: async (text) => {
      const mod = await ensureBranch();
      await mod.fillISL(text);
    },
    failISL: (message, retry) => {
      const built = failedShell("isl", "星间视线", message, "card-span-6", retry);
      const index = views.isl.indexOf(nodes.islNode);
      nodes.islNode.replaceWith(built);
      nodes.islNode = built;
      if (index >= 0) views.isl[index] = built;
    },
    armValidation: () => {
      setShellStatus(nodes.validationNode, "validation-status", "正在读取验证清单原文…");
    },
    fillValidation: async (text) => {
      const mod = await ensureBranch();
      await mod.fillValidation(text);
    },
    failValidation: (message, retry) => {
      const built = failedShell("validation", "验证清单", message, "card-span-6", retry);
      const index = views.validation.indexOf(nodes.validationNode);
      nodes.validationNode.replaceWith(built);
      nodes.validationNode = built;
      if (index >= 0) views.validation[index] = built;
    },
  };
}
