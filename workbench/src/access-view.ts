import * as THREE from "three";
import { createAtmosphereMaterial, createEarthMaterial, EARTH_TEXTURE_PATH, loadEarthTexture } from "./earth-texture.ts";
import { loadGltf } from "./load-gltf.ts";
import { publicUrl } from "./load-fixture.ts";
import { byteMeter, markReadout } from "./state-line.ts";
import { FRAME_AXIS_MAP, type AccessDocument } from "./parse-access.ts";
import type { AccessMount } from "./render-access.ts";
import { writeReadout, writeSampleStatus } from "./render-access.ts";
import {
  VIEWPORT_RESET_ANNOUNCEMENT,
  resetAccessCameraPreset,
  shouldResetViewportOnKey,
} from "./viewport-camera.ts";
import { isEditableShortcutTarget, shortcutDialogOpen, shortcutTargetFromEvent } from "./ui/shortcut-help.ts";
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
import {
  arcLines,
  currentSampleIndex,
  frameToThree,
  loop,
  marker,
  orbitTime,
  placeBoresight,
  placeCamera,
  placeFootprint,
  placeSatellite,
  placeSegment,
  polyline,
  poseOf,
  readoutLines,
  sampleIndex,
  samplesAround,
  segment,
  stepSample,
  type CameraPreset,
} from "./access-view-math.ts";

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
  const onAccessKey = (event: KeyboardEvent): void => {
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    if (shortcutDialogOpen()) return;
    const target = shortcutTargetFromEvent(event);
    if (isEditableShortcutTarget(target)) return;
    const active = document.activeElement;
    const viewportFocused = active === mount.viewport || mount.viewport.contains(active);
    if (shouldResetViewportOnKey({
      key: event.key,
      ctrlKey: event.ctrlKey,
      metaKey: event.metaKey,
      altKey: event.altKey,
      target,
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
