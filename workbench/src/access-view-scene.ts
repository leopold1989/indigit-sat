import * as THREE from "three";
import { createAtmosphereMaterial, createEarthMaterial, EARTH_TEXTURE_PATH, loadEarthTexture } from "./earth-texture.ts";
import { publicUrl } from "./load-fixture.ts";
import { byteMeter, markReadout } from "./state-line.ts";
import type { AccessDocument } from "./parse-access.ts";
import type { AccessMount } from "./render-access.ts";
import {
  WEBGL_UNAVAILABLE_TEXT,
  idleViewportHandle,
  messageOf,
  setViewportResetAvailable,
  showViewportFallback,
  type ViewportHandle,
} from "./viewport-load.ts";
import {
  arcLines,
  frameToThree,
  loop,
  marker,
  polyline,
  segment,
} from "./access-view-math.ts";

export interface AccessEarthBundle {
  earth: THREE.Mesh;
  atmosphere: THREE.Mesh | null;
  earthNote: string;
}

export function showWebGLUnavailable(mount: AccessMount, host: HTMLElement | null): void {
  markReadout(mount.status, "error", WEBGL_UNAVAILABLE_TEXT);
  setViewportResetAvailable(mount.cameraGroup, false);
  if (host) showViewportFallback(host, WEBGL_UNAVAILABLE_TEXT, "error");
}

export function idleHandle(mount: AccessMount): ViewportHandle {
  return idleViewportHandle(mount.canvas);
}

export function createAccessRenderer(canvas: HTMLCanvasElement): THREE.WebGLRenderer {
  const renderer = new THREE.WebGLRenderer({ canvas, antialias: true, alpha: true });
  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
  renderer.setClearColor(0x000000, 0);
  renderer.outputColorSpace = THREE.SRGBColorSpace;
  return renderer;
}

export function addAccessLights(scene: THREE.Scene, doc: AccessDocument): THREE.Vector3 {
  // 方向光和补光都沿已发表太阳方向。补光的天侧是向阳，地侧是背阴，不跟世界 +Y，也不是第二盏太阳。
  // 地球着色器不读这两盏灯，贴图和终止器不变。强度只让网格在向阳面可读，不是太阳常数，也不是温度。
  const sunDisplay = frameToThree(doc.orbit.sun_direction_f);
  const sunDirection = sunDisplay.clone();
  if (sunDirection.lengthSq() > 0) sunDirection.normalize();
  const sunLight = new THREE.DirectionalLight(0xfff4e8, Math.PI);
  sunLight.position.copy(sunDirection).multiplyScalar(Math.max(doc.orbit.earth_radius_m, 1) * 4);
  sunLight.target.position.set(0, 0, 0);
  const fill = new THREE.HemisphereLight(0xfff4e8, 0x1c2430, 0.45);
  fill.position.copy(sunDirection);
  scene.add(sunLight, sunLight.target, fill);
  return sunDisplay;
}

export async function loadAccessEarth(
  mount: AccessMount,
  doc: AccessDocument,
  renderer: THREE.WebGLRenderer,
  sunDisplay: THREE.Vector3,
): Promise<AccessEarthBundle> {
  const earthGeometry = new THREE.SphereGeometry(doc.orbit.earth_radius_m, 128, 96);
  let earthMaterial: THREE.Material;
  let atmosphere: THREE.Mesh | null = null;
  let earthNote: string;
  const textureMeter = byteMeter(mount.status, "自然色影像已接收字节");
  try {
    const texture = await loadEarthTexture(
      publicUrl(EARTH_TEXTURE_PATH),
      Math.min(8, renderer.capabilities.getMaxAnisotropy()),
      textureMeter.report,
    );
    earthMaterial = createEarthMaterial(texture, sunDisplay);
    const shell = new THREE.SphereGeometry(doc.orbit.earth_radius_m * 1.018, 128, 96);
    atmosphere = new THREE.Mesh(shell, createAtmosphereMaterial(sunDisplay));
    atmosphere.renderOrder = 1;
    earthNote = "自然色影像是示意，simulated，未验证。明暗只按已发表太阳方向。不是温度，不是地球红外，也不是温度包络。不是谷歌地球。";
  } catch (error) {
    earthMaterial = new THREE.MeshLambertMaterial({ color: 0x1d4e6f });
    earthNote = `自然色影像没有载入。${messageOf(error)} 地球仍是纯色，明暗仍沿已发表太阳方向。simulated，未验证。`;
  } finally {
    textureMeter.remove();
  }
  return { earth: new THREE.Mesh(earthGeometry, earthMaterial), atmosphere, earthNote };
}

export function disposeAccessEarth(bundle: AccessEarthBundle): void {
  bundle.earth.geometry.dispose();
  const map = bundle.earth.material instanceof THREE.ShaderMaterial ? bundle.earth.material.uniforms.map?.value : null;
  if (map instanceof THREE.Texture) map.dispose();
  if (bundle.earth.material instanceof THREE.Material) bundle.earth.material.dispose();
  if (bundle.atmosphere) {
    bundle.atmosphere.geometry.dispose();
    const shellMaterial = bundle.atmosphere.material;
    if (shellMaterial instanceof THREE.Material) shellMaterial.dispose();
  }
}

export function addAccessOrbitDecor(scene: THREE.Scene, doc: AccessDocument): {
  schematic: THREE.Group;
  boresight: ReturnType<typeof segment>;
  bodyAxis: ReturnType<typeof segment>;
  footprint: ReturnType<typeof loop>;
  satellite: THREE.Group;
} {
  for (const line of arcLines(doc, true, 0xe0b07a)) scene.add(line);
  for (const line of arcLines(doc, false, 0x8fa8c4)) scene.add(line);
  scene.add(marker(doc.display.sun_marker_f_m, doc.orbit.earth_radius_m * 0.06, 0xf0d080));
  scene.add(marker(doc.target.position_f_m, doc.display.target_marker_radius_m, 0xe0b07a));

  const schematic = new THREE.Group();
  for (const line of doc.schematic_map.lines) {
    schematic.add(polyline(line.points_f_m, 0x6f8b99, false));
  }
  schematic.visible = false;
  scene.add(schematic);

  const boresight = segment(0xeaf1f2);
  const bodyAxis = segment(0xd38b8b);
  const footprint = loop(0x8fa8c4);
  scene.add(boresight.line, bodyAxis.line, footprint.line);

  const satellite = new THREE.Group();
  scene.add(satellite);
  return { schematic, boresight, bodyAxis, footprint, satellite };
}

export function accessViewportStatusState(earthNote: string): "error" | "ready" {
  return earthNote.includes("没有载入") ? "error" : "ready";
}

export function accessViewportStatusText(doc: AccessDocument, earthNote: string): string {
  return [
    `scientific_status ${doc.scientific_status}`,
    `output_marking ${doc.output_marking}`,
    doc.lighting.label,
    "姿态和位置在相邻样本之间插值，只用于显示。读数用不晚于该时刻的 Go 样本。",
    doc.display.note,
    earthNote,
  ].join("\n");
}
