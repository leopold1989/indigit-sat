# Orekit 地影时长基准

这是一次性的 Java 程序，用来在 2026-11-27 跑出 Orekit 13.1.10 的圆锥本影时长。它不是 Go 默认路径，不由 `go test` 调用，也不是插件宿主。jar 没有放进仓库。

权威地影时长仍是 Go 里的圆柱本影。这个程序只打印参考时长。输出是 simulated，科学状态是 unverified。不是飞行预测，也不是 STK 或 GMAT 的替代。

## 当时的运行

运行环境是 OpenJDK 21.0.13.0.3。确认运行时间 2026-11-27T12:49:27Z。Maven 没有安装。jar 从 Maven Central 下载：

- `org.orekit:orekit:13.1.10`
- Hipparchus 4.0.3：core、filtering、fitting、geometry、ode、optim、stat

散列写在 docs/REFERENCES.md 的 REF-027，也写在 `configs/reference/orekit-eclipse-umbra.json`。sources jar 只用来读检测器源码，不放进运行时类路径。

编译和运行示例（jar 目录自备，不要提交）：

```bash
CP=$(echo /path/to/jars/*.jar | tr ' ' ':')
javac --release 21 -cp "$CP" -d /tmp/orekit-bench EclipseBench.java
java -cp "/tmp/orekit-bench:$CP" EclipseBench
```

记下的时长在 `configs/reference/orekit-eclipse-umbra.json`。方案 A 的圆锥本影是 0 s，没有事件。方案 B 的圆锥本影是 2053.227009085239 s，有一次进入和一次离开。同一几何上的圆柱检测器给出 2062.580341274737 s，只用来核对轨道，不进入发表对照。

GMAT 没有运行。没有把两个开源库拼进同一次对照。
