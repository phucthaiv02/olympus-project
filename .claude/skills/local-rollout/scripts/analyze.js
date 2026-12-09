#!/usr/bin/env node
// Usage: node analyze.js <stream.jsonl | trajectory.json> [--threshold 500000] [--json]
// Tóm tắt một rollout để đánh giá: agent làm gì theo từng giai đoạn, sửa file nào, chạy test bao nhiêu lần,
// lỗi môi trường, context tăng thế nào, kết thúc ra sao. In Markdown (hoặc JSON với --json).
// Đọc được: stream-json của `claude -p` (rollout local) và trajectory ATIF của platform (Vega và Orion).
// Chỉ đưa ra số liệu và tín hiệu; quyết định sửa description hay đổi task do người đánh giá đưa ra (xem SKILL.md).
const fs = require("fs"), path = require("path"), { execFileSync } = require("child_process");
const args = process.argv.slice(2);
const file = args[0];
if (!file) { console.error("usage: node analyze.js <stream.jsonl|trajectory.json> [--threshold N] [--json]"); process.exit(2); }
const opt = (k, d) => { const i = args.indexOf(k); return i > 0 ? args[i + 1] : d; };
const THRESHOLD = Number(opt("--threshold", 500000));
const asJson = args.includes("--json");

// ---------- chuẩn hoá: calls [{name, input, output, isError}], requests [size], ending ----------
const calls = [], byCallId = new Map(); let requests = [], ending = { result: null, lastText: "" };
const text = fs.readFileSync(file, "utf8");
const str = (v) => (typeof v === "string" ? v : Array.isArray(v) ? v.map((x) => (x && x.text) || (typeof x === "string" ? x : "")).join("\n") : v == null ? "" : JSON.stringify(v));
function addCall(id, name, input) { const c = { name, input: input || {}, output: "", isError: false }; calls.push(c); if (id) byCallId.set(id, c); }
function addResult(id, content, isError) { const c = byCallId.get(id); if (!c) return; c.output = str(content); c.isError = !!isError; }

if (text.trimStart().startsWith("{") && text.includes('"schema_version"')) {
  const j = JSON.parse(text);
  for (const s of j.steps || []) {
    for (const t of s.tool_calls || []) addCall(t.tool_call_id, t.function_name, t.arguments);
    for (const r of (s.observation && s.observation.results) || []) addResult(r.source_call_id, r.content, false);
    if (s.source === "agent" && s.message) ending.lastText = str(s.message);
    if (s.metrics) requests.push((s.metrics.prompt_tokens || 0) + (s.metrics.completion_tokens || 0));
    if (s.extra && s.extra.stop_reason) ending.result = s.extra.stop_reason;
  }
  const fx = (j.final_metrics && j.final_metrics.extra) || {};
  if (Array.isArray(fx.per_request_usage)) requests = fx.per_request_usage.map((r) => (r.input_tokens || 0) + (r.output_tokens || 0));
} else {
  const seen = new Map();
  for (const line of text.split("\n")) {
    if (!line.trim()) continue; let e; try { e = JSON.parse(line); } catch { continue; }
    if (e.type === "assistant" && e.message) {
      const u = e.message.usage; if (u) seen.set(e.message.id || seen.size, (u.input_tokens || 0) + (u.cache_creation_input_tokens || 0) + (u.cache_read_input_tokens || 0) + (u.output_tokens || 0));
      for (const b of e.message.content || []) {
        if (b.type === "tool_use") addCall(b.id, b.name, b.input);
        else if (b.type === "text" && b.text.trim()) ending.lastText = b.text;
      }
    } else if (e.type === "user" && e.message && Array.isArray(e.message.content)) {
      for (const b of e.message.content) if (b.type === "tool_result") addResult(b.tool_use_id, b.content, b.is_error);
    } else if (e.type === "result") { ending.result = e.subtype; if (e.result) ending.lastText = e.result; }
  }
  requests = [...seen.values()];
}

// ---------- phân loại từng call ----------
const cmdOf = (c) => String(c.input.command || c.input.cmd || (Array.isArray(c.input.command) ? c.input.command.join(" ") : "") || "");
const RX = {
  test: /\b(go test|pytest|py\.test|cargo (test|nextest)|npm (run )?test|yarn test|pnpm test|jest|vitest|ctest|mvn\b.*\btest|gradle\b.*\btest|make (test|check)|tox|\.\/test\.sh|unittest)\b/,
  install: /\b(pip3? install|go get|go install \S+@|npm (install|i)\b|yarn add|pnpm add|apt(-get)? install|apk add|cargo install|curl|wget|go mod download)\b/,
  build: /\b(go (build|vet|run)|cargo (build|check|run)|make\b|tsc\b|npm run build|cmake|gcc|g\+\+|clang|mvn|gradle|javac|python3? -m (compileall|py_compile))\b/,
  edit: /(\bopen\([^)]*['"]w['"]|\.write_text\(|\bsed -i\b|\bcat\s*>|\btee\b|\bperl -pi\b|>\s*[\w./-]+\.\w+\s*(<<|$))/,
  search: /^\s*(grep|rg|find|ls|tree|git (log|grep|show|blame)|fd)\b/,
  read: /^\s*(cat|sed -n|head|tail|nl|less|awk)\b/,
  git: /^\s*git (diff|status|stash|checkout|restore|add|commit)\b/,
};
function kind(c) {
  const n = c.name;
  if (/^(Edit|MultiEdit|Write|NotebookEdit|apply_patch)$/.test(n)) return "edit";
  if (/^(Read)$/.test(n)) return "read";
  if (/^(Grep|Glob|LS)$/.test(n)) return "search";
  if (/^(TodoWrite|update_plan|ToolSearch|Task|Agent)$/.test(n)) return "plan";
  const cmd = cmdOf(c); if (!cmd) return n === "write_stdin" ? "run" : "other";
  for (const k of ["test", "install", "build", "edit", "git", "search", "read"]) if (RX[k].test(cmd)) return k;
  return "run";
}
const ENV_RX = /(command not found|not installed|ModuleNotFoundError|No module named|cannot find package|no required module provides|Could not resolve host|Temporary failure in name resolution|Network is unreachable|Connection refused|Permission denied|No space left|Killed\b|out of memory)/i;
const HARMLESS_RX = /(writing stat cache|go-build.*permission denied)/i;
const FAIL_RX = /(Exit code [1-9]|exited with code [1-9]|\bFAIL\b|panic:|Traceback \(most recent call last\)|error(\[E\d+\])?:)/;
const TEST_FILE_RX = /(_test\.go$|(^|\/)test_[^/]*\.py$|_test\.py$|(^|\/)tests?\/|__tests__|\.(spec|test)\.[jt]sx?$|Test[^/]*\.java$)/;
for (const c of calls) {
  c.kind = kind(c);
  c.failed = c.isError || FAIL_RX.test(c.output.slice(0, 4000)) ;
  c.env = c.output.slice(0, 4000).split("\n").some((l) => ENV_RX.test(l) && !HARMLESS_RX.test(l));
  c.files = [];
  if (c.input.file_path) c.files.push(c.input.file_path);
  if (c.name === "apply_patch") for (const m of String(c.input.input || c.input.patch || "").matchAll(/^\*\*\* (?:Update|Add|Delete) File: (.+)$/gm)) c.files.push(m[1].trim());
  if (c.kind === "edit" && !c.files.length) {
    const cmd = cmdOf(c);
    for (const m of cmd.matchAll(/\b(?:p|path|f|fn|file)\s*=\s*['"]([^'"\s]+\.\w+)['"]/g)) c.files.push(m[1]);
    for (const m of cmd.matchAll(/open\(\s*['"]([^'"]+)['"]\s*,\s*['"]w/g)) c.files.push(m[1]);
    for (const m of cmd.matchAll(/(?:cat\s*>|tee)\s+([\w./-]+\.\w+)/g)) c.files.push(m[1]);
    const sm = cmd.match(/\bsed -i(?:\s+'[^']*'|\s+"[^"]*"|\s+-e\s+\S+)+\s+([\w./-]+(?:\s+[\w./-]+)*)/); if (sm) c.files.push(...sm[1].split(/\s+/));
  }
  const cdOut = (cmdOf(c).match(/\bcd\s+(\/(?!app(?:\/|\s|$))[^\s;&|]+)/) || [])[1];
  if (cdOut) c.files = c.files.map((f) => (f.startsWith("/") ? f : cdOut.replace(/\/$/, "") + "/" + f));
  c.files = [...new Set(c.files.map((f) => f.replace(/^\/app\//, "")))];
}

// ---------- số liệu ----------
const count = (pred) => calls.filter(pred).length;
const byKind = {}; for (const c of calls) byKind[c.kind] = (byKind[c.kind] || 0) + 1;
const firstEdit = calls.findIndex((c) => c.kind === "edit");
const edited = {}; for (const c of calls) if (c.kind === "edit") for (const f of c.files) edited[f] = (edited[f] || 0) + 1;
const outside = Object.keys(edited).filter((f) => f.startsWith("/"));
const editedFiles = Object.entries(edited).filter(([f]) => !f.startsWith("/")).sort((a, b) => b[1] - a[1]);
const testFilesEdited = editedFiles.filter(([f]) => TEST_FILE_RX.test(f)).map(([f]) => f);
const testRuns = calls.filter((c) => c.kind === "test");
const lastTest = testRuns[testRuns.length - 1];
const envErrors = calls.filter((c) => c.env).map((c) => `${cmdOf(c).slice(0, 80) || c.name}: ${(c.output.match(ENV_RX) || [""])[0]}`);
const installs = calls.filter((c) => c.kind === "install").map((c) => cmdOf(c).slice(0, 100));
const repeats = {}; for (const c of calls) { const k = cmdOf(c).trim(); if (k) repeats[k] = (repeats[k] || 0) + 1; }
const topRepeat = Object.entries(repeats).sort((a, b) => b[1] - a[1])[0] || ["", 0];

let seq = null;
try { seq = JSON.parse(execFileSync(process.execPath, [path.join(__dirname, "seqlen.js"), file], { encoding: "utf8" })); } catch {}
const seqLen = seq ? seq.sequenceLength : null;
const pct = (p) => requests.length ? requests[Math.min(requests.length - 1, Math.floor((requests.length - 1) * p))] : 0;
const curve = [0.1, 0.25, 0.5, 0.75, 1].map((p) => `${p * 100}%: ${Math.round(pct(p) / 1000)}K`).join(", ");

// timeline: chia các call thành 8 đoạn, mỗi đoạn ghi các loại việc chính
const SEG = 8, timeline = [];
for (let i = 0; i < SEG && calls.length; i++) {
  const part = calls.slice(Math.floor((i * calls.length) / SEG), Math.floor(((i + 1) * calls.length) / SEG));
  if (!part.length) continue;
  const k = {}; part.forEach((c) => (k[c.kind] = (k[c.kind] || 0) + 1));
  const top = Object.entries(k).sort((a, b) => b[1] - a[1]).slice(0, 3).map(([n, v]) => `${n} ${v}`).join(", ");
  const files = [...new Set(part.flatMap((c) => (c.kind === "edit" ? c.files : [])))].slice(0, 4);
  timeline.push(`${i + 1}. calls ${Math.floor((i * calls.length) / SEG) + 1}-${Math.floor(((i + 1) * calls.length) / SEG)}: ${top}${files.length ? `; sửa ${files.join(", ")}` : ""}${part.some((c) => c.kind === "test" && c.failed) ? "; có test fail" : ""}`);
}

// ---------- tín hiệu ----------
const signals = [];
const short = seqLen != null && seqLen < THRESHOLD;
if (short) signals.push(`SHORT: sequence length ${seqLen} < ${THRESHOLD} (${Math.round((100 * seqLen) / THRESHOLD)}% ngưỡng)`);
if (short && /success|end_turn/.test(ending.result || "")) signals.push("STOPPED_EARLY: agent tự cho là xong trước ngưỡng → task không đủ việc để làm, xem agent đã làm những phần nào");
if (/max_turns|error/.test(ending.result || "")) signals.push(`CUT: run bị cắt (${ending.result}) → số đo chưa phản ánh hết task`);
if (calls.length && firstEdit > 0.6 * calls.length) signals.push(`EXPLORE_HEAVY: lần sửa đầu ở call ${firstEdit + 1}/${calls.length} → phần lớn công sức là đọc hiểu`);
if (firstEdit < 0 && calls.length) signals.push("NO_EDIT: agent không sửa file nào");
if (envErrors.length >= 5 || installs.length) signals.push(`ENV: ${envErrors.length} lỗi môi trường, ${installs.length} lệnh cài/tải mạng → sequence length có thể bị thổi lên bởi môi trường, không phải bởi task (sửa Dockerfile)`);
if (topRepeat[1] >= 10) signals.push(`LOOP: một lệnh chạy lặp ${topRepeat[1]} lần: ${topRepeat[0].slice(0, 80)}`);
if (editedFiles.length && editedFiles.length <= 2 && short) signals.push(`NARROW: chỉ sửa ${editedFiles.length} file → thay đổi quá hẹp`);

const report = {
  file, calls: calls.length, requests: requests.length, sequenceLength: seqLen, windows: seq && (seq.windows || (seq.stretches || []).map((s) => s.max)),
  compactions: seq ? (seq.compactions ?? ((seq.windows || []).length - 1)) : null, contextCurve: curve, byKind,
  firstEditAt: firstEdit < 0 ? null : firstEdit + 1, editedFiles: editedFiles.slice(0, 25), outsideRepo: outside, testFilesEdited,
  testRuns: testRuns.length, testRunsFailed: testRuns.filter((c) => c.failed).length, lastTestFailed: lastTest ? lastTest.failed : null,
  envErrors: envErrors.slice(0, 8), installs: installs.slice(0, 8), topRepeat: { cmd: topRepeat[0].slice(0, 120), n: topRepeat[1] },
  ending: { result: ending.result, lastText: ending.lastText.slice(0, 800) }, timeline, signals,
};
if (asJson) { console.log(JSON.stringify(report, null, 2)); process.exit(0); }

const L = [];
L.push(`# Phân tích rollout`, ``, `Nguồn: \`${file}\``, ``);
L.push(`## Con số`, ``);
L.push(`- Sequence length: **${seqLen ?? "?"}** (ngưỡng ${THRESHOLD}); cửa sổ: ${JSON.stringify(report.windows)}; compact ${report.compactions}`);
L.push(`- ${calls.length} tool call, ${requests.length} request; context theo tiến độ: ${curve}`);
L.push(`- Loại việc: ${Object.entries(byKind).sort((a, b) => b[1] - a[1]).map(([k, v]) => `${k} ${v}`).join(", ")}`);
L.push(`- Lần sửa đầu tiên: call ${report.firstEditAt ?? "không có"}${report.firstEditAt ? ` (${Math.round((100 * report.firstEditAt) / calls.length)}% tiến độ)` : ""}`);
L.push(`- Chạy test ${testRuns.length} lần, ${report.testRunsFailed} lần có lỗi; lần cuối ${report.lastTestFailed == null ? "không có" : report.lastTestFailed ? "còn lỗi" : "sạch"}`);
L.push(``, `## Diễn tiến`, ``, ...timeline, ``);
L.push(`## File agent sửa (${editedFiles.length})`, ``, ...editedFiles.slice(0, 25).map(([f, n]) => `- ${f} (${n})${TEST_FILE_RX.test(f) ? " [test]" : ""}`), ...(outside.length ? [`- ngoài repo: ${outside.join(", ")}`] : []), ``);
if (envErrors.length || installs.length) L.push(`## Môi trường`, ``, ...envErrors.slice(0, 8).map((e) => `- ${e}`), ...installs.slice(0, 8).map((e) => `- cài/tải: ${e}`), ``);
L.push(`## Kết thúc`, ``, `- Trạng thái: ${ending.result ?? "?"}`, `- Lời cuối của agent:`, ``, "```", ending.lastText.slice(0, 800), "```", ``);
L.push(`## Tín hiệu`, ``, ...(signals.length ? signals.map((s) => `- ${s}`) : ["- (không có)"]), ``);
console.log(L.join("\n"));
