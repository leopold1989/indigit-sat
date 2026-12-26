import { publicUrl } from "./load-fixture.ts";
import {
  accessPlaceholder,
  detailPlaceholder,
  imagingPlaceholder,
} from "./render-placeholders.ts";
import { failedShell, setShellStatus } from "./render-shell.ts";
import {
  ACCESS_VIEWS_FAILED_TEXT,
  ACCESS_VIEWS_LOADING_TEXT,
  DETAIL_VIEWS_FAILED_TEXT,
  DETAIL_VIEWS_LOADING_TEXT,
} from "./render-texts.ts";
import type { BranchRuntime } from "./render-branch-shared.ts";
import type { WorkbenchBranch } from "./render-branch-types.ts";

export interface DetailBranchLoaders {
  loadDetailViews: () => Promise<typeof import("./render-detail-views.ts")>;
  loadRenderAccess: () => Promise<typeof import("./render-access.ts")>;
}

export function attachDetailBranch(
  runtime: BranchRuntime,
  loaders: DetailBranchLoaders,
): Pick<
  WorkbenchBranch,
  | "ensureDetailViews"
  | "detailViewsMounted"
  | "ensureAccessViews"
  | "accessViewsMounted"
  | "armAccess"
  | "fillAccess"
  | "failAccess"
  | "armReference"
  | "fillReference"
  | "failReference"
> {
  const { host, compare, nodes, replaceViewChild, replacePlayback } = runtime;
  let detailViewsReady = false;
  let detailViewsJob: Promise<void> | undefined;
  let accessViewsReady = false;
  let accessViewsJob: Promise<void> | undefined;

  const markDetailPlaceholders = (message: string, kind: "loading" | "error"): void => {
    const retry = kind === "error"
      ? (): void => {
          detailViewsJob = undefined;
          void ensureDetailViews().catch(() => undefined);
        }
      : undefined;
    const next = (id: string, title: string, span: "card-span-3" | "card-span-6"): HTMLElement =>
      kind === "error"
        ? failedShell(id, title, message, span, retry)
        : detailPlaceholder(id, title, message, span, "loading");
    const nextSchemes = next("schemes", "冻结方案", "card-span-6");
    const nextWorkspace = next("workspace", "工作区", "card-span-6");
    const nextModel = next("model", "模型层级", "card-span-3");
    const nextNotes = next("notes", "命令行注释", "card-span-6");
    const nextGeometry = next("geometry", "方案几何", "card-span-6");
    const nextEvidence = next("evidence", "证据", "card-span-3");
    const nextProvenance = next("provenance", "来源", "card-span-3");
    const nextImaging = imagingPlaceholder(message, kind, retry);
    replaceViewChild("compare", nodes.schemes, nextSchemes);
    replaceViewChild("records", nodes.workspace, nextWorkspace);
    replaceViewChild("records", nodes.modelCard, nextModel);
    replaceViewChild("records", nodes.notesCard, nextNotes);
    replaceViewChild("geometry", nodes.geometry, nextGeometry);
    replaceViewChild("basis", nodes.evidenceSection, nextEvidence);
    replaceViewChild("basis", nodes.provenanceSection, nextProvenance);
    replaceViewChild("imaging", nodes.imagingTrades, nextImaging);
    nodes.schemes = nextSchemes;
    nodes.workspace = nextWorkspace;
    nodes.modelCard = nextModel;
    nodes.notesCard = nextNotes;
    nodes.geometry = nextGeometry;
    nodes.evidenceSection = nextEvidence;
    nodes.provenanceSection = nextProvenance;
    nodes.imagingTrades = nextImaging;
  };

  const ensureDetailViews = (): Promise<void> => {
    if (detailViewsReady) return Promise.resolve();
    if (detailViewsJob !== undefined) return detailViewsJob;
    markDetailPlaceholders(DETAIL_VIEWS_LOADING_TEXT, "loading");
    detailViewsJob = loaders.loadDetailViews()
      .then((mod) => {
        const built = mod.buildDetailViews(host.fixture, compare);
        const nextImaging = mod.buildImagingTrades(host.access);
        replaceViewChild("compare", nodes.schemes, built.schemes);
        replaceViewChild("records", nodes.workspace, built.workspace);
        replaceViewChild("records", nodes.modelCard, built.modelCard);
        replaceViewChild("records", nodes.notesCard, built.notesCard);
        replaceViewChild("geometry", nodes.geometry, built.geometry);
        replaceViewChild("basis", nodes.evidenceSection, built.evidenceSection);
        replaceViewChild("basis", nodes.provenanceSection, built.provenanceSection);
        replaceViewChild("imaging", nodes.imagingTrades, nextImaging);
        nodes.schemes = built.schemes;
        nodes.workspace = built.workspace;
        nodes.modelCard = built.modelCard;
        nodes.notesCard = built.notesCard;
        nodes.geometry = built.geometry;
        nodes.evidenceSection = built.evidenceSection;
        nodes.provenanceSection = built.provenanceSection;
        nodes.imagingTrades = nextImaging;
        nodes.geometryExportHost = built.geometryExportHost;
        nodes.provenanceExportHost = built.provenanceExportHost;
        nodes.gltfMounts = [built.mountA, built.mountB];
        nodes.provenanceExportItems.splice(0, nodes.provenanceExportItems.length, ...built.provenance);
        nodes.caseNav = built.caseNav;
        nodes.factorNav = built.factorNav;
        detailViewsReady = true;
        host.fillWorkspaceNav();
        host.openFold(location.hash);
        host.syncExport(location.hash);
      })
      .catch((error: unknown) => {
        detailViewsJob = undefined;
        markDetailPlaceholders(DETAIL_VIEWS_FAILED_TEXT, "error");
        throw error instanceof Error ? error : new Error(DETAIL_VIEWS_FAILED_TEXT);
      });
    return detailViewsJob;
  };

  const failAccessViews = (): void => {
    const retry = (): void => {
      accessViewsJob = undefined;
      void ensureAccessViews();
    };
    replacePlayback(failedShell("access", "成像过境", ACCESS_VIEWS_FAILED_TEXT, "card-span-6", retry));
    nodes.accessPlayback = null;
  };

  const ensureAccessViews = (): Promise<void> => {
    if (accessViewsReady) return Promise.resolve();
    if (accessViewsJob !== undefined) return accessViewsJob;
    replacePlayback(accessPlaceholder(ACCESS_VIEWS_LOADING_TEXT, "loading"));
    accessViewsJob = loaders.loadRenderAccess()
      .then((mod) => {
        if (host.access.ok) {
          const built = mod.renderAccessSection(
            host.access.doc,
            publicUrl(`fixtures/${host.access.doc.scheme_id}.gltf`),
            JSON.parse(host.access.text) as unknown,
          );
          replacePlayback(built.section);
          nodes.accessPlayback = { mount: built.mount, doc: host.access.doc };
        } else {
          replacePlayback(mod.renderAccessError(host.access.message));
          nodes.accessPlayback = null;
        }
        accessViewsReady = true;
      })
      .catch(() => {
        accessViewsJob = undefined;
        failAccessViews();
      });
    return accessViewsJob;
  };

  return {
    ensureDetailViews,
    detailViewsMounted: () => detailViewsReady,
    ensureAccessViews,
    accessViewsMounted: () => accessViewsReady,
    armAccess: () => {
      setShellStatus(nodes.accessNode, "access-status", "正在读取成像访问原文…");
    },
    fillAccess: async (doc, gltfUrl) => {
      await ensureAccessViews();
      const mod = await loaders.loadRenderAccess();
      const built = mod.renderAccessSection(doc, gltfUrl);
      replacePlayback(built.section);
      nodes.accessPlayback = { mount: built.mount, doc };
      return built.mount;
    },
    failAccess: async (message) => {
      const mod = await loaders.loadRenderAccess().catch(() => undefined);
      const built = mod === undefined
        ? failedShell("access", "成像过境", message, "card-span-6")
        : mod.renderAccessError(message);
      replacePlayback(built);
      nodes.accessPlayback = null;
    },
    armReference: () => {
      setShellStatus(nodes.referenceNode, "reference-status", "正在读取地影参考原文…");
    },
    fillReference: async (text) => {
      let detail: typeof import("./render-detail-views.ts");
      try {
        detail = await loaders.loadDetailViews();
      } catch {
        throw new Error(DETAIL_VIEWS_FAILED_TEXT);
      }
      const built = detail.referenceLoaded(text);
      const index = host.views.records.indexOf(nodes.referenceNode);
      nodes.referenceNode.replaceWith(built);
      nodes.referenceNode = built;
      if (index >= 0) host.views.records[index] = built;
    },
    failReference: async (message) => {
      let built: HTMLElement;
      try {
        const detail = await loaders.loadDetailViews();
        built = detail.referenceFailed(message);
      } catch {
        built = failedShell("reference-eclipse", "地影参考", message, "card-span-3");
      }
      const index = host.views.records.indexOf(nodes.referenceNode);
      nodes.referenceNode.replaceWith(built);
      nodes.referenceNode = built;
      if (index >= 0) host.views.records[index] = built;
    },
  };
}
