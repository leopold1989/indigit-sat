# 示意海陆掩膜

这个 PNG 只给成像过境里的 Three.js 地球做显示。它不是测量，不是地固坐标，没有历元，也不标地名。科学状态是未验证。输出标记是 simulated。

陆地颜色不在这个文件里。工作台读取成像夹具已经发表的 `sun_direction_f`，把陆地从深蓝过渡到赤红。那是示意着色，不是温度，不是地球红外，也不是方案级温度包络。

## 来源

- 数据集：Natural Earth 1:110m Land，公有领域。
- 条款：https://www.naturalearthdata.com/about/terms-of-use/
- 版本：natural-earth-vector v5.1.2
- 下载：https://raw.githubusercontent.com/nvkelso/natural-earth-vector/v5.1.2/geojson/ne_110m_land.geojson
- 入库：`docs/references/land/ne_110m_land.geojson`
- 登记：docs/REFERENCES.md 的 REF-033
- source_sha256: 9e0729ee253ca7d7a5c4ae9395fb1902264c5377c52e224d13dd85010e2835d9
- source_bytes: 138160

## 栅格

- 命令：`python3 workbench/tools/rasterize-land-mask.py`
- 尺寸：1024×512，等经纬度。北在上，经度 −180 在左。
- 红通道是陆地，绿通道是岸线。岸线向四周扩了 2 个像素，只为了在远景里看得见。
- 日期变更线上、南极点的一条缝被跳过。那是多边形切口，不是岸线。
- mask_sha256: fad2bd20dbe41f305e238a0b2db4267b8b18b5796ff26422e0f5fbb2d30a9001
