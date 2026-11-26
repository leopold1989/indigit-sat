import { mountGltf } from "./gltf-view.ts";
import { loadDisplayFixture } from "./load-fixture.ts";
import { renderLoadError, renderWorkbench } from "./render.ts";
import "./styles.css";

const root = document.querySelector("#app");
if (!(root instanceof HTMLElement)) {
  throw new Error("缺少 #app");
}

try {
  const fixture = await loadDisplayFixture();
  const mounts = renderWorkbench(root, fixture);
  for (const mount of mounts) {
    void mountGltf(mount);
  }
} catch (error) {
  const message = error instanceof Error ? error.message : "无法读取显示夹具";
  renderLoadError(root, message);
}
