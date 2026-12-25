import { FACTOR_GROUPS, FACTOR_VIEWS, factorView, type FactorKey } from "./partition.ts";

export const FACTOR_FILTER_ALL = "全部";
export const FACTOR_FILTER_TOTAL = FACTOR_VIEWS.length;

export interface FactorFilterItem {
  key: FactorKey;
  label: string;
  title: string;
  domain: string;
}

export interface FactorFilterQuery {
  domain: string;
  keyword: string;
}

/** 按现有分组排出三十项。顺序与页面基线一致，这里不改写登记表。 */
export function factorFilterCatalog(): FactorFilterItem[] {
  return FACTOR_GROUPS.flatMap((group) =>
    group.keys.map((key) => {
      const view = factorView(key);
      return { key: view.key, label: view.label, title: view.title, domain: group.label };
    }),
  );
}

export function factorFilterDomains(): string[] {
  return [FACTOR_FILTER_ALL, ...FACTOR_GROUPS.map((group) => group.label)];
}

/** 按领域和关键词过滤。匹配因素名、编号或说明，大小写不敏感。不改目录本身。 */
export function filterFactors(
  catalog: readonly FactorFilterItem[],
  query: FactorFilterQuery,
): FactorFilterItem[] {
  const domain = query.domain.trim();
  const needle = query.keyword.trim().toLowerCase();
  return catalog.filter((item) => {
    if (domain.length > 0 && domain !== FACTOR_FILTER_ALL && item.domain !== domain) return false;
    if (needle.length === 0) return true;
    return (
      item.label.toLowerCase().includes(needle) ||
      item.key.toLowerCase().includes(needle) ||
      item.title.toLowerCase().includes(needle)
    );
  });
}

export function factorFilterIsActive(query: FactorFilterQuery): boolean {
  const domain = query.domain.trim();
  return (domain.length > 0 && domain !== FACTOR_FILTER_ALL) || query.keyword.trim().length > 0;
}

export function factorHitCounter(shown: number, total: number = FACTOR_FILTER_TOTAL): string {
  return `显示 ${String(shown)} / ${String(total)} 项`;
}
