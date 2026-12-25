/**
 * 只读摘要导出条的共享懒加载绑定。
 * 动态 import 路径由调用方用字符串字面量给出，打包器才能拆成独立懒块。
 * 加载失败时保留已发表卡片，不写出替代摘要。
 */

export function lazyImport<T>(load: () => Promise<T>): () => Promise<T> {
  let pending: Promise<T> | undefined;
  return (): Promise<T> => {
    pending ??= load().catch((error: unknown) => {
      pending = undefined;
      throw error;
    });
    return pending;
  };
}

export function createOnceLazyMount(mount: () => Promise<void>): () => Promise<void> {
  let mounted = false;
  return async (): Promise<void> => {
    if (mounted) return;
    try {
      await mount();
      mounted = true;
    } catch {
      mounted = false;
    }
  };
}

export async function mountTextExportIfCurrent<M, H>(
  load: () => Promise<M>,
  hostOf: () => H | undefined,
  textOf: () => string | undefined,
  mount: (mod: M, host: H, text: string) => void,
): Promise<void> {
  const host = hostOf();
  const text = textOf();
  if (host === undefined || text === undefined) return;
  try {
    const mod = await load();
    if (hostOf() !== host || textOf() !== text) return;
    mount(mod, host, text);
  } catch {
    // 导出栏加载失败时保留已发表卡片，不写出替代摘要。
  }
}
