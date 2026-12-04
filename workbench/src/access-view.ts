import * as THREE from "three";
import { GLTFLoader } from "three/addons/loaders/GLTFLoader.js";
import { createAtmosphereMaterial, createEarthMaterial, EARTH_TEXTURE_PATH, loadEarthTexture } from "./earth-texture.ts";
import { publicUrl } from "./load-fixture.ts";
import { byteMeter, markReadout } from "./state-line.ts";
import { FRAME_AXIS_MAP, type AccessBeat, type AccessDocument, type AccessSample, type Triple } from "./parse-access.ts";
import type { AccessMount } from "./render-access.ts";
import { writeReadout } from "./render-access.ts";

// 远景仍用已发表的 wide_camera_f_m。只把透视张角收到 36°，让地球盘约占画面高度的七成。不是新的相机解算。
const WIDE_VIEW_FOV_DEG = 36;

// 这里只播放 Go 已经发表的位置、姿态轴、视线和功率。
// 样本之间的插值只平滑显示，读数仍用不晚于当前时刻的那一个样本。
// 地球影像是公开的自然色贴图。明暗只读已发表的太阳方向，陆地不再另染色。

export async function mountAccess(mount: AccessMount, doc: AccessDocument): Promise<void> {
  if (doc.display.axis_map !== FRAME_AXIS_MAP) {
    markReadout(mount.status, "error", "读取失败。帧 F 的显示置换与工作台不一致，没有播放。");
    return;
  }
  let renderer: THREE.WebGLRenderer;
  try {
    renderer = new THREE.WebGLRenderer({ canvas: mount.canvas, antialias: true, alpha: true });
  } catch (error) {
    markReadout(mount.status, "error", `读取失败。视口没有建立。${messageOf(error)}`);
    return;
  }
  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
  renderer.setClearColor(0x000000, 0);
  renderer.outputColorSpace = THREE.SRGBColorSpace;

  const scene = new THREE.Scene();
  scene.background = null;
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
  const earth = new THREE.Mesh(earthGeometry, earthMaterial);
  scene.add(earth);
  if (atmosphere) scene.add(atmosphere);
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
  let meshReady = false;

  const camera = new THREE.PerspectiveCamera(50, 1, 1000, 8e7);
  const clock = { beat: 0, elapsed: 0, playing: false, frame: 0, loop: false };
  const draw = (): void => {
    const beat = doc.beats[clock.beat];
    if (!beat) return;
    const orbitT = orbitTime(beat, clock.elapsed);
    const bracket = samplesAround(doc.samples, orbitT);
    const pose = poseOf(bracket.a, bracket.b, bracket.u);
    placeSatellite(satellite, pose, doc.display.satellite_scale, beat.show_satellite && meshReady);
    schematic.visible = beat.show_schematic;
    const shown = bracket.a;
    placeSegment(bodyAxis, pose.position, pose.bodyZ, doc.display.body_axis_length_m, beat.show_satellite);
    placeBoresight(boresight, shown, pose.position, doc.display.surface_line_lift_m);
    placeFootprint(footprint, shown, doc.display.surface_line_lift_m);
    placeCamera(camera, beat, clock.elapsed, pose.position, doc);
    writeReadout(mount.readout, beat.label, shown.phase_label, readoutLines(shown));
    mount.beatLabel.textContent = beat.label;
    mount.beatButtons.forEach((button, index) => {
      const on = index === clock.beat;
      button.setAttribute("aria-pressed", on ? "true" : "false");
    });
    renderer.render(scene, camera);
  };
  const resize = (): void => {
    const view = mount.canvas.parentElement;
    const width = Math.max(1, view?.clientWidth ?? mount.canvas.clientWidth);
    const height = Math.max(1, view?.clientHeight ?? 480);
    renderer.setSize(width, height, false);
    camera.aspect = width / height;
    camera.updateProjectionMatrix();
    draw();
  };
  resize();
  const view = mount.canvas.parentElement;
  const observer = view ? new ResizeObserver(() => resize()) : null;
  if (view && observer) observer.observe(view);

  const step = (now: number): void => {
    if (clock.playing && clock.frame !== 0) {
      const dt = Math.min(0.05, (now - clock.frame) / 1000);
      clock.elapsed += dt;
      const beat = doc.beats[clock.beat];
      if (beat && clock.elapsed >= beat.display_s) {
        if (clock.beat >= doc.beats.length - 1) {
          clock.playing = false;
          clock.elapsed = beat.display_s;
        } else {
          clock.beat += 1;
          clock.elapsed = 0;
        }
      }
    }
    clock.frame = now;
    draw();
    if (clock.playing) requestAnimationFrame(step);
    else clock.loop = false;
  };
  const play = (): void => {
    const beat = doc.beats[clock.beat];
    const atEnd = beat !== undefined && clock.elapsed >= beat.display_s && clock.beat >= doc.beats.length - 1;
    if (atEnd || (clock.elapsed === 0 && clock.beat !== 0)) {
      clock.beat = 0;
      clock.elapsed = 0;
    }
    clock.playing = true;
    clock.frame = 0;
    if (clock.loop) return;
    clock.loop = true;
    requestAnimationFrame(step);
  };
  mount.play.addEventListener("click", play);
  mount.pause.addEventListener("click", () => {
    clock.playing = false;
    draw();
  });
  mount.replay.addEventListener("click", () => {
    clock.beat = 0;
    clock.elapsed = 0;
    play();
  });
  mount.beatButtons.forEach((button, index) => {
    button.addEventListener("click", () => {
      clock.playing = false;
      clock.beat = index;
      clock.elapsed = 0;
      draw();
    });
  });

  markReadout(mount.status, earthNote.includes("没有载入") ? "error" : "ready", [
    `scientific_status ${doc.scientific_status}`,
    `output_marking ${doc.output_marking}`,
    doc.lighting.label,
    "姿态和位置在相邻样本之间插值，只用于显示。读数用不晚于该时刻的 Go 样本。",
    doc.display.note,
    earthNote,
  ].join("\n"));
  draw();

  const meshMeter = byteMeter(mount.status, "网格已接收字节");
  try {
    const gltf = await loadGltf(mount.gltfUrl, meshMeter.report);
    satellite.add(gltf.scene);
    meshReady = true;
    draw();
  } catch (error) {
    mount.status.dataset.state = "error";
    mount.status.textContent += `\n读取失败。网格没有载入。${messageOf(error)} 轨道和采样仍可播放。`;
  } finally {
    meshMeter.remove();
  }

  window.addEventListener("pagehide", () => {
    observer?.disconnect();
    earthGeometry.dispose();
    const map = earthMaterial instanceof THREE.ShaderMaterial ? earthMaterial.uniforms.map?.value : null;
    if (map instanceof THREE.Texture) map.dispose();
    earthMaterial.dispose();
    if (atmosphere) {
      atmosphere.geometry.dispose();
      const shellMaterial = atmosphere.material;
      if (shellMaterial instanceof THREE.Material) shellMaterial.dispose();
    }
    renderer.dispose();
  });
}

function arcLines(doc: AccessDocument, eclipse: boolean, color: number): THREE.Line[] {
  const lines: THREE.Line[] = [];
  let run: Triple[] = [];
  const flush = (): void => {
    if (run.length > 1) lines.push(polyline(run, color, false));
    run = [];
  };
  for (let i = 0; i < doc.orbit_arc.length; i += 1) {
    const point = doc.orbit_arc[i];
    if (!point) continue;
    if (point.in_eclipse !== eclipse) {
      if (run.length > 0) {
        run.push(point.position_f_m);
        flush();
      }
      continue;
    }
    if (run.length === 0 && i > 0) {
      const prev = doc.orbit_arc[i - 1];
      if (prev) run.push(prev.position_f_m);
    }
    run.push(point.position_f_m);
  }
  flush();
  return lines;
}

function polyline(points: Triple[], color: number, closed: boolean): THREE.Line {
  const vectors = points.map((point) => frameToThree(point));
  if (closed && vectors.length > 2) {
    const first = vectors[0];
    if (first) vectors.push(first.clone());
  }
  const geom = new THREE.BufferGeometry().setFromPoints(vectors);
  return new THREE.Line(geom, new THREE.LineBasicMaterial({ color }));
}

function marker(position: Triple, radius: number, color: number): THREE.Mesh {
  const mesh = new THREE.Mesh(new THREE.SphereGeometry(radius, 20, 12), new THREE.MeshBasicMaterial({ color }));
  mesh.position.copy(frameToThree(position));
  return mesh;
}

function segment(color: number): { line: THREE.Line; attr: THREE.BufferAttribute } {
  const geom = new THREE.BufferGeometry();
  const attr = new THREE.BufferAttribute(new Float32Array(6), 3);
  geom.setAttribute("position", attr);
  return { line: new THREE.Line(geom, new THREE.LineBasicMaterial({ color })), attr };
}

function loop(color: number): { line: THREE.Line; attr: THREE.BufferAttribute } {
  const geom = new THREE.BufferGeometry();
  const attr = new THREE.BufferAttribute(new Float32Array(15), 3);
  geom.setAttribute("position", attr);
  return { line: new THREE.Line(geom, new THREE.LineBasicMaterial({ color, depthTest: false })), attr };
}

interface Bracket {
  a: AccessSample;
  b: AccessSample;
  u: number;
}

function samplesAround(samples: AccessSample[], time: number): Bracket {
  const first = samples[0];
  const last = samples[samples.length - 1];
  if (!first || !last) throw new Error("没有样本");
  if (time <= first.time_s) return { a: first, b: first, u: 0 };
  if (time >= last.time_s) return { a: last, b: last, u: 0 };
  let lo = 0;
  let hi = samples.length - 1;
  while (lo + 1 < hi) {
    const mid = (lo + hi) >> 1;
    const sample = samples[mid];
    if (!sample || sample.time_s > time) hi = mid;
    else lo = mid;
  }
  const a = samples[lo] ?? first;
  const b = samples[hi] ?? a;
  const span = b.time_s - a.time_s;
  return { a, b, u: span <= 0 ? 0 : (time - a.time_s) / span };
}

interface Pose {
  position: THREE.Vector3;
  bodyX: THREE.Vector3;
  bodyY: THREE.Vector3;
  bodyZ: THREE.Vector3;
}

function poseOf(a: AccessSample, b: AccessSample, u: number): Pose {
  const position = frameToThree(a.position_f_m).lerp(frameToThree(b.position_f_m), u);
  const bodyX = frameToThree(a.body_x_f).lerp(frameToThree(b.body_x_f), u).normalize();
  const bodyY = frameToThree(a.body_y_f).lerp(frameToThree(b.body_y_f), u);
  bodyY.addScaledVector(bodyX, -bodyX.dot(bodyY)).normalize();
  const bodyZ = new THREE.Vector3().crossVectors(bodyX, bodyY).normalize();
  return { position, bodyX, bodyY, bodyZ };
}

function placeSatellite(group: THREE.Group, pose: Pose, scale: number, visible: boolean): void {
  const gltfX = pose.bodyX;
  const gltfY = pose.bodyZ.clone().multiplyScalar(-1);
  const gltfZ = pose.bodyY;
  const basis = new THREE.Matrix4().makeBasis(gltfX, gltfY, gltfZ);
  basis.scale(new THREE.Vector3(scale, scale, scale));
  basis.setPosition(pose.position);
  group.matrix.copy(basis);
  group.matrixAutoUpdate = false;
  group.matrixWorldNeedsUpdate = true;
  group.visible = visible;
}

function placeSegment(
  item: { line: THREE.Line; attr: THREE.BufferAttribute },
  origin: THREE.Vector3,
  direction: THREE.Vector3,
  length: number,
  visible: boolean,
): void {
  const end = origin.clone().addScaledVector(direction, length);
  item.attr.setXYZ(0, origin.x, origin.y, origin.z);
  item.attr.setXYZ(1, end.x, end.y, end.z);
  item.attr.needsUpdate = true;
  item.line.visible = visible;
}

function placeBoresight(item: { line: THREE.Line; attr: THREE.BufferAttribute }, sample: AccessSample, origin: THREE.Vector3, lift: number): void {
  const show = sample.draw_boresight && sample.intersection_present;
  item.line.visible = show;
  if (!show) return;
  const end = frameToThree(liftSurface(sample.intersection_f_m, lift));
  item.attr.setXYZ(0, origin.x, origin.y, origin.z);
  item.attr.setXYZ(1, end.x, end.y, end.z);
  item.attr.needsUpdate = true;
}

function placeFootprint(item: { line: THREE.Line; attr: THREE.BufferAttribute }, sample: AccessSample, lift: number): void {
  const show = sample.draw_footprint && sample.footprint_f_m.length >= 4;
  item.line.visible = show;
  if (!show) return;
  for (let i = 0; i < 4; i += 1) {
    const point = sample.footprint_f_m[i];
    if (!point) return;
    const v = frameToThree(liftSurface(point, lift));
    item.attr.setXYZ(i, v.x, v.y, v.z);
  }
  const first = sample.footprint_f_m[0];
  if (!first) return;
  const closed = frameToThree(liftSurface(first, lift));
  item.attr.setXYZ(4, closed.x, closed.y, closed.z);
  item.attr.needsUpdate = true;
}

function placeCamera(
  camera: THREE.PerspectiveCamera,
  beat: AccessBeat,
  elapsed: number,
  satellite: THREE.Vector3,
  doc: AccessDocument,
): void {
  let position: THREE.Vector3;
  let look: THREE.Vector3;
  if (beat.viewpoint === "magnify") {
    position = magnifyCamera(doc, beat, elapsed);
    look = frameToThree(doc.magnify.look_at_f_m);
    camera.fov = 50;
    camera.near = 200;
    camera.far = 2.5e6;
  } else if (beat.viewpoint === "wide") {
    position = frameToThree(doc.display.wide_camera_f_m);
    look = new THREE.Vector3();
    camera.fov = WIDE_VIEW_FOV_DEG;
    camera.near = 10000;
    camera.far = 8e7;
  } else {
    position = satellite.clone().add(frameToThree(doc.display.slew_camera_offset_f_m));
    look = satellite.clone();
    camera.fov = 50;
    camera.near = 1000;
    camera.far = 5e7;
  }
  camera.position.copy(position);
  camera.lookAt(look);
  camera.updateProjectionMatrix();
}

function magnifyCamera(doc: AccessDocument, beat: AccessBeat, elapsed: number): THREE.Vector3 {
  const path = doc.magnify.camera_f_m;
  const last = path.length - 1;
  const u = beat.display_s <= 0 ? 1 : Math.min(1, Math.max(0, elapsed / beat.display_s));
  const x = u * last;
  const index = Math.min(last - 1, Math.floor(x));
  const local = x - index;
  const a = path[index];
  const b = path[index + 1] ?? a;
  if (!a || !b) return new THREE.Vector3();
  return frameToThree(a).lerp(frameToThree(b), local);
}

function orbitTime(beat: AccessBeat, elapsed: number): number {
  if (beat.display_s <= 0 || beat.orbit_t0_s === beat.orbit_t1_s) return beat.orbit_t0_s;
  const u = Math.min(1, Math.max(0, elapsed / beat.display_s));
  return beat.orbit_t0_s + (beat.orbit_t1_s - beat.orbit_t0_s) * u;
}

function readoutLines(sample: AccessSample): string[] {
  const eclipse = sample.satellite_in_eclipse ? "卫星在地影里" : "卫星在日照里";
  return [
    `ψ ${sample.psi_rad.toFixed(4)} rad · t ${sample.time_s.toFixed(1)} s · ${eclipse}`,
    `万向架沿迹 ${sample.gimbal_along_rad.toFixed(3)} rad · 跨轨 ${sample.gimbal_cross_rad.toFixed(3)} rad${sample.gimbal_saturated ? " · 已到假定限度" : ""}`,
    `本体转角 ${sample.body_slew_rad.toFixed(3)} rad · 本体 +Z 与视线 ${sample.body_boresight_separation_rad.toFixed(3)} rad`,
    `离底角 ${sample.boresight_off_nadir_rad.toFixed(3)} rad`,
    `样本发电 ${sample.sample_generation_w.toFixed(3)} W · 巡航同 ψ ${sample.cruise_generation_w.toFixed(3)} W · 变化 ${sample.generation_change_w.toFixed(3)} W`,
    `样本功率裕度 ${sample.sample_power_margin_w.toFixed(3)} W · 巡航同 ψ ${sample.cruise_power_margin_w.toFixed(3)} W · 变化 ${sample.power_margin_change_w.toFixed(3)} W`,
    `区间负载 ${sample.interval_load_name} ${sample.interval_load_w.toFixed(3)} W · assumed`,
    "不是轨道平均账本，也不是已验证的 GSD。",
  ];
}

function liftSurface(point: Triple, lift: number): Triple {
  const len = Math.hypot(point[0], Math.hypot(point[1], point[2]));
  if (len === 0) return point;
  const scale = (len + lift) / len;
  return [point[0] * scale, point[1] * scale, point[2] * scale];
}

function frameToThree(v: Triple): THREE.Vector3 {
  return new THREE.Vector3(v[0], v[2], -v[1]);
}

function loadGltf(url: string, onBytes: (loaded: number, total: number) => void): Promise<{ scene: THREE.Group }> {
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

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : "未知错误";
}
