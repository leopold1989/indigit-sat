import * as THREE from "three";
import { colorAt, frameToDisplay, type Vec3 } from "./earth-schematic.ts";

export const LAND_MASK_PATH = "earth/land-ocean-mask.png";

// 掩膜第 0 行是北。CanvasTexture 的 flipY 把这一行放到 UV v=1，也就是球体 +Y。
// 贴图坐标不是地固经纬度，也没有历元。颜色只由已发表的太阳方向决定。

export async function bakeSchematicEarth(maskUrl: string, sunFrame: Vec3): Promise<THREE.MeshBasicMaterial> {
  const image = await loadImage(maskUrl);
  const width = image.naturalWidth;
  const height = image.naturalHeight;
  if (width < 2 || height < 2) throw new Error("海陆掩膜尺寸不对");
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const context = canvas.getContext("2d", { willReadFrequently: true });
  if (!context) throw new Error("无法读取海陆掩膜");
  context.imageSmoothingEnabled = false;
  context.drawImage(image, 0, 0);
  const src = context.getImageData(0, 0, width, height);
  const out = context.createImageData(width, height);
  const sun = frameToDisplay(sunFrame);
  for (let j = 0; j < height; j += 1) {
    const v = 1 - (j + 0.5) / height;
    for (let i = 0; i < width; i += 1) {
      const u = (i + 0.5) / width;
      const index = (j * width + i) * 4;
      const land = (src.data[index] ?? 0) >= 128;
      const coast = (src.data[index + 1] ?? 0) >= 128;
      const rgb = colorAt(land, coast, u, v, sun);
      out.data[index] = rgb[0];
      out.data[index + 1] = rgb[1];
      out.data[index + 2] = rgb[2];
      out.data[index + 3] = 255;
    }
  }
  context.putImageData(out, 0, 0);
  const texture = new THREE.CanvasTexture(canvas);
  texture.colorSpace = THREE.SRGBColorSpace;
  texture.flipY = true;
  texture.wrapS = THREE.RepeatWrapping;
  texture.wrapT = THREE.ClampToEdgeWrapping;
  texture.magFilter = THREE.LinearFilter;
  texture.minFilter = THREE.LinearMipmapLinearFilter;
  texture.needsUpdate = true;
  return new THREE.MeshBasicMaterial({ map: texture });
}

function loadImage(url: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const image = new Image();
    image.onload = () => resolve(image);
    image.onerror = () => reject(new Error("海陆掩膜没有载入"));
    image.src = url;
  });
}
