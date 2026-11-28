#!/usr/bin/env python3
"""把 Natural Earth 1:110m 陆地多边形栅格成示意海陆掩膜。

红通道：255 是陆地，0 是海洋。
绿通道：255 是岸线轮廓，0 是其余。
这个掩膜只供工作台显示。贴到轨道几何帧上不是地固坐标，也没有历元。

用法（在仓库根目录）：
  python3 workbench/tools/rasterize-land-mask.py
"""

from __future__ import annotations

import json
import math
import struct
import zlib
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SOURCE = ROOT / "docs" / "references" / "land" / "ne_110m_land.geojson"
OUT = ROOT / "workbench" / "public" / "earth" / "land-ocean-mask.png"
WIDTH = 1024
HEIGHT = 512
COAST_RADIUS = 2


def write_png(path: Path, width: int, height: int, rgba: bytes) -> None:
    if len(rgba) != width * height * 4:
        raise SystemExit("PNG 字节数不对")

    def chunk(tag: bytes, data: bytes) -> bytes:
        crc = zlib.crc32(tag + data) & 0xFFFFFFFF
        return struct.pack(">I", len(data)) + tag + data + struct.pack(">I", crc)

    stride = width * 4
    rows = [b"\x00" + rgba[y * stride : (y + 1) * stride] for y in range(height)]
    ihdr = struct.pack(">IIBBBBB", width, height, 8, 6, 0, 0, 0)
    png = b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", ihdr) + chunk(b"IDAT", zlib.compress(b"".join(rows), 9)) + chunk(b"IEND", b"")
    path.write_bytes(png)


def project(lon: float, lat: float) -> tuple[float, float]:
    return ((lon + 180.0) / 360.0 * WIDTH, (90.0 - lat) / 180.0 * HEIGHT)


def rasterize(features: list[dict[str, object]]) -> bytearray:
    land = bytearray(WIDTH * HEIGHT)
    buckets: list[list[float]] = [[] for _ in range(HEIGHT)]
    odd_rows = 0
    for feature in features:
        geometry = feature["geometry"]
        if not isinstance(geometry, dict) or geometry.get("type") != "Polygon":
            raise SystemExit("只接受 Polygon")
        coordinates = geometry["coordinates"]
        if not isinstance(coordinates, list):
            raise SystemExit("多边形坐标不对")
        for ring in coordinates:
            if not isinstance(ring, list):
                raise SystemExit("环坐标不对")
            points = [(float(point[0]), float(point[1])) for point in ring]
            for (lon1, lat1), (lon2, lat2) in zip(points, points[1:]):
                # 日期变更线两侧的同一点。Antarctica 在南极有一条 180° 到 −180° 的缝，不是岸线。
                if abs(lon1 - lon2) > 180.0:
                    continue
                x1, y1 = project(lon1, lat1)
                x2, y2 = project(lon2, lat2)
                if y1 == y2:
                    continue
                if y1 > y2:
                    x1, y1, x2, y2 = x2, y2, x1, y1
                dy = y2 - y1
                y_lo = max(0, math.ceil(y1 - 0.5 - 1e-9))
                y_hi = min(HEIGHT, math.ceil(y2 - 0.5 - 1e-9))
                for y in range(y_lo, y_hi):
                    sample = y + 0.5
                    if sample < y1 or sample >= y2:
                        continue
                    buckets[y].append(x1 + (sample - y1) / dy * (x2 - x1))
    for y, xs in enumerate(buckets):
        if not xs:
            continue
        if len(xs) % 2 == 1:
            odd_rows += 1
            xs = xs[:-1]
        xs.sort()
        for k in range(0, len(xs), 2):
            xa = xs[k]
            xb = xs[k + 1]
            i0 = max(0, math.ceil(xa - 0.5 - 1e-9))
            i1 = min(WIDTH, math.ceil(xb - 0.5 - 1e-9))
            for i in range(i0, i1):
                land[y * WIDTH + i] = 1
    if odd_rows:
        print(f"warning: dropped an unpaired crossing on {odd_rows} rows")
    return land


def coastline(land: bytearray) -> bytearray:
    coast = bytearray(WIDTH * HEIGHT)
    for j in range(HEIGHT):
        for i in range(WIDTH):
            if land[j * WIDTH + i] == 0:
                continue
            shore = False
            for dj in (-1, 0, 1):
                jj = j + dj
                if jj < 0 or jj >= HEIGHT:
                    continue
                for di in (-1, 0, 1):
                    if di == 0 and dj == 0:
                        continue
                    if land[jj * WIDTH + (i + di) % WIDTH] == 0:
                        shore = True
                        break
                if shore:
                    break
            if shore:
                coast[j * WIDTH + i] = 1
    if COAST_RADIUS <= 0:
        return coast
    grown = bytearray(coast)
    for j in range(HEIGHT):
        for i in range(WIDTH):
            if coast[j * WIDTH + i] == 0:
                continue
            for dj in range(-COAST_RADIUS, COAST_RADIUS + 1):
                jj = j + dj
                if jj < 0 or jj >= HEIGHT:
                    continue
                for di in range(-COAST_RADIUS, COAST_RADIUS + 1):
                    if max(abs(di), abs(dj)) > COAST_RADIUS:
                        continue
                    grown[jj * WIDTH + (i + di) % WIDTH] = 1
    return grown


def sample(land: bytearray, lon: float, lat: float) -> int:
    i = min(WIDTH - 1, max(0, math.floor((lon + 180.0) / 360.0 * WIDTH)))
    j = min(HEIGHT - 1, max(0, math.floor((90.0 - lat) / 180.0 * HEIGHT)))
    return land[j * WIDTH + i]


def main() -> None:
    document = json.loads(SOURCE.read_text(encoding="utf-8"))
    features = document["features"]
    land = rasterize(features)
    coast = coastline(land)
    rgba = bytearray(WIDTH * HEIGHT * 4)
    land_pixels = 0
    coast_pixels = 0
    for n in range(WIDTH * HEIGHT):
        base = n * 4
        if land[n]:
            rgba[base] = 255
            land_pixels += 1
        if coast[n]:
            rgba[base + 1] = 255
            coast_pixels += 1
        rgba[base + 3] = 255
    OUT.parent.mkdir(parents=True, exist_ok=True)
    write_png(OUT, WIDTH, HEIGHT, bytes(rgba))
    checks = [
        (22.0, 5.0, 1),
        (10.0, 51.0, 1),
        (-100.0, 40.0, 1),
        (134.0, -25.0, 1),
        (78.0, 22.0, 1),
        (-43.0, -22.0, 1),
        (0.0, -86.0, 1),
        (0.0, 0.0, 0),
        (160.0, 0.0, 0),
        (-30.0, 30.0, 0),
        (0.0, 82.0, 0),
    ]
    failed = False
    for lon, lat, expect in checks:
        got = sample(land, lon, lat)
        if got != expect:
            failed = True
            print(f"miss {lon},{lat}: got {got}, expect {expect}")
    fraction = land_pixels / (WIDTH * HEIGHT)
    print(f"land_pixels {land_pixels} fraction {fraction:.4f} coast_pixels {coast_pixels} bytes {OUT.stat().st_size}")
    if failed or not (0.25 < fraction < 0.55) or coast_pixels < 1000:
        raise SystemExit("掩膜没有通过示意抽查")


if __name__ == "__main__":
    main()
