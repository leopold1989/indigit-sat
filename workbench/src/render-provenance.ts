import { h } from "./dom.ts";
import type { FullBriefFixtureState } from "./ui/full-brief.ts";
import type { ProvenanceSummary } from "./ui/provenance-summary.ts";

export function briefLoad<T>(state: FullBriefFixtureState<T>): { status: "loaded" | "pending" | "failed"; reason?: string } {
  if (state.status === "failed") return { status: "failed", reason: state.reason };
  if (state.status === "loaded") return { status: "loaded" };
  return { status: "pending" };
}

function identityFold(label: string, prefix: string, frozenIdentity: string): HTMLElement {
  return h("details", { className: "provenance-identity" }, [
    h("summary", { text: `${label} 冻结身份前缀 ${prefix}` }),
    h("p", { className: "hash", text: frozenIdentity || "未冻结" }),
  ]);
}

export function paintProvenanceSummary(
  host: HTMLElement,
  summary: ProvenanceSummary,
  fixtureStatusText: (fixture: ProvenanceSummary["fixtures"][number]) => string,
): void {
  const open = host instanceof HTMLDetailsElement ? host.open : false;
  const identityOpen = new Set(
    [...host.querySelectorAll("details.provenance-identity")].flatMap((node, index) =>
      node instanceof HTMLDetailsElement && node.open ? [index] : [],
    ),
  );
  const fixtureItems = summary.fixtures.map((fixture) =>
    h("li", {
      text: `${fixture.label} ${fixture.filename}：${fixtureStatusText(fixture)}`,
      attrs: { "data-fixture": fixture.key, "data-state": fixture.status },
    }),
  );
  host.replaceChildren(
    h("summary", { text: summary.title }),
    identityFold(summary.schemeA.schemeLabel, summary.schemeA.prefix, summary.schemeA.frozenIdentity),
    identityFold(summary.schemeB.schemeLabel, summary.schemeB.prefix, summary.schemeB.frozenIdentity),
    h("p", { text: `授权单因素 ${String(summary.authorizedFactorCount)} 项` }),
    h("ul", { className: "provenance-fixtures" }, fixtureItems),
    h("p", {
      className: "provenance-honesty",
      text: `${summary.honesty.outputMarking} · ${summary.honesty.scientificStatus} · ${summary.honesty.satReq007} · ${summary.honesty.stageF}`,
    }),
  );
  if (host instanceof HTMLDetailsElement) host.open = open;
  for (const [index, node] of [...host.querySelectorAll("details.provenance-identity")].entries()) {
    if (node instanceof HTMLDetailsElement) node.open = identityOpen.has(index);
  }
}
