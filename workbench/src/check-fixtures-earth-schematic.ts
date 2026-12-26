import { expect, fixtures, repo, workbench } from "./check-fixtures-shared.ts";
import { frameToDisplay, sphereNormalFromUv, sunFacing, terminatorWeight, uvFromDisplayNormal } from "./earth-schematic.ts";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { join } from "node:path";

export function runCheckFixturesEarthSchematic(): void {
  const access = JSON.parse(readFileSync(join(fixtures, "imaging-access.json"), "utf8")) as {
    orbit: { sun_direction_f: [number, number, number] };
  };
  const sunFrame = access.orbit.sun_direction_f;
  expect(
    sunFrame[0] === 0.9253335960605653 && sunFrame[1] === 0 && sunFrame[2] === -0.3791539740021493,
    "地球着色测试读到的太阳方向不是已发表夹具",
  );
  const sun = frameToDisplay(sunFrame);
  const dayUv = uvFromDisplayNormal(sun);
  const dayFacing = sunFacing(sphereNormalFromUv(dayUv.u, dayUv.v), sun);
  expect(dayFacing > 0.999, "向阳点的法向没有对齐已发表太阳方向");
  const day = terminatorWeight(dayFacing);
  const nightUv = uvFromDisplayNormal([-sun[0], -sun[1], -sun[2]]);
  const nightFacing = sunFacing(sphereNormalFromUv(nightUv.u, nightUv.v), sun);
  const night = terminatorWeight(nightFacing);
  expect(day > 0.9 && night < 0.1 && day > night, "已发表太阳方向没有分出昼侧和夜侧");
  const flipped = frameToDisplay([-sunFrame[0], -sunFrame[1], -sunFrame[2]]);
  const flippedDay = terminatorWeight(sunFacing(sphereNormalFromUv(dayUv.u, dayUv.v), flipped));
  expect(flippedDay < 0.1, "反转已发表太阳方向后，原向阳点没有落到夜侧");
  const equator = sphereNormalFromUv(0.5, 0.5);
  expect(Math.abs(equator[0] - 1) < 1e-9 && Math.abs(equator[1]) < 1e-9 && Math.abs(equator[2]) < 1e-9, "经度 0、赤道没有贴到显示帧 +X");

  const mask = readFileSync(join(workbench, "public/earth/land-ocean-mask.png"));
  expect(mask[0] === 0x89 && mask[1] === 0x50 && mask[2] === 0x4e && mask[3] === 0x47, "海陆掩膜不是 PNG");
  expect(mask.readUInt32BE(16) === 1024 && mask.readUInt32BE(20) === 512 && mask[24] === 8 && mask[25] === 6, "海陆掩膜不是 1024×512 的 RGBA");
  const maskHash = createHash("sha256").update(mask).digest("hex");
  const provenance = readFileSync(join(workbench, "public/earth/PROVENANCE.md"), "utf8");
  expect(provenance.includes(`mask_sha256: ${maskHash}`), "海陆掩膜哈希与出处记录不一致");
  expect(
    provenance.includes("公有领域") && provenance.includes("Natural Earth") && provenance.includes("simulated") && provenance.includes("未验证") && provenance.includes("不是温度") && provenance.includes("不是地固"),
    "海陆掩膜出处没有写明许可、示意和未验证",
  );
  const sourceHash = createHash("sha256").update(readFileSync(join(repo, "docs/references/land/ne_110m_land.geojson"))).digest("hex");
  expect(sourceHash === "9e0729ee253ca7d7a5c4ae9395fb1902264c5377c52e224d13dd85010e2835d9", "陆地多边形哈希变了");
  expect(
    readFileSync(join(repo, "docs/references/SHA256SUMS"), "utf8").includes(`${sourceHash}  land/ne_110m_land.geojson`),
    "SHA256SUMS 没有登记陆地多边形",
  );
  const texture = readFileSync(join(workbench, "public/earth/land-ocean-ice-2048.jpg"));
  expect(texture[0] === 0xff && texture[1] === 0xd8, "自然色地球影像不是 JPEG");
  const textureHash = createHash("sha256").update(texture).digest("hex");
  expect(textureHash === "d4dc80a6ef571939d0abe04a9bed3d3d1e6cd63e59514be1c5e43a6b069e6f1e", "自然色地球影像哈希变了");
  const referenceTexture = readFileSync(join(repo, "docs/references/land/land_ocean_ice_2048.jpg"));
  expect(createHash("sha256").update(referenceTexture).digest("hex") === textureHash, "参考文献里的蓝大理石影像和工作台贴图不是同一份字节");
  expect(
    provenance.includes(`texture_sha256: ${textureHash}`) && provenance.includes("NASA") && provenance.includes("公有领域") && provenance.includes("simulated") && provenance.includes("未验证") && provenance.includes("不是温度") && provenance.includes("不是地固") && provenance.includes("不是谷歌地球"),
    "自然色地球影像出处没有写明许可、示意和未验证",
  );
  expect(!provenance.includes("赤红"), "出处仍把陆地写成赤红");
  expect(
    readFileSync(join(repo, "docs/references/SHA256SUMS"), "utf8").includes(`${textureHash}  land/land_ocean_ice_2048.jpg`),
    "SHA256SUMS 没有登记蓝大理石影像",
  );

  const accessView = `${readFileSync(join(workbench, "src/access-view.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-math.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-math-geom.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-math-place.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-scene.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-playback.ts"), "utf8")}\n${readFileSync(join(workbench, "src/access-view-keys.ts"), "utf8")}`;
  const textureSource = readFileSync(join(workbench, "src/earth-texture.ts"), "utf8");
  const renderAccess = `${readFileSync(join(workbench, "src/render-access.ts"), "utf8")}\n${readFileSync(join(workbench, "src/render-access-helpers.ts"), "utf8")}`;
  const loadSource = readFileSync(join(workbench, "src/load-fixture.ts"), "utf8");
  expect(accessView.includes("doc.orbit.earth_radius_m") && accessView.includes("doc.orbit.sun_direction_f") && accessView.includes("EARTH_TEXTURE_PATH") && accessView.includes("wide_camera_f_m") && accessView.includes("WIDE_VIEW_FOV_DEG = 36"), "地球没有沿用已发表半径、太阳方向、自然色贴图和远景相机点");
  expect(accessView.includes("slew_camera_offset_f_m") && accessView.includes('cameraPreset: CameraPreset = "beat"') && accessView.includes("stepSample") && accessView.includes("ArrowLeft") && accessView.includes("ArrowRight") && accessView.includes("prefers-reduced-motion"), "过境视口没有已发表相机点、样本步进或减弱动态效果");
  expect(!accessView.includes("propagate") && !accessView.includes("kepler"), "过境视口在浏览器里另解了轨道");
  expect(!accessView.includes("cesium") && !accessView.includes("three-globe") && !textureSource.includes("cesium") && !textureSource.includes("three-globe"), "地球视图引入了别的地球引擎");
  expect(!loadSource.includes("land-ocean-mask") && !loadSource.includes("land-ocean-ice"), "地球贴图被算进了首屏读取");
  expect(!textureSource.includes("LAND_SCARLET") && !accessView.includes("赤红") && textureSource.includes("sunDirection"), "地球仍按赤红色带填陆地，或没有用太阳方向");
  expect(textureSource.includes("LinearMipmapLinearFilter") && textureSource.includes("anisotropy"), "地球贴图没有做远景过滤");
  expect(accessView.includes("fill.position.copy(sunDirection)") && accessView.includes("sunLight.position.copy(sunDirection)") && textureSource.includes("TERMINATOR_LO") && textureSource.includes("NIGHT_FILL"), "轨道视口的灯没有沿已发表太阳方向，或地球终止器被换掉了");
  expect(
    renderAccess.includes("示意") && renderAccess.includes("simulated") && renderAccess.includes("未验证") && renderAccess.includes("不是温度") && renderAccess.includes("不是地球红外") && renderAccess.includes("温度包络") && renderAccess.includes("已发表的太阳方向") && renderAccess.includes("不是谷歌地球") && renderAccess.includes("不使用谷歌影像或商标") && renderAccess.includes("不是地固坐标") && renderAccess.includes("不是 ECEF") && renderAccess.includes("没有历元") && renderAccess.includes("不编造历元") && renderAccess.includes("晨昏线") && renderAccess.includes("不标地名") && renderAccess.includes("自然色"),
    "过境视口没有写明自然色地球是示意",
  );
}