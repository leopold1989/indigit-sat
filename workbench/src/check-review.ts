import { DraftConflict, readDraft } from "./draft-storage.ts";
import { newMarks, nextTodo, readPoints, undoMarks, type PointMark } from "./point-marks.ts";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { readGP } from "./catalog.ts";
import { decodeReview, encodeReview, maxNote, maxReviewBytes, previewLines, type Review } from "./review.ts";
import { maxReportBytes, parseSelection } from "./screening-selection.ts";

function fixture(path: string): string {
  return readFileSync(new URL("../public/fixtures/" + path, import.meta.url), "utf8");
}

async function snapshot(id: string) {
  const csv = fixture("catalog/gp-catnr-" + id + ".csv");
  return readGP(new TextEncoder().encode(csv).buffer, "内置快照", id);
}

export async function checkReview(): Promise<void> {
  const a = fixture("screening/pair/checks-6u.json");
  const b = fixture("screening/pair/checks-3u.json");
  const first = await snapshot("39084");
  const second = await snapshot("25544");
  const review: Review = {
    entries: [first, second], reports: [a, b], view: "detail", note: "复查 LTAN 9 h\n<备注>",
  };
  const raw = await encodeReview(review);
  const restored = await decodeReview(raw);
  assert.deepEqual(restored.entries.map((entry) => entry.raw), [first.raw, second.raw]);
  assert.match(restored.entries[0]!.source, /来源（未认证）/);
  assert.equal(restored.entries[0]!.archiveSource, first.source);
  assert.equal(restored.entries[1]!.hash, second.hash);
  assert.deepEqual(restored.reports, [a, b]);
  assert.equal(restored.note, review.note);
  assert.equal(restored.selection.kind, "pair");
  assert.equal(restored.selection.view, "detail");
  assert.equal(restored.selection.data.groups.all.length, 7);
  assert.deepEqual(restored.selection.data.groups.detail.map((row) => row.a.point.index), [3]);
  const preview = previewLines(restored).join("\n");
  assert.match(preview, /39084.*LANDSAT 8/);
  assert.match(preview, /scheme-6u-dd ↔ scheme-3u-dd · 总判定相同，原因不同/);
  assert.ok(preview.includes(review.note));
  assert.equal(await encodeReview({ ...restored, view: restored.selection.view }), raw);

  assert.deepEqual(restored.points, { marks: [], focus: null });
  const points = { marks: [{ index: 1, note: "第一个" }, { index: 3, note: "第二个" }], focus: 3 };
  const writing = encodeReview({ ...review, points });
  points.marks[0]!.note = "更新后的内容";
  const v2 = await writing;
  assert.match(v2, /review-v2/);
  const loaded = await decodeReview(v2);
  assert.equal(loaded.points.focus, 3);
  assert.equal(loaded.points.marks[0]!.note, "第一个");
  assert.match(previewLines(loaded).join(" "), /待复核 2 个点 · 序号 1、3/);
  assert.equal(await encodeReview({ ...loaded, view: loaded.selection.view }), v2);
  await assert.rejects(decodeReview(v2.replace("review-v2", "review-v1")), /版本/);
  await assert.rejects(decodeReview(v2.replace("第二个", "变更")), /SHA-256/);
  const zero = await decodeReview(await encodeReview({ ...review, view: "temp_min_c", points: { ...points, focus: null } }));
  assert.equal(zero.points.focus, null);
  assert.equal(zero.points.marks.length, 2);

  const fresh = newMarks(points.marks, [1, 2, 3, 5, 6, 6]);
  assert.deepEqual(fresh.map((m) => m.index), [2, 5, 6]);
  const batch = new Set(fresh);
  fresh[0]!.progress = "needs_data";
  fresh[1]!.note = "留存";
  const kept = undoMarks([...points.marks, ...fresh], batch);
  assert.deepEqual(kept.map((m) => m.index), [1, 3, 2, 5]);
  assert.deepEqual(undoMarks([{ index: 6, note: "" }], batch), [{ index: 6, note: "" }]);
  const queue: PointMark[] = [{ index: 0, note: "", progress: "reviewed" }, { index: 2, note: "", progress: "needs_data" }, { index: 3, note: "空" }];
  assert.equal(nextTodo(queue, 0)?.index, 2);
  assert.equal(nextTodo(queue, 2)?.index, 3);
  assert.equal(nextTodo(queue, 3)?.index, 2);
  assert.equal(nextTodo(queue.slice(0, 1), null), undefined);
  const v3 = await encodeReview({ ...review, points: { marks: queue, focus: 3 } });
  assert.match(v3, /review-v3/);
  const draft = { id: "latest", time: 123, raw: v3 };
  assert.equal(readDraft(undefined, null), null);
  assert.deepEqual(readDraft(draft), draft);
  assert.deepEqual(readDraft(draft, "latest"), draft);
  assert.throws(() => readDraft(draft, null), DraftConflict);
  assert.throws(() => readDraft(draft, "earlier"), (e: unknown) =>
    e instanceof DraftConflict && e.latest?.raw === v3);
  assert.throws(() => readDraft(undefined, "latest"), (e: unknown) =>
    e instanceof DraftConflict && e.latest === null);
  for (const invalid of [null, {}, { ...draft, id: "" }, { ...draft, time: NaN }, { ...draft, raw: {} }]) {
    assert.throws(() => readDraft(invalid), /存储格式无效/);
  }
  const progress = await decodeReview(v3);
  assert.deepEqual(progress.points.marks.map((m) => m.progress), ["reviewed", "needs_data", "pending"]);
  assert.match(previewLines(progress).join(" "), /已复核 1 · 待补数据 1/);
  assert.equal(await encodeReview({ ...progress, view: progress.selection.view }), v3);
  await assert.rejects(decodeReview(v3.replace("review-v3", "review-v2")), /旧版/);
  await assert.rejects(decodeReview(v2.replace("review-v2", "review-v3")), /处理状态/);
  for (const invalid of ["toString", "", "verified", 1, null]) {
    const marks = [{ index: 3, note: "", progress: invalid }];
    assert.throws(() => readPoints({ marks, focus: 3 }, restored.selection, true), /处理状态/);
  }
  const notes: Review = { entries: [], reports: [], view: "all", note: "待复查" };
  const onlyNote = await decodeReview(await encodeReview(notes));
  assert.equal(onlyNote.selection.kind, "empty");
  assert.deepEqual(previewLines(onlyNote), ["备注 · 待复查"]);
  const single = await decodeReview(await encodeReview({
    entries: [first], reports: [fixture("screening/scheme-3u-dd.json")], view: "unknown", note: "",
  }));
  assert.equal(single.selection.kind, "single");
  assert.equal(single.selection.view, "unknown");
  assert.equal(single.selection.data.counts.unknown, 2);
  assert.match(previewLines(single)[1]!, /数据不足/);

  await assert.rejects(decodeReview("{"), /有效的 JSON/);
  await assert.rejects(decodeReview(raw.replace("review-v1", "review-v2")), /版本/);
  await assert.rejects(decodeReview(raw.replace("复查", "跳过")), /SHA-256/);
  await assert.rejects(decodeReview(" ".repeat(maxReviewBytes + 1)), /10 MiB/);
  // 重新计算校验值后，仍应逐一拒绝无效载荷。
  async function reject(update: Partial<Review>, error: RegExp): Promise<void> {
    await assert.rejects(decodeReview(await encodeReview({ ...review, ...update })), error);
  }
  await reject({ points: { ...points, focus: null } }, /选中点/);
  await reject({ points: { ...points, focus: 1 } }, /选中点/);
  await reject({ ...notes, points }, /清单或对应报告/);
  for (const indices of [[1, 1], [1, 7], [2, 1], [-1], [1.5]]) {
    await reject({ points: { focus: 3, marks: indices.map((index) => ({ index, note: "" })) } }, /序号/);
  }
  await reject({ points: { focus: 3, marks: [{ index: 3, note: "x".repeat(241) }] } }, /备注/);
  await reject({ ...notes, note: "  " }, /没有可恢复内容/);
  await reject({ note: "a".repeat(maxNote + 1) }, /内容或数量/);
  await reject({ entries: [first, first] }, /重复快照/);
  await reject({ entries: [second, first, second] }, /内容或数量/);
  await reject({ entries: [{ ...first, raw: "404" }] }, /GP 记录/);
  await reject({ entries: [{ ...first, source: "a\nb" }] }, /来源无效/);
  await reject({ reports: [a, b, a] }, /内容或数量/);
  await reject({ reports: [a, ""] }, /报告 B/);
  await reject({ reports: [a, b.replace('"threshold": 20', '"threshold": 21')] }, /筛选条件不同/);
  await reject({ reports: [a] }, /筛选分类/);
  await reject({ reports: [] }, /筛选分类/);
  assert.throws(() => parseSelection([a], "toString"), /筛选分类/);
  assert.throws(() => parseSelection([a, b, a], "all"), /一份或两份/);
  assert.throws(() => parseSelection([" ".repeat(maxReportBytes + 1)], "all"), /2 MiB/);
}
