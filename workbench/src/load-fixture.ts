import type { DisplayFixture } from "./types.ts";

export async function loadDisplayFixture(): Promise<DisplayFixture> {
  const url = publicUrl("fixtures/compare.json");
  const response = await fetch(url);
  if (!response.ok) throw new Error(`无法读取 ${url}（${String(response.status)}）`);
  const body: unknown = await response.json();
  return body as DisplayFixture;
}

export function publicUrl(path: string): string {
  const base = import.meta.env.BASE_URL;
  return `${base}${path.replace(/^\//, "")}`;
}
