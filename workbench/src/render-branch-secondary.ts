import { failedShell, setShellStatus } from "./render-shell.ts";
import { SECONDARY_AUDIT_FAILED_TEXT, SECONDARY_AUDIT_LOADING_TEXT } from "./render-texts.ts";
import type { BranchRuntime } from "./render-branch-shared.ts";
import type { WorkbenchBranch } from "./render-branch-types.ts";

export interface SecondaryBranchLoaders {
  loadSecondaryAudit: () => Promise<typeof import("./render-secondary.ts")>;
}

export function attachSecondaryBranch(
  runtime: BranchRuntime,
  loaders: SecondaryBranchLoaders,
): Pick<
  WorkbenchBranch,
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
  const { host, nodes } = runtime;

  return {
    armLaunch: () => {
      setShellStatus(nodes.launchNode, "launch-status", "正在读取发射约束原文…");
    },
    fillLaunch: async (text) => {
      setShellStatus(nodes.launchNode, "launch-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loaders.loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.launchLoaded(text);
      const index = host.views.launch.indexOf(nodes.launchNode);
      nodes.launchNode.replaceWith(built);
      nodes.launchNode = built;
      if (index >= 0) host.views.launch[index] = built;
    },
    failLaunch: (message, retry) => {
      const built = failedShell("launch", "发射约束", message, "card-span-6", retry);
      const index = host.views.launch.indexOf(nodes.launchNode);
      nodes.launchNode.replaceWith(built);
      nodes.launchNode = built;
      if (index >= 0) host.views.launch[index] = built;
    },
    armCoverage: () => {
      setShellStatus(nodes.coverageNode, "coverage-status", "正在读取覆盖与重访原文…");
    },
    fillCoverage: async (text) => {
      setShellStatus(nodes.coverageNode, "coverage-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loaders.loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.coverageLoaded(text);
      const index = host.views.coverage.indexOf(nodes.coverageNode);
      nodes.coverageNode.replaceWith(built);
      nodes.coverageNode = built;
      if (index >= 0) host.views.coverage[index] = built;
    },
    failCoverage: (message, retry) => {
      const built = failedShell("coverage", "覆盖与重访", message, "card-span-6", retry);
      const index = host.views.coverage.indexOf(nodes.coverageNode);
      nodes.coverageNode.replaceWith(built);
      nodes.coverageNode = built;
      if (index >= 0) host.views.coverage[index] = built;
    },
    armNetwork: () => {
      setShellStatus(nodes.networkNode, "network-status", "正在读取导热网络对照…");
    },
    fillNetwork: async (text) => {
      setShellStatus(nodes.networkNode, "network-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loaders.loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.networkLoaded(text);
      const index = host.views["conductance-network"].indexOf(nodes.networkNode);
      nodes.networkNode.replaceWith(built);
      nodes.networkNode = built;
      if (index >= 0) host.views["conductance-network"][index] = built;
    },
    failNetwork: (message, retry) => {
      const built = failedShell("conductance-network", "导热网络", message, "card-span-6", retry);
      const index = host.views["conductance-network"].indexOf(nodes.networkNode);
      nodes.networkNode.replaceWith(built);
      nodes.networkNode = built;
      if (index >= 0) host.views["conductance-network"][index] = built;
    },
    armISL: () => {
      setShellStatus(nodes.islNode, "isl-status", "正在读取星间视线原文…");
    },
    fillISL: async (text) => {
      setShellStatus(nodes.islNode, "isl-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loaders.loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.islLoaded(text);
      const index = host.views.isl.indexOf(nodes.islNode);
      nodes.islNode.replaceWith(built);
      nodes.islNode = built;
      if (index >= 0) host.views.isl[index] = built;
    },
    failISL: (message, retry) => {
      const built = failedShell("isl", "星间视线", message, "card-span-6", retry);
      const index = host.views.isl.indexOf(nodes.islNode);
      nodes.islNode.replaceWith(built);
      nodes.islNode = built;
      if (index >= 0) host.views.isl[index] = built;
    },
    armValidation: () => {
      setShellStatus(nodes.validationNode, "validation-status", "正在读取验证清单原文…");
    },
    fillValidation: async (text) => {
      setShellStatus(nodes.validationNode, "validation-status", SECONDARY_AUDIT_LOADING_TEXT);
      let audit: typeof import("./render-secondary.ts");
      try {
        audit = await loaders.loadSecondaryAudit();
      } catch {
        throw new Error(SECONDARY_AUDIT_FAILED_TEXT);
      }
      const built = audit.validationLoaded(text);
      const index = host.views.validation.indexOf(nodes.validationNode);
      nodes.validationNode.replaceWith(built);
      nodes.validationNode = built;
      if (index >= 0) host.views.validation[index] = built;
    },
    failValidation: (message, retry) => {
      const built = failedShell("validation", "验证清单", message, "card-span-6", retry);
      const index = host.views.validation.indexOf(nodes.validationNode);
      nodes.validationNode.replaceWith(built);
      nodes.validationNode = built;
      if (index >= 0) host.views.validation[index] = built;
    },
  };
}
