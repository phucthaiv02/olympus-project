#!/usr/bin/env node
// Tìm repo ứng viên cho task mới: tìm theo ngôn ngữ/chủ đề -> lọc điều kiện platform -> chấm độ sâu
// -> bỏ repo đã dùng trong thư mục task cũ -> gắn trạng thái slot từ REPO-SLOTS.csv.
// Chỉ làm phần tìm repo. Issue do skill tự viết (ISSUE.md), nên không quét issue GitHub; kiểm trùng dùng
// dup_search.sh, code_check.sh, pr_code_check.sh, issue_check.sh. Điều kiện repo/license dùng chung với repo_check.sh.
// Chỉ cần `gh` (đã đăng nhập), bash và Node >= 18.
//
//   node scout.mjs --lang go --topic "query engine" --topic "sql parser" [--min-stars 1000]
//                  [--repos 12] [--out candidates.json] [--include-used]
import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { readdirSync, readFileSync, writeFileSync, statSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const run = promisify(execFile);
const HERE = dirname(fileURLToPath(import.meta.url));
const ROOT = resolve(HERE, "..", "..", "..", "..");

const LANGS = { go: "Go", python: "Python", typescript: "TypeScript", javascript: "JavaScript", rust: "Rust", "c++": "C++", cpp: "C++", java: "Java" };
// Danh sách license cho phép nằm ở một chỗ duy nhất: repo_check.sh.
const LICENSES = new Set((readFileSync(join(HERE, "repo_check.sh"), "utf8").match(/^ALLOWED_LICENSES="([^"]*)"/m)?.[1] ?? "").split(/\s+/).filter(Boolean));
if (!LICENSES.size) { console.error("Không đọc được ALLOWED_LICENSES từ repo_check.sh"); process.exit(2); }
const CODE_EXT = /\.(go|py|ts|tsx|js|jsx|mjs|rs|cc|cpp|cxx|h|hpp|java|kt)$/;
const SKIP_DIR = /(^|\/)(test|tests|testdata|vendor|node_modules|docs?|examples?|bench|benchmarks?|fixtures?|third_party)(\/|$)/i;


// ---------- gh helpers ----------
async function gh(args, { input, ok404 = false } = {}) {
  for (let attempt = 0; attempt < 3; attempt++) {
    try {
      const { stdout } = await run("gh", args, { maxBuffer: 64 * 1024 * 1024, windowsHide: true });
      return stdout;
    } catch (e) {
      const msg = `${e.stderr || ""}${e.message}`;
      if (e.code === "ENOENT") die("Không tìm thấy `gh`. Cài: winget install GitHub.cli, rồi: gh auth login");
      if (/auth login|not logged in|authentication/i.test(msg)) die("gh chưa đăng nhập. Chạy: gh auth login");
      if (/HTTP 404/.test(msg) && ok404) return null;
      if (/rate limit|secondary|HTTP 403|HTTP 429/i.test(msg) && attempt < 2) { await sleep(8000 * (attempt + 1)); continue; }
      if (/HTTP 422|HTTP 404|HTTP 410/.test(msg)) return null;
      throw e;
    }
  }
}
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
function die(m) { console.error(m); process.exit(2); }
async function api(path, extra = []) {
  const out = await gh(["api", path, ...extra]);
  if (out == null || out === "") return null;
  try { return JSON.parse(out); } catch { return null; }
}
async function search(kind, q, extra = "") {
  const r = await api(`search/${kind}?q=${encodeURIComponent(q)}&per_page=30${extra}`);
  return r?.items ?? [];
}
async function pool(items, n, fn) {
  const res = new Array(items.length); let i = 0;
  await Promise.all(Array.from({ length: Math.min(n, items.length) }, async () => {
    while (i < items.length) { const k = i++; try { res[k] = await fn(items[k], k); } catch (e) { res[k] = { error: String(e.message || e).slice(0, 200) }; } }
  }));
  return res;
}
function monthsAgo(n) { const d = new Date(); d.setMonth(d.getMonth() - n); return d.toISOString().slice(0, 10); }

// ---------- repo đã dùng trong thư mục task cũ ----------
function usedRepos() {
  const used = new Map();
  const files = /^(SUBMISSION|TASK|task|description|CHECK-LOG|metadata)\.(md|json)$|^Dockerfile$/;
  for (const d of readdirSync(ROOT)) {
    const dir = join(ROOT, d);
    if (d.startsWith(".") || !statSync(dir).isDirectory()) continue;
    for (const f of readdirSync(dir)) {
      if (!files.test(f)) continue;
      let txt = ""; try { txt = readFileSync(join(dir, f), "utf8"); } catch { continue; }
      for (const m of txt.matchAll(/github\.com\/([\w.-]+\/[\w.-]+?)(?:\.git|\/|\s|"|\)|$)/g)) {
        const k = m[1].toLowerCase();
        if (!/^(anthropics?|shipd)/.test(k)) used.set(k, [...new Set([...(used.get(k) || []), d])]);
      }
    }
  }
  return used;
}


// ---------- 1. repo ----------
async function checkRepo(full) {
  const r = await api(`repos/${full}`);
  if (!r) return { repo: full, verdict: "LỖI: không đọc được repo" };
  const branch = r.default_branch;
  const c = await api(`repos/${full}/commits/${branch}`);
  const sha = c?.sha, last = c?.commit?.committer?.date?.slice(0, 10) ?? r.pushed_at.slice(0, 10);
  const problems = [];
  if (r.stargazers_count < 500) problems.push("stars<500");
  if (r.archived) problems.push("archived");
  if (last < monthsAgo(12)) problems.push(`không commit từ ${monthsAgo(12)}`);
  if (!Object.values(LANGS).includes(r.language)) problems.push(`language=${r.language}`);
  const lic = r.license?.spdx_id ?? "NONE";
  if (!LICENSES.has(lic)) problems.push(`license=${lic} không có trong danh sách cho phép của repo_check.sh`);
  // độ sâu: số file code (không tính test/vendor/docs) và số thư mục chứa code
  const tree = problems.length ? null : await api(`repos/${full}/git/trees/${branch}?recursive=1`);
  let files = 0, dirs = new Set(), truncated = !!tree?.truncated;
  for (const t of tree?.tree ?? []) {
    if (t.type !== "blob" || !CODE_EXT.test(t.path) || SKIP_DIR.test(t.path) || /_test\.|\.test\.|\.spec\.|test_/.test(t.path)) continue;
    files++; dirs.add(t.path.split("/").slice(0, -1).slice(0, 3).join("/"));
  }
  const depth = truncated ? 100 : Math.min(100, Math.round(Math.log2(files + 1) * 6 + Math.log2(dirs.size + 1) * 5));
  return { repo: full, stars: r.stargazers_count, lang: r.language, license: lic, last, sha, branch, files, dirs: dirs.size, truncated, depth, desc: (r.description || "").slice(0, 90), verdict: problems.length ? "LOẠI: " + problems.join(", ") : "OK" };
}


// ---------- slot ----------
async function usableSlots() {
  try {
    const { stdout } = await run("bash", [join(ROOT, ".claude/skills/slot-check/scripts/slots.sh"), "usable"], { windowsHide: true });
    return new Map(stdout.split(/\r?\n/).slice(1).filter(Boolean).map((l) => { const c = l.split(","); return [c[0].toLowerCase(), c[4]]; }));
  } catch { return null; }
}

// ---------- main ----------
function parseArgs(argv) {
  const o = { topic: [] };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--include-used") o.includeUsed = true;
    else if (a.startsWith("--")) { const k = a.slice(2); const v = argv[++i]; if (k === "topic") o.topic.push(v); else o[k] = v; }
  }
  return o;
}

const o = parseArgs(process.argv.slice(2));
const lang = LANGS[(o.lang || "").toLowerCase()] || die("Cần --lang (go|python|typescript|javascript|rust|c++|java)");
const minStars = +(o["min-stars"] || 1000), nRepos = +(o.repos || 12);
const topics = o.topic.length ? o.topic : [""];
const used = usedRepos();
const slots = await usableSlots();
const seen = new Map();
for (const t of topics) {
  const base = `language:${lang} stars:>=${minStars} pushed:>${monthsAgo(6)} archived:false`;
  const slug = t.trim().toLowerCase().replace(/\s+/g, "-");
  const qs = t ? [`topic:${slug} ${base}`, `${t} in:name,description,topics ${base}`] : [base];
  for (const q of qs) for (const r of await search("repositories", q, "&sort=stars")) seen.set(r.full_name, r);
}
let names = [...seen.keys()];
const skipped = names.filter((n) => used.has(n.toLowerCase()));
if (!o.includeUsed) names = names.filter((n) => !used.has(n.toLowerCase()));
console.error(`# ${names.length} repo ứng viên (bỏ ${skipped.length} repo đã dùng: ${skipped.join(", ") || "-"})`);
const slotOf = (r) => (slots ? (slots.has(r.toLowerCase()) ? `slot OK (all_used=${slots.get(r.toLowerCase())}/50)` : "chưa kiểm slot: chạy slot-check") : "không đọc được slots.sh");
const repos = (await pool(names, 6, checkRepo)).filter((r) => r?.verdict === "OK")
  .map((r) => ({ ...r, slot: slotOf(r.repo) }))
  .sort((a, b) => (b.slot.startsWith("slot OK") - a.slot.startsWith("slot OK")) || b.depth - a.depth).slice(0, nRepos);
if (o.out) writeFileSync(o.out, JSON.stringify({ lang, topics, repos }, null, 2));
console.log(`== REPO (${repos.length}): slot OK trước, rồi theo độ sâu ==`);
for (const x of repos) console.log(`${x.repo}  ★${x.stars} ${x.lang} ${x.license}  last=${x.last}  sha=${x.sha?.slice(0, 12)}  depth=${x.depth} (files=${x.files}${x.truncated ? "+" : ""}, dirs=${x.dirs})  [${x.slot}]
   ${x.desc}`);
