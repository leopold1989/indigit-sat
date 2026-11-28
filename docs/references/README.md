# 参考文件与校验

本目录和 [文献与数据登记](../REFERENCES.md) 是同一套登记。这里保存许可允许再分发的原始文件。2026-11-26 一批没有入库、但当时能够稳定下载的出版物，其 SHA-256 在 `EXTERNAL.tsv`。2026-11-27 的早期权衡论文（REF-017 至 REF-026）只为已经入库的文件记录 SHA-256；只登记出处的条目没有哈希。验证证据仍写在 [docs/evidence/](../evidence/README.md)，本目录的登记不是科学验证。

正文没有通读。任何条目都还不是校准集或独立验证集，也没有据此修改需求验收门槛。

## 已入库文件

`SHA256SUMS` 覆盖本目录中的原始文件，路径相对于本目录。清单不包含本说明、`EXTERNAL.tsv` 和 `fetch-and-verify.sh`。这些原始文件在 `.gitattributes` 中按二进制保存，避免换行符被改写后哈希不再相符。

`land/ne_110m_land.geojson` 是 Natural Earth 1:110m 陆地多边形，公有领域。它曾用来栅格示意海陆掩膜。`land/land_ocean_ice_2048.jpg` 是 NASA Blue Marble 的 2048×1024 影像，美国政府作品。工作台现在用这份影像做自然色地球示意。两者都不是测量，也不是验证参考，也不提供地名。

核对：

```bash
cd docs/references
./fetch-and-verify.sh
```

等价命令是 `sha256sum -c SHA256SUMS`。

## 未入库文件

`EXTERNAL.tsv` 的 `stable` 行是 2026-11-26 下载后算出的 SHA-256。对应 PDF 没有提交，原因写在登记条目里：出版物保留版权，或者 NASA 章节里含有注明“获准转载”的第三方图。

重新下载到被忽略的 `.cache/` 并核对：

```bash
cd docs/references
./fetch-and-verify.sh --fetch-external
```

`.cache/` 不得提交。

REF-017、REF-018、REF-019、REF-022、REF-024、REF-025、REF-028、REF-030、REF-031 和 REF-032 没有写入 `EXTERNAL.tsv`。这些全文的版权声明不允许再分发进本仓库，或者只作引用。本批不为它们计算或保存 SHA-256。REF-027 是 Orekit 与 Hipparchus 的 jar。许可允许再分发，但 jar 没有放进本目录。它们的 SHA-256 写在 REFERENCES.md，由 2026-11-27 的下载字节算出。不写入本目录的 `SHA256SUMS`，`fetch-and-verify.sh --fetch-external` 也不会下载它们。地影参考夹具的散列在 `configs/reference/SHA256SUMS`，那是记录下来的 JSON，不是这里的原始文献。

## 会继续更新的数据

已入库的地球指向、太阳指数、Kp/ap 和单颗卫星 GP 都是检索当日的快照。上游会追加或替换。不要用“最新”地址覆盖这些文件。以后的检索应另存文件并新增登记，而不是改写已记录的哈希。
