import { fetchFixtureText, publicUrl } from "./load-fixture.ts";
import type { WorkbenchView } from "./render.ts";
import {
  remountConductanceNetworkExportBar,
  remountCoverageExportBar,
  remountISLExportBar,
  remountLaunchExportBar,
  remountReferenceEclipseExportBar,
  remountValidationExportBar,
} from "./main-exports.ts";

let referenceJob: Promise<void> | undefined;
let launchJob: Promise<void> | undefined;
let networkJob: Promise<void> | undefined;
let validationJob: Promise<void> | undefined;
let coverageJob: Promise<void> | undefined;
let islJob: Promise<void> | undefined;

export async function loadReferenceInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.referenceText !== undefined) {
    remountReferenceEclipseExportBar();
    return;
  }
  if (referenceJob !== undefined) return referenceJob;
  view.armReference();
  referenceJob = loadReferenceEclipse()
    .then(async (reference) => {
      view.loaded.referenceText = reference.text;
      await view.fillReference(reference.text);
      view.syncExport();
      remountReferenceEclipseExportBar();
    })
    .catch(async (error: unknown) => {
      referenceJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取地影参考";
      await view.failReference(message);
      view.syncExport();
    });
  return referenceJob;
}

export async function loadLaunchInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.launchText !== undefined) {
    remountLaunchExportBar();
    return;
  }
  if (launchJob !== undefined) return launchJob;
  view.armLaunch();
  launchJob = fetchFixtureText("fixtures/launch-constraint.txt")
    .then(async (text) => {
      await view.fillLaunch(text);
      view.loaded.launchText = text;
      view.syncExport();
      remountLaunchExportBar();
    })
    .catch((error: unknown) => {
      launchJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取发射约束";
      view.failLaunch(message, () => {
        launchJob = undefined;
        void loadLaunchInto(view);
      });
      view.syncExport();
    });
  return launchJob;
}

export async function loadCoverageInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.coverageText !== undefined) {
    remountCoverageExportBar();
    return;
  }
  if (coverageJob !== undefined) return coverageJob;
  view.armCoverage();
  coverageJob = fetchFixtureText("fixtures/coverage.txt")
    .then(async (text) => {
      await view.fillCoverage(text);
      view.loaded.coverageText = text;
      view.syncExport();
      remountCoverageExportBar();
    })
    .catch((error: unknown) => {
      coverageJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取覆盖与重访";
      view.failCoverage(message, () => {
        coverageJob = undefined;
        void loadCoverageInto(view);
      });
      view.syncExport();
    });
  return coverageJob;
}

export async function loadISLInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.islText !== undefined) {
    remountISLExportBar();
    return;
  }
  if (islJob !== undefined) return islJob;
  view.armISL();
  islJob = fetchFixtureText("fixtures/isl.txt")
    .then(async (text) => {
      await view.fillISL(text);
      view.loaded.islText = text;
      view.syncExport();
      remountISLExportBar();
    })
    .catch((error: unknown) => {
      islJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取星间视线";
      view.failISL(message, () => {
        islJob = undefined;
        void loadISLInto(view);
      });
      view.syncExport();
    });
  return islJob;
}

export async function loadValidationInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.validationText !== undefined) {
    remountValidationExportBar();
    return;
  }
  if (validationJob !== undefined) return validationJob;
  view.armValidation();
  validationJob = fetchFixtureText("fixtures/validation-record.txt")
    .then(async (text) => {
      await view.fillValidation(text);
      view.loaded.validationText = text;
      view.syncExport();
      remountValidationExportBar();
    })
    .catch((error: unknown) => {
      validationJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取验证清单";
      view.failValidation(message, () => {
        validationJob = undefined;
        void loadValidationInto(view);
      });
      view.syncExport();
    });
  return validationJob;
}

export async function loadNetworkInto(view: WorkbenchView): Promise<void> {
  if (view.loaded.networkText !== undefined) {
    remountConductanceNetworkExportBar();
    return;
  }
  if (networkJob !== undefined) return networkJob;
  view.armNetwork();
  networkJob = fetchFixtureText("fixtures/compare-conductance-network.txt")
    .then(async (text) => {
      await view.fillNetwork(text);
      view.loaded.networkText = text;
      view.syncExport();
      remountConductanceNetworkExportBar();
    })
    .catch((error: unknown) => {
      networkJob = undefined;
      const message = error instanceof Error ? error.message : "无法读取导热网络对照";
      view.failNetwork(message, () => {
        networkJob = undefined;
        void loadNetworkInto(view);
      });
      view.syncExport();
    });
  return networkJob;
}

export async function loadReferenceEclipse(): Promise<{ text: string }> {
  const url = publicUrl("fixtures/reference-eclipse.txt");
  const response = await fetch(url);
  if (!response.ok) throw new Error(`无法读取 ${url}（${String(response.status)}）`);
  return { text: await response.text() };
}
