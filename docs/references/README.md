# 参考文件与校验

本目录和 [文献与数据登记](../REFERENCES.md) 是同一套登记。这里保存许可允许再分发的原始文件，以及没有入库的文件的 SHA-256。验证证据仍写在 [docs/evidence/](../evidence/README.md)，本目录的登记不是科学验证。

正文没有通读。任何条目都还不是校准集或独立验证集，也没有据此修改需求验收门槛。

## 已入库文件

`SHA256SUMS` 覆盖本目录中的原始文件，路径相对于本目录。清单不包含本说明、`EXTERNAL.tsv` 和 `fetch-and-verify.sh`。这些原始文件在 `.gitattributes` 中按二进制保存，避免换行符被改写后哈希不再相符。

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

## 会继续更新的数据

已入库的地球指向、太阳指数、Kp/ap 和单颗卫星 GP 都是检索当日的快照。上游会追加或替换。不要用“最新”地址覆盖这些文件。以后的检索应另存文件并新增登记，而不是改写已记录的哈希。
