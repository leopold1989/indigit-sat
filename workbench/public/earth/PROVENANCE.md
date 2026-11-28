# 自然色地球影像

工作台现在贴的是 `land-ocean-ice-2048.jpg`。它只给成像过境里的 Three.js 地球做显示。它不是测量，不是谷歌地球，不使用谷歌影像或商标。它贴在轨道几何帧上，不是地固坐标，没有历元，也不标地名。科学状态是未验证。输出标记是 simulated。

陆地颜色来自这张公开影像。工作台不再给大陆另上一层色，也不再描粗白岸线。明暗和淡淡的边缘晕光只读成像夹具已经发表的 `sun_direction_f`。那不是温度，不是地球红外，也不是方案级温度包络。

## 影像

- 数据集：NASA Visible Earth，Blue Marble。陆地、浅水与晕渲地形。Reto Stöckli 作地表与浅水，Robert Simmon 作海洋配色与合成。NASA Goddard Space Flight Center。照片编号 G57730。
- 公开页：https://visibleearth.nasa.gov/images/57752/blue-marble-land-surface-shallow-water-and-shaded-topography
- 许可：美国政府作品。NASA 影像一般不受版权保护，可以再分发。不使用 NASA 标识。本文件不按谷歌地球或谷歌地图的条款取得。
- 字节来源：2048×1024 的 `land_ocean_ice_2048.jpg`。登记副本在 `docs/references/land/land_ocean_ice_2048.jpg`，REF-034。
- 取得地址：https://upload.wikimedia.org/wikipedia/commons/c/cd/Land_ocean_ice_2048.jpg
- 说明：直接的 eoimages 主机在准备这份副本时没有连上。维基共享资源上的同名文件页还带有一次许可迁移留下的 CC BY-SA 3.0 标签。这里依据的是 NASA 对这幅政府作品的公开地位，并署名 NASA GSFC、Stöckli 与 Simmon。
- texture_sha256: d4dc80a6ef571939d0abe04a9bed3d3d1e6cd63e59514be1c5e43a6b069e6f1e
- 尺寸：2048×1024，等经纬度。北在上，经度 −180 在左。工作台按原字节使用，没有重采样。
- 贴图过滤：线性放大，带 mipmap 的线性缩小，并使用各向异性过滤。海洋只加很淡的高光。

## 先前的示意掩膜

`land-ocean-mask.png` 仍留在这个目录，供 `workbench/tools/rasterize-land-mask.py` 对照。工作台不再用它填色，也不再画粗白岸线。

- 数据集：Natural Earth 1:110m Land，公有领域。
- 条款：https://www.naturalearthdata.com/about/terms-of-use/
- 登记：docs/REFERENCES.md 的 REF-033
- source_sha256: 9e0729ee253ca7d7a5c4ae9395fb1902264c5377c52e224d13dd85010e2835d9
- mask_sha256: fad2bd20dbe41f305e238a0b2db4267b8b18b5796ff26422e0f5fbb2d30a9001
