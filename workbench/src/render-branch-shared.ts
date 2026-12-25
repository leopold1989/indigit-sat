import type { TreeView } from "./tree.ts";
import type { WorkbenchBranchHost } from "./render-branch-types.ts";

export interface BranchRuntime {
  host: WorkbenchBranchHost;
  compare: WorkbenchBranchHost["fixture"]["compare"];
  nodes: WorkbenchBranchHost["nodes"];
  replaceViewChild: (view: TreeView, current: HTMLElement, next: HTMLElement) => void;
  replaceCompareChild: (current: HTMLElement, next: HTMLElement) => void;
  replaceRecordsChild: (current: HTMLElement, next: HTMLElement) => void;
  replacePlayback: (next: HTMLElement) => void;
  replaceCompareLead: (next: HTMLElement) => void;
  replaceLeadChild: (current: HTMLElement | null, built: HTMLElement) => HTMLElement;
}

export function createBranchRuntime(host: WorkbenchBranchHost): BranchRuntime {
  const nodes = host.nodes;

  const replaceViewChild = (view: TreeView, current: HTMLElement, next: HTMLElement): void => {
    const index = host.views[view].indexOf(current);
    current.replaceWith(next);
    if (index >= 0) host.views[view][index] = next;
  };

  const replaceCompareChild = (current: HTMLElement, next: HTMLElement): void => {
    replaceViewChild("compare", current, next);
  };

  const replaceRecordsChild = (current: HTMLElement, next: HTMLElement): void => {
    replaceViewChild("records", current, next);
  };

  const replacePlayback = (next: HTMLElement): void => {
    nodes.accessNode.replaceWith(next);
    nodes.accessNode = next;
    host.views.playback = [nodes.accessNode];
  };

  const replaceCompareLead = (next: HTMLElement): void => {
    const index = host.views.compare.indexOf(nodes.compareLeadNode);
    nodes.compareLeadNode.replaceWith(next);
    nodes.compareLeadNode = next;
    if (index >= 0) host.views.compare[index] = next;
  };

  const replaceLeadChild = (current: HTMLElement | null, built: HTMLElement): HTMLElement => {
    if (current !== null) current.replaceWith(built);
    return built;
  };

  return {
    host,
    compare: host.fixture.compare,
    nodes,
    replaceViewChild,
    replaceCompareChild,
    replaceRecordsChild,
    replacePlayback,
    replaceCompareLead,
    replaceLeadChild,
  };
}
