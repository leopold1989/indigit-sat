import * as THREE from "three";
import { GLTFLoader } from "three/addons/loaders/GLTFLoader.js";

/**
 * 加载 Go 导出的 glTF。字节进度只在浏览器给出可计算总长度时回报，
 * 由调用方的 byteMeter 决定是否画确定进度条。
 */
export function loadGltf(url: string, onBytes: (loaded: number, total: number) => void): Promise<{ scene: THREE.Group }> {
  const loader = new GLTFLoader();
  return new Promise((resolve, reject) => {
    loader.load(
      url,
      (gltf) => resolve(gltf),
      (event) => {
        if (event.lengthComputable) onBytes(event.loaded, event.total);
      },
      (error) => reject(error instanceof Error ? error : new Error("网格没有载入")),
    );
  });
}
