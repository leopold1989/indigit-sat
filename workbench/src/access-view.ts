import * as THREE from "three";
import {
  accessViewportStatusState,
  accessViewportStatusText,
  addAccessLights,
  addAccessOrbitDecor,
  createAccessRenderer,
  disposeAccessEarth,
  idleHandle,
  loadAccessEarth,
  showWebGLUnavailable,
} from "./access-view-scene.ts";
import { loadGltf } from "./load-gltf.ts";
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
  clearViewportFallback,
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
  orbitTime,
  placeBoresight,
  placeCamera,
  placeFootprint,
  placeSatellite,
  placeSegment,
  poseOf,
  readoutLines,
  sampleIndex,
  samplesAround,
  type CameraPreset,
} from "./access-view-math.ts";
import { createAccessClock, createAccessPlayback } from "./access-view-playback.ts";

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
    renderer = createAccessRenderer(mount.canvas);
  } catch {
    showWebGLUnavailable(mount, host);
    return idleHandle(mount);
  }

  const scene = new THREE.Scene();
  scene.background = null;
  const sunDisplay = addAccessLights(scene, doc);

  const earthBundle = await loadAccessEarth(mount, doc, renderer, sunDisplay);
  if (!mountStillCurrent(options)) {
    disposeAccessEarth(earthBundle);
    renderer.dispose();
    return null;
  }
  scene.add(earthBundle.earth);
  if (earthBundle.atmosphere) scene.add(earthBundle.atmosphere);
  const { schematic, boresight, bodyAxis, footprint, satellite } = addAccessOrbitDecor(scene, doc);
  let meshReady = false;

  const camera = new THREE.PerspectiveCamera(50, 1, 1000, 8e7);
  const clock = createAccessClock();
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

  const playback = createAccessPlayback({
    doc,
    clock,
    draw,
    reduceMotion,
    halted: () => disposed || paused,
  });
  const { stopReduceTimer, pause, play, togglePlay, seekBySample } = playback;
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

  markReadout(mount.status, accessViewportStatusState(earthBundle.earthNote), accessViewportStatusText(doc, earthBundle.earthNote));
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
