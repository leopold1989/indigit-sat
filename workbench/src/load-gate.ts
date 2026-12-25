/**
 * 加载代次。begin 开始一次加载；cancel 或下一次 begin 使旧 token 失效。
 * 快速切页后，过期加载不得把旧视口挂到新 DOM。
 */
export interface LoadGate {
  begin(): number;
  cancel(): void;
  current(): number;
  isCurrent(token: number): boolean;
}

export function createLoadGate(): LoadGate {
  let generation = 0;
  return {
    begin() {
      generation += 1;
      return generation;
    },
    cancel() {
      generation += 1;
    },
    current() {
      return generation;
    },
    isCurrent(token: number) {
      return token === generation;
    },
  };
}
