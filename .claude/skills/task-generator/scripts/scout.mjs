#!/usr/bin/env node
// Funnel tìm task: repo đủ điều kiện -> issue chưa ai làm -> loại trùng/bị từ chối, xếp hạng.
// Chỉ dùng `gh` (đã đăng nhập) và Node >= 18, không cần thư viện ngoài.
//
//   node scout.mjs funnel --lang go --topic "query engine" --topic "sql parser" [--min-stars 1000]
//                         [--repos 12] [--issues 6] [--out candidates.json] [--include-used]
//   node scout.mjs repos  owner/repo ...          kiểm tra điều kiện + độ sâu repo
//   node scout.mjs issues owner/repo [--issues 8]  issue ứng viên của 1 repo, đã lọc PR/từ chối
//   node scout.mjs dup    owner/repo "từ khóa" ...  tìm PR/issue/commit/discussion trùng ý tưởng
import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { readdirSync, readFileSync, writeFileSync, existsSync, statSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const run = promisify(execFile);
const HERE = dirname(fileURLToPath(import.meta.url));
const ROOT = resolve(HERE, "..", "..", "..", "..");

const LANGS = { go: "Go", python: "Python", typescript: "TypeScript", javascript: "JavaScript", rust: "Rust", "c++": "C++", cpp: "C++", java: "Java" };
const LICENSES = new Set(["MIT", "Apache-2.0", "BSD-2-Clause", "BSD-3-Clause", "ISC", "0BSD", "Unlicense", "Zlib"]);
const DECLINE = /won'?t (do|add|fix|accept|implement)|will not|not planned|out of scope|wontfix|no plans?|not going to|doesn'?t (fit|belong)|declin|rejected|closing as|not in scope|better (suited )?as a (plugin|library)|use a (plugin|library|wrapper)/i;
const BAD_LABELS = /(question|duplicate|invalid|wontfix|stale|needs? (info|repro)|support|discussion|documentation|docs)/i;
const GOOD_LABELS = /(enhancement|feature|help wanted|good first|accepted|confirmed|proposal)/i;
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
  if (!LICENSES.has(lic)) problems.push(`license=${lic} (hỏi người dùng)`);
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

// ---------- 2. issue ----------
const stop = new Set("a an the to of in on for and or with when is are be as at by from this that it add support fix bug feature request allow make use using new".split(" "));
const words = (s) => [...new Set(s.toLowerCase().replace(/[^a-z0-9_ ]/g, " ").split(/\s+/).filter((w) => w.length > 2 && !stop.has(w)))];
const overlap = (a, b) => { const A = new Set(a), B = new Set(b); let i = 0; for (const x of A) if (B.has(x)) i++; return i / Math.max(1, Math.min(A.size, B.size)); };

async function judgeIssue(full, it) {
  const [tl, comments] = await Promise.all([
    api(`repos/${full}/issues/${it.number}/timeline?per_page=100`),
    api(`repos/${full}/issues/${it.number}/comments?per_page=100`),
  ]);
  const refs = new Map(), commits = [];
  let linked = false;
  for (const e of tl ?? []) {
    if (e.event === "cross-referenced" && e.source?.issue?.pull_request) {
      const s = e.source.issue; refs.set(`${s.repository?.full_name}#${s.number}`, { repo: s.repository?.full_name, number: s.number, title: s.title });
    }
    if (e.event === "referenced" && e.commit_id) commits.push(e.commit_id.slice(0, 8));
    if (e.event === "connected") linked = true;
  }
  // Chỉ PR thật sự sửa code liên quan đến task mới làm issue bị loại. PR chỉ nhắc tới thì giữ lại, kèm ghi chú để đọc tay.
  const prs = [], mentions = [];
  const closeRe = new RegExp(`\\b(close[sd]?|fix(e[sd])?|resolve[sd]?)\\b[\\s:]*([\\w./-]+)?#${it.number}\\b`, "i");
  await pool([...refs.values()].slice(0, 8), 4, async (r) => {
    const [p, files] = await Promise.all([api(`repos/${r.repo}/pulls/${r.number}`), api(`repos/${r.repo}/pulls/${r.number}/files?per_page=100`)]);
    if (!p) return;
    const state = p.merged_at ? "MERGED" : p.state.toUpperCase();
    const code = (files ?? []).filter((f) => CODE_EXT.test(f.filename) && !SKIP_DIR.test(f.filename) && !/_test\.|\.test\.|\.spec\.|(^|\/)test_/.test(f.filename));
    const closing = closeRe.test(`${p.title} ${p.body ?? ""}`);
    const sim = overlap(words(it.title), words(`${p.title} ${(p.body ?? "").slice(0, 600)}`));
    const label = `${r.repo === full ? "" : r.repo}#${r.number} ${state} +${p.additions}/-${p.deletions} code=${code.length}/${(files ?? []).length} sim=${sim.toFixed(2)}${closing ? " CLOSES" : ""} ${p.title.slice(0, 60)}`;
    if (code.length > 0 && (closing || sim >= 0.5)) prs.push(label); else mentions.push(label);
  });
  if (linked && !prs.length) prs.push("(PR liên kết trực tiếp với issue, cần đọc tay)");
  const maint = (comments ?? []).filter((c) => /OWNER|MEMBER|COLLABORATOR/.test(c.author_association));
  const declined = [it.body_text, ...maint.map((c) => c.body)].some((t) => t && DECLINE.test(t)) && maint.some((c) => DECLINE.test(c.body));
  const labels = it.labels.map((l) => l.name);
  return { number: it.number, title: it.title, url: it.html_url, labels, reactions: it.reactions?.total_count ?? 0, comments: it.comments, created: it.created_at.slice(0, 10), prs, mentions, commits, declined, maintainer: maint.slice(-2).map((c) => `${c.user.login}: ${c.body.replace(/\s+/g, " ").slice(0, 160)}`) };
}

const FEATURE_TITLE = /^\W*(\[?(feature|proposal|rfc|enhancement)|add|support|implement|allow|enable|introduce|provide|extend|improve)\b|\b(support for|feature request|ability to|option to)\b/i;
const NOISE = /(customer issue|go mod tidy|build fail|flaky|dependabot|bump |upgrade|release|typo|readme)/i;
async function findIssues(full, n = 8, any = false) {
  const [a, b] = await Promise.all([
    search("issues", `repo:${full} is:issue is:open label:enhancement,feature,"feature request",proposal,"help wanted"`, "&sort=reactions"),
    search("issues", `repo:${full} is:issue is:open`, "&sort=reactions"),
  ]);
  const items = [...new Map([...a, ...b].map((i) => [i.number, i])).values()];
  const featureLike = (i) => any || i.labels.some((l) => GOOD_LABELS.test(l.name)) || FEATURE_TITLE.test(i.title);
  const cand = items.filter((i) => !BAD_LABELS.test(i.labels.map((l) => l.name).join(",")) && !NOISE.test(i.title + " " + i.labels.map((l) => l.name).join(",")) && (i.body || "").length > 120 && featureLike(i)).slice(0, n * 2);
  const judged = (await pool(cand, 4, (i) => judgeIssue(full, i))).filter((x) => x && !x.error);
  const out = judged.map((j) => {
    const flags = [];
    if (j.prs.length) flags.push("PR SỬA CODE LIÊN QUAN: " + j.prs[0]);
    if (j.mentions.length) flags.push(`${j.mentions.length} PR chỉ nhắc tới (đọc tay): ` + j.mentions[0]);
    if (j.commits.length) flags.push("có commit tham chiếu (đọc tay)");
    if (j.declined) flags.push("MAINTAINER TỪ CHỐI?");
    const stuck = j.labels.some((l) => /(needs? (proposal|design|decision|investigation)|awaiting|design limitation|too complex|breaking)/i.test(l));
    const score = Math.min(j.reactions, 30) * 2 + Math.min(j.comments, 15) - (stuck ? 25 : 0) - (j.reactions > 300 ? 20 : 0) + (j.labels.some((l) => GOOD_LABELS.test(l)) ? 6 : 0);
    return { ...j, flags, score, drop: j.prs.length > 0 || j.declined };
  });
  return out.sort((a, b) => b.score - a.score).slice(0, n);
}

// ---------- 3. trùng ý tưởng ----------
async function dup(full, kws) {
  const out = [];
  for (const kw of kws) {
    const [prs, iss, commits, disc] = await Promise.all([
      search("issues", `repo:${full} is:pr ${kw}`),
      search("issues", `repo:${full} is:issue ${kw}`),
      api(`search/commits?q=${encodeURIComponent(`repo:${full} ${kw}`)}&per_page=8`),
      gh(["api", "graphql", "-f", `q=repo:${full} ${kw}`, "-f", "query=query($q:String!){search(query:$q,type:DISCUSSION,first:8){nodes{... on Discussion{number title url}}}}"]).then((x) => x && JSON.parse(x).data.search.nodes).catch(() => null),
    ]);
    out.push({
      kw,
      prs: prs.slice(0, 8).map((p) => `#${p.number} ${p.pull_request?.merged_at ? "MERGED" : p.state.toUpperCase()} ${p.title.slice(0, 80)}`),
      issues: iss.slice(0, 6).map((p) => `#${p.number} ${p.state.toUpperCase()} ${p.title.slice(0, 80)}`),
      commits: (commits?.items ?? []).slice(0, 5).map((c) => `${c.sha.slice(0, 8)} ${c.commit.message.split("\n")[0].slice(0, 80)}`),
      discussions: (disc ?? []).map((d) => `#${d.number} ${d.title.slice(0, 80)}`),
    });
  }
  return out;
}

// ---------- funnel ----------
function parseArgs(argv) {
  const o = { _: [], topic: [] };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--include-used") o.includeUsed = true;
    else if (a === "--any") o.any = true;
    else if (a.startsWith("--")) { const k = a.slice(2); const v = argv[++i]; if (k === "topic") o.topic.push(v); else o[k] = v; }
    else o._.push(a);
  }
  return o;
}

async function funnel(o) {
  const lang = LANGS[(o.lang || "").toLowerCase()] || die("Cần --lang (go|python|typescript|javascript|rust|c++|java)");
  const minStars = +(o["min-stars"] || 1000), nRepos = +(o.repos || 12), nIssues = +(o.issues || 6);
  const topics = o.topic.length ? o.topic : [""];
  const used = usedRepos();
  const seen = new Map();
  for (const t of topics) {
    const base = `language:${lang} stars:>=${minStars} pushed:>${monthsAgo(6)} archived:false`;
    const slug = t.trim().toLowerCase().replace(/s+/g, "-");
    const qs = t ? [`topic:${slug} ${base}`, `${t} in:name,description,topics ${base}`] : [base];
    for (const q of qs) for (const r of await search("repositories", q, "&sort=stars")) seen.set(r.full_name, r);
  }
  let names = [...seen.keys()];
  const skipped = names.filter((n) => used.has(n.toLowerCase()));
  if (!o.includeUsed) names = names.filter((n) => !used.has(n.toLowerCase()));
  console.error(`# ${names.length} repo ứng viên (bỏ ${skipped.length} repo đã dùng: ${skipped.join(", ") || "-"})`);
  const repos = (await pool(names, 6, checkRepo)).filter((r) => r?.verdict === "OK").sort((a, b) => b.depth - a.depth).slice(0, nRepos);
  console.error(`# ${repos.length} repo đủ điều kiện, đang quét issue...`);
  const rows = [];
  await pool(repos, 3, async (r) => { for (const i of await findIssues(r.repo, nIssues, o.any)) rows.push({ ...i, repo: r.repo, depth: r.depth, stars: r.stars, sha: r.sha }); });
  const alive = rows.filter((x) => !x.drop).map((x) => ({ ...x, total: x.score + x.depth / 5 })).sort((a, b) => b.total - a.total);
  const dropped = rows.filter((x) => x.drop);
  // kiểm tra trùng tự động cho top ứng viên
  const top = alive.slice(0, 10);
  await pool(top, 3, async (x) => {
    const kw = words(x.title).slice(0, 4).join(" ");
    const d = (await dup(x.repo, [kw]))[0];
    x.dup = d;
    const near = d.prs.filter((p) => overlap(words(x.title), words(p)) >= 0.5);
    if (near.length) { x.flags.push("PR gần giống: " + near[0]); x.suspect = true; }
  });
  const result = { lang, topics, repos, candidates: top, dropped: dropped.map((d) => ({ repo: d.repo, issue: d.number, title: d.title, why: d.flags.join(", ") })) };
  if (o.out) writeFileSync(o.out, JSON.stringify(result, null, 2));
  print(result);
}

function print(r) {
  console.log(`\n== REPO (${r.repos.length}) xếp theo độ sâu ==`);
  for (const x of r.repos) console.log(`${x.repo}  ★${x.stars} ${x.lang} ${x.license}  last=${x.last}  depth=${x.depth} (files=${x.files}${x.truncated ? "+" : ""}, dirs=${x.dirs})  ${x.desc}`);
  console.log(`\n== ISSUE ỨNG VIÊN (${r.candidates.length}) — chưa có PR/từ chối, chờ kiểm tra tay ==`);
  r.candidates.forEach((c, i) => {
    console.log(`\n${i + 1}. ${c.repo}#${c.number} ${c.suspect ? "[NGHI TRÙNG] " : ""}${c.title}\n   ${c.url}\n   👍${c.reactions} 💬${c.comments} labels=[${c.labels.join(",")}] depth=${c.depth} sha=${c.sha}${c.flags.length ? "\n   ⚠ " + c.flags.join(" | ") : ""}`);
    if (c.maintainer.length) console.log("   maintainer: " + c.maintainer.join(" // "));
    if (c.dup) {
      console.log(`   dup[${c.dup.kw}]: PR=${c.dup.prs.length} issue=${c.dup.issues.length} commit=${c.dup.commits.length} discussion=${c.dup.discussions.length}`);
      for (const l of [...c.dup.prs.slice(0, 3).map((x) => "PR " + x), ...c.dup.commits.slice(0, 2).map((x) => "commit " + x), ...c.dup.discussions.slice(0, 2).map((x) => "disc " + x)]) console.log("     · " + l);
    }
  });
  if (r.dropped.length) { console.log(`\n== ĐÃ LOẠI TỰ ĐỘNG (${r.dropped.length}) ==`); for (const d of r.dropped) console.log(`- ${d.repo}#${d.issue} ${d.title.slice(0, 70)}  -> ${d.why}`); }
}

// ---------- main ----------
const [cmd, ...rest] = process.argv.slice(2);
const o = parseArgs(rest);
if (cmd === "funnel") await funnel(o);
else if (cmd === "repos") for (const r of await pool(o._, 4, checkRepo)) console.log(JSON.stringify(r));
else if (cmd === "issues") {
  const used = usedRepos().get(o._[0].toLowerCase());
  if (used) console.log(`⚠ repo đã dùng ở: ${used.join(", ")}`);
  for (const i of await findIssues(o._[0], +(o.issues || 8), o.any)) console.log(`${i.drop ? "✗" : "✓"} #${i.number} 👍${i.reactions} 💬${i.comments} [${i.labels.join(",")}] ${i.title}\n    ${i.url}${i.flags.length ? "\n    ⚠ " + i.flags.join(" | ") : ""}${i.prs.length ? "\n    PR: " + i.prs.join("; ") : ""}${i.maintainer.length ? "\n    maintainer: " + i.maintainer.join(" // ") : ""}`);
} else if (cmd === "dup") {
  const [repo, ...kws] = o._;
  for (const d of await dup(repo, kws)) { console.log(`=== "${d.kw}" ===`); for (const k of ["prs", "issues", "commits", "discussions"]) { console.log(`--- ${k}`); d[k].forEach((l) => console.log("  " + l)); } }
} else die("Lệnh: funnel | repos | issues | dup  (xem đầu file)");
