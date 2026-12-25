import * as THREE from "three";
import { createAtmosphereMaterial, createEarthMaterial, EARTH_TEXTURE_PATH, loadEarthTexture } from "./earth-texture.ts";
import { loadGltf } from "./load-gltf.ts";
import { publicUrl } from "./load-fixture.ts";
import { byteMeter, markReadout } from "./state-line.ts";
import { FRAME_AXIS_MAP, type AccessBeat, type AccessDocument, type AccessSample, type Triple } from "./parse-access.ts";
import type { AccessMount } from "./render-access.ts";
import { writeReadout, writeSampleStatus } from "./render-access.ts";
import {
  VIEWPORT_RESET_ANNOUNCEMENT,
  resetAccessCameraPreset,
  shouldResetViewportOnKey,
} from "./viewport-camera.ts";
import { isEditableShortcutTarget } from "./ui/shortcut-help.ts";
import { disposeObject3D } from "./three-dispose.ts";
import {
  WEBGL_CONTEXT_LOST_TEXT,
  WEBGL_UNAVAILABLE_TEXT,
  clearViewportFallback,
  idleViewportHandle,
  messageOf,
  mountStillCurrent,
  replaceCanvas,
  setViewportResetAvailable,
  showViewportFallback,
  viewportHost,
  type MountOptions,
  type ViewportHandle,
} from "./viewport-load.ts";
import { bindWebGLContext, probeWebGL } from "./webgl-guard.ts";

type CameraPreset = "beat" | "wide" | "satellite";

// 远景仍用已发表的 wide_camera_f_m。只把透视张角收到 36°，让地球盘约占画面高度的七成。不是新的相机解算。
const WIDE_VIEW_FOV_DEG = 36;

// 这里只播放 Go 已经发表的位置、姿态轴、视线和功率。
// 样本之间的插值只平滑显示，读数仍用不晚于当前时刻的那一个样本。
// 地球影像是公开的自然色贴图。明暗只读已发表的太阳方向，陆地不再另染色。

export async function mountAccess(
  mount: AccessMount,
  doc: AccessDocument,
  options?: MountOptions,
): Promise<ViewportHandle | null> {
  if (!mountStillCurrent(options)) return null;
  if (doc.display.axis_map !== FRAME_AXIS_MAP) {
    markReadout(mount.status, "error", "读取失败。帧 F 的显示置换与工作台不一致，没有播放。");
    return idleHandle(mount);
  }
  const host = viewportHost(mount.canvas);
  if (!probeWebGL()) {
    showWebGLUnavailable(mount, host);
    return idleHandle(mount);
  }
  let renderer: THREE.WebGLRenderer;
  try {
    renderer = new THREE.WebGLRenderer({ canvas: mount.canvas, antialias: true, alpha: true });
  } catch {
    showWebGLUnavailable(mount, host);
    return idleHandle(mount);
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
  if (!mountStillCurrent(options)) {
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
    return null;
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
  const clock = { beat: 0, elapsed: 0, playing: false, frame: 0, loop: false, reduceTimer: 0 };
  let cameraPreset: CameraPreset = "beat";
  let paused = false;
  let disposed = false;
  let resumePlay = false;
  const reduceMotion = (): boolean => window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const draw = (): void => {
    if (disposed || paused) return;
    const beat = doc.beats[clock.beat];
    if (!beat) return;
    const orbitT = orbitTime(beat, clock.elapsed);
    const bracket = samplesAround(doc.samples, orbitT);
    const pose = poseOf(bracket.a, bracket.b, reduceMotion() ? 0 : bracket.u);
    placeSatellite(satellite, pose, doc.display.satellite_scale, beat.show_satellite && meshReady);
    schematic.visible = beat.show_schematic;
    const shown = bracket.a;
    placeSegment(bodyAxis, pose.position, pose.bodyZ, doc.display.body_axis_length_m, beat.show_satellite);
    placeBoresight(boresight, shown, pose.position, doc.display.surface_line_lift_m);
    placeFootprint(footprint, shown, doc.display.surface_line_lift_m);
    placeCamera(camera, beat, clock.elapsed, pose.position, doc, cameraPreset, reduceMotion());
    writeReadout(mount.readout, beat.label, shown.phase_label, readoutLines(shown));
    writeSampleStatus(mount.sampleStatus, sampleIndex(doc.samples, shown), doc.samples.length, shown.time_s, shown.satellite_in_eclipse);
    mount.beatLabel.textContent = beat.label;
    mount.beatButtons.forEach((button, index) => {
      const on = index === clock.beat;
      button.setAttribute("aria-pressed", on ? "true" : "false");
    });
    mount.cameraWide.setAttribute("aria-pressed", cameraPreset === "wide" ? "true" : "false");
    mount.cameraSatellite.setAttribute("aria-pressed", cameraPreset === "satellite" ? "true" : "false");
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

  const stopReduceTimer = (): void => {
    if (clock.reduceTimer !== 0) {
      window.clearTimeout(clock.reduceTimer);
      clock.reduceTimer = 0;
    }
  };
  const pause = (): void => {
    clock.playing = false;
    stopReduceTimer();
    draw();
  };
  const step = (now: number): void => {
    if (disposed || paused) {
      clock.loop = false;
      return;
    }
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
  const playReduced = (): void => {
    stopReduceTimer();
    const tick = (): void => {
      if (!clock.playing) return;
      const moved = stepSample(doc, clock, 1);
      draw();
      if (!moved) {
        clock.playing = false;
        return;
      }
      clock.reduceTimer = window.setTimeout(tick, 450);
    };
    clock.reduceTimer = window.setTimeout(tick, 450);
  };
  const play = (): void => {
    if (disposed || paused) return;
    const beat = doc.beats[clock.beat];
    const atEnd = beat !== undefined && clock.elapsed >= beat.display_s && clock.beat >= doc.beats.length - 1;
    const atLastSample = currentSampleIndex(doc, clock) >= doc.samples.length - 1;
    if (atEnd || atLastSample || (clock.elapsed === 0 && clock.beat !== 0)) {
      clock.beat = 0;
      clock.elapsed = 0;
    }
    clock.playing = true;
    clock.frame = 0;
    if (reduceMotion()) {
      clock.loop = false;
      playReduced();
      draw();
      return;
    }
    if (clock.loop) return;
    clock.loop = true;
    requestAnimationFrame(step);
  };
  const togglePlay = (): void => {
    if (clock.playing) pause();
    else play();
  };
  const seekBySample = (delta: number): void => {
    pause();
    stepSample(doc, clock, delta);
    draw();
  };
  const abort = new AbortController();
  mount.play.addEventListener("click", play, { signal: abort.signal });
  mount.pause.addEventListener("click", pause, { signal: abort.signal });
  mount.replay.addEventListener("click", () => {
    clock.beat = 0;
    clock.elapsed = 0;
    play();
  }, { signal: abort.signal });
  mount.beatButtons.forEach((button, index) => {
    button.addEventListener("click", () => {
      pause();
      clock.beat = index;
      clock.elapsed = 0;
      draw();
    }, { signal: abort.signal });
  });
  let interactive = true;
  const setCamera = (preset: CameraPreset): void => {
    if (disposed || paused || !interactive) return;
    cameraPreset = preset;
    draw();
  };
  const resetCamera = (): void => {
    if (disposed || paused || !interactive || mount.cameraReset.hidden || mount.cameraReset.disabled) return;
    try {
      setCamera(resetAccessCameraPreset(cameraPreset));
      mount.resetStatus.textContent = VIEWPORT_RESET_ANNOUNCEMENT;
    } catch {
      // 降级模式下保持只读，不抛到页面。
    }
  };
  mount.cameraWide.addEventListener("click", () => setCamera("wide"), { signal: abort.signal });
  mount.cameraSatellite.addEventListener("click", () => setCamera("satellite"), { signal: abort.signal });
  mount.cameraReset.addEventListener("click", resetCamera, { signal: abort.signal });
  const keysRoot = mount.playbackKeys;
  const shortcutTarget = (event: KeyboardEvent) => {
    const node = event.target;
    if (!(node instanceof HTMLElement)) return null;
    return {
      tagName: node.tagName,
      isContentEditable: node.isContentEditable || node.closest("[contenteditable=''], [contenteditable='true']") !== null,
    };
  };
  const onAccessKey = (event: KeyboardEvent): void => {
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    if (shortcutDialogOpen()) return;
    if (isTypingTarget(event.target) || isEditableShortcutTarget(shortcutTarget(event))) return;
    const active = document.activeElement;
    const viewportFocused = active === mount.viewport || mount.viewport.contains(active);
    if (shouldResetViewportOnKey({
      key: event.key,
      ctrlKey: event.ctrlKey,
      metaKey: event.metaKey,
      altKey: event.altKey,
      target: shortcutTarget(event),
      viewportFocused,
      shortcutDialogOpen: shortcutDialogOpen(),
      interactive: interactive && !paused && !disposed,
    })) {
      event.preventDefault();
      resetCamera();
      return;
    }
    if (!(active instanceof Node) || (!keysRoot.contains(active) && active !== mount.viewport && !mount.viewport.contains(active))) return;
    if (event.key === " " || event.code === "Space") {
      if (active instanceof HTMLButtonElement || active instanceof HTMLAnchorElement) return;
      event.preventDefault();
      togglePlay();
      return;
    }
    if (event.key === "ArrowLeft") {
      event.preventDefault();
      seekBySample(-1);
      return;
    }
    if (event.key === "ArrowRight") {
      event.preventDefault();
      seekBySample(1);
    }
  };
  keysRoot.addEventListener("keydown", onAccessKey, { signal: abort.signal });

  markReadout(mount.status, earthNote.includes("没有载入") ? "error" : "ready", [
    `scientific_status ${doc.scientific_status}`,
    `output_marking ${doc.output_marking}`,
    doc.lighting.label,
    "姿态和位置在相邻样本之间插值，只用于显示。读数用不晚于该时刻的 Go 样本。",
    doc.display.note,
    earthNote,
  ].join("\n"));
  if (host) clearViewportFallback(host);
  draw();

  const meshMeter = byteMeter(mount.status, "网格已接收字节");
  try {
    const gltf = await loadGltf(mount.gltfUrl, meshMeter.report);
    if (!mountStillCurrent(options) || disposed) {
      disposeObject3D(gltf.scene);
      meshMeter.remove();
      abort.abort();
      observer?.disconnect();
      stopReduceTimer();
      disposeObject3D(scene);
      renderer.dispose();
      return null;
    }
    satellite.add(gltf.scene);
    meshReady = true;
    draw();
  } catch (error) {
    if (!mountStillCurrent(options) || disposed) {
      meshMeter.remove();
      abort.abort();
      observer?.disconnect();
      stopReduceTimer();
      disposeObject3D(scene);
      renderer.dispose();
      return null;
    }
    mount.status.dataset.state = "error";
    mount.status.textContent += `\n读取失败。网格没有载入。${messageOf(error)} 轨道和采样仍可播放。`;
  } finally {
    meshMeter.remove();
  }

  const context = bindWebGLContext(mount.canvas, {
    onLost: () => {
      resumePlay = clock.playing;
      pause();
      paused = true;
      interactive = false;
      setViewportResetAvailable(mount.cameraGroup, false);
      if (host) showViewportFallback(host, WEBGL_CONTEXT_LOST_TEXT, "error");
    },
    onRestored: () => {
      paused = false;
      interactive = true;
      setViewportResetAvailable(mount.cameraGroup, true);
      if (host) clearViewportFallback(host);
      resize();
      if (resumePlay) play();
      resumePlay = false;
    },
  });

  const onPageHide = (): void => {
    dispose();
  };
  window.addEventListener("pagehide", onPageHide);

  const dispose = (): void => {
    if (disposed) return;
    disposed = true;
    paused = true;
    clock.playing = false;
    clock.loop = false;
    stopReduceTimer();
    abort.abort();
    window.removeEventListener("pagehide", onPageHide);
    context.unbind();
    observer?.disconnect();
    disposeObject3D(scene);
    renderer.dispose();
    if (host) clearViewportFallback(host);
    mount.resetStatus.textContent = "";
    mount.canvas = replaceCanvas(mount.canvas);
  };

  return { dispose };
}

function showWebGLUnavailable(mount: AccessMount, host: HTMLElement | null): void {
  markReadout(mount.status, "error", WEBGL_UNAVAILABLE_TEXT);
  setViewportResetAvailable(mount.cameraGroup, false);
  if (host) showViewportFallback(host, WEBGL_UNAVAILABLE_TEXT, "error");
}

function idleHandle(mount: AccessMount): ViewportHandle {
  return idleViewportHandle(mount.canvas);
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
  preset: CameraPreset,
  snap: boolean,
): void {
  let position: THREE.Vector3;
  let look: THREE.Vector3;
  const viewpoint = preset === "wide" ? "wide" : preset === "satellite" ? "slew" : beat.viewpoint;
  if (viewpoint === "magnify") {
    position = magnifyCamera(doc, beat, elapsed, snap);
    look = frameToThree(doc.magnify.look_at_f_m);
    camera.fov = 50;
    camera.near = 200;
    camera.far = 2.5e6;
  } else if (viewpoint === "wide") {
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

function magnifyCamera(doc: AccessDocument, beat: AccessBeat, elapsed: number, snap: boolean): THREE.Vector3 {
  const path = doc.magnify.camera_f_m;
  const last = path.length - 1;
  const u = beat.display_s <= 0 ? 1 : Math.min(1, Math.max(0, elapsed / beat.display_s));
  if (snap) {
    const point = path[Math.round(u * last)] ?? path[0];
    return point ? frameToThree(point) : new THREE.Vector3();
  }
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

function sampleIndex(samples: AccessSample[], sample: AccessSample): number {
  const index = samples.indexOf(sample);
  return index < 0 ? 0 : index;
}

function currentSampleIndex(doc: AccessDocument, clock: { beat: number; elapsed: number }): number {
  const beat = doc.beats[clock.beat];
  if (!beat) return 0;
  const bracket = samplesAround(doc.samples, orbitTime(beat, clock.elapsed));
  return sampleIndex(doc.samples, bracket.a);
}

function beatIndexForTime(doc: AccessDocument, time: number, prefer: number): number {
  const preferred = doc.beats[prefer];
  if (preferred && time + 1e-9 >= preferred.orbit_t0_s && time - 1e-9 <= preferred.orbit_t1_s) return prefer;
  for (let i = 0; i < doc.beats.length; i += 1) {
    const beat = doc.beats[i];
    if (!beat) continue;
    if (time + 1e-9 >= beat.orbit_t0_s && time - 1e-9 <= beat.orbit_t1_s) return i;
  }
  return prefer;
}

function seekSample(doc: AccessDocument, clock: { beat: number; elapsed: number }, index: number): void {
  const sample = doc.samples[index];
  if (!sample) return;
  const beatIndex = beatIndexForTime(doc, sample.time_s, clock.beat);
  const beat = doc.beats[beatIndex];
  clock.beat = beatIndex;
  if (!beat || beat.display_s <= 0 || beat.orbit_t0_s === beat.orbit_t1_s) {
    clock.elapsed = 0;
    return;
  }
  const span = beat.orbit_t1_s - beat.orbit_t0_s;
  const u = span === 0 ? 0 : Math.min(1, Math.max(0, (sample.time_s - beat.orbit_t0_s) / span));
  clock.elapsed = beat.display_s * u;
}

function stepSample(doc: AccessDocument, clock: { beat: number; elapsed: number }, delta: number): boolean {
  const current = currentSampleIndex(doc, clock);
  const next = Math.min(doc.samples.length - 1, Math.max(0, current + delta));
  if (next === current) return false;
  seekSample(doc, clock, next);
  return true;
}

function shortcutDialogOpen(): boolean {
  const layer = document.querySelector(".shortcut-layer");
  return layer instanceof HTMLElement && layer.hidden === false;
}

function isTypingTarget(target: EventTarget | null): boolean {
  return target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement || target instanceof HTMLSelectElement;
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

