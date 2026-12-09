#!/usr/bin/env node
// Usage: node seqlen.js <stream.jsonl>
// Tính sequence length từ output `claude -p --output-format stream-json --verbose`, theo định nghĩa của platform:
// trong mỗi đoạn giữa hai lần compact, lấy request lớn nhất (toàn bộ prompt + output của model), rồi cộng các đoạn lại.
// Một request = input_tokens + cache_creation_input_tokens + cache_read_input_tokens + output_tokens.
// Lần compact: event system/compact_boundary; pre_tokens của nó (context lúc compact) cũng tính vào đoạn vừa kết thúc.
// In JSON: sequenceLength, compactions, requests, maxRequest, stretches, turns, costUsd, result.
const fs = require("fs");
const file = process.argv[2];
if (!file) { console.error("usage: node seqlen.js <stream.jsonl>"); process.exit(2); }

const size = (u) => (u.input_tokens || 0) + (u.cache_creation_input_tokens || 0) + (u.cache_read_input_tokens || 0) + (u.output_tokens || 0);
const stretches = [];
let cur = { max: 0, requests: 0 };
let byId = new Map();          // message id -> size lớn nhất thấy được (một message stream thành nhiều event)
let requests = 0, maxRequest = 0, result = null, turns = null, cost = null, bad = 0;

function closeStretch(preTokens, trigger) {
  for (const v of byId.values()) cur.max = Math.max(cur.max, v);
  cur.requests = byId.size;
  if (preTokens) cur.max = Math.max(cur.max, preTokens);
  if (trigger) cur.endedBy = trigger;
  stretches.push(cur);
  requests += cur.requests;
  maxRequest = Math.max(maxRequest, cur.max);
  cur = { max: 0, requests: 0 };
  byId = new Map();
}

// Trajectory của platform (ATIF, tải bằng `shipd runs download --artifact trajectory`): dùng để đối chiếu cách tính.
const text = fs.readFileSync(file, "utf8");
if (text.trimStart().startsWith("{") && text.includes('"schema_version"')) {
  const j = JSON.parse(text);
  const fx = (j.final_metrics && j.final_metrics.extra) || {};
  if (Array.isArray(fx.per_request_usage)) {
    // codex_cli (Orion): token theo từng request kèm số cửa sổ (window) giữa các lần compact.
    let w = null;
    fx.per_request_usage.forEach((r, i) => {
      if (w !== null && r.window !== w) closeStretch(0, "compact");
      w = r.window;
      byId.set(`r${i}`, (r.input_tokens || 0) + (r.output_tokens || 0));
    });
  } else {
    // claude_code (Vega): token nằm trong metrics của từng step.
    for (const s of j.steps || []) {
      if (!s.metrics) continue;
      byId.set(`s${s.step_id}`, (s.metrics.prompt_tokens || 0) + (s.metrics.completion_tokens || 0));
    }
  }
  closeStretch(0, "end");
  console.log(JSON.stringify({ format: "ATIF", sequenceLength: stretches.reduce((a, x) => a + x.max, 0), windows: stretches.map((x) => x.max), requests,platformSequenceLength: fx.sequence_length ?? null, platformWindows: fx.sequence_windows ?? null, platformRule: fx.sequence_rule ?? null }, null, 2));
  process.exit(0);
}

for (const line of text.split("\n")) {
  if (!line.trim()) continue;
  let e; try { e = JSON.parse(line); } catch { bad++; continue; }
  if (e.type === "assistant" && e.message && e.message.usage) {
    const id = e.message.id || `anon-${byId.size}`;
    byId.set(id, Math.max(byId.get(id) || 0, size(e.message.usage)));
  } else if (e.type === "system" && e.subtype === "compact_boundary") {
    const m = e.compact_metadata || {};
    closeStretch(m.pre_tokens || 0, m.trigger || "compact");
  } else if (e.type === "result") {
    result = e.subtype || null; turns = e.num_turns ?? null; cost = e.total_cost_usd ?? null;
  }
}
closeStretch(0, "end");

const sequenceLength = stretches.reduce((s, x) => s + x.max, 0);
console.log(JSON.stringify({
  sequenceLength, compactions: stretches.length - 1, requests, maxRequest,
  stretches: stretches.map((s) => ({ max: s.max, requests: s.requests, endedBy: s.endedBy })),
  turns, costUsd: cost, result, unparsedLines: bad,
}, null, 2));
