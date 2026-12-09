#!/usr/bin/env node
// Usage: node capture_prompt.js <trajectory.json> <description.md của đúng task đó> [out=../prompt_template.md]
// Lấy prompt đầu tiên mà agent nhận trong một run thật trên platform (tải bằng
//   shipd runs download <challenge-id> --run <runId> --artifact trajectory -d <dir>),
// thay đoạn description bằng {{DESCRIPTION}} và ghi thành prompt_template.md.
// Ưu tiên run của Vega (harness claude_code) để giống rollout local nhất.
const fs = require("fs"), path = require("path");
const [trajFile, descFile, outArg] = process.argv.slice(2);
if (!trajFile || !descFile) { console.error("usage: node capture_prompt.js <trajectory.json> <description.md> [out]"); process.exit(2); }
const out = outArg || path.join(__dirname, "..", "prompt_template.md");
const desc = fs.readFileSync(descFile, "utf8").trim();
const raw = fs.readFileSync(trajFile, "utf8");

// Trajectory có thể là JSON hoặc JSONL; tìm chuỗi dài nhất chứa câu đầu của description.
const firstLine = desc.split("\n").find((l) => l.trim()).trim().slice(0, 80);
let best = null;
function visit(v) {
  if (typeof v === "string") { if (v.includes(firstLine) && (!best || v.length < best.length || !best.includes(firstLine))) best = v; return; }
  if (Array.isArray(v)) return v.forEach(visit);
  if (v && typeof v === "object") Object.values(v).forEach(visit);
}
const docs = [];
try { docs.push(JSON.parse(raw)); } catch { raw.split("\n").forEach((l) => { try { docs.push(JSON.parse(l)); } catch {} }); }
docs.forEach(visit);
if (!best) { console.error("không tìm thấy description trong trajectory: kiểm lại file và đúng task"); process.exit(1); }

const start = best.indexOf(firstLine);
const lastLine = desc.split("\n").filter((l) => l.trim()).pop().trim().slice(-60);
const end = best.indexOf(lastLine, start) >= 0 ? best.indexOf(lastLine, start) + lastLine.length : start + desc.length;
const tpl = best.slice(0, start) + "{{DESCRIPTION}}" + best.slice(end);
fs.writeFileSync(out, tpl);
fs.writeFileSync(out + ".verified", `nguồn: ${path.resolve(trajFile)}\nngày: ${new Date().toISOString().slice(0, 10)}\n`);
console.log(`đã ghi ${out} (${tpl.length} ký tự; phần quanh description: ${start} trước, ${best.length - end} sau)`);
