// Chạy trong trang bản nháp kiểm slot (Claude in Chrome: javascript_tool), không chạy ở Node.
// Sửa REPOS rồi gửi nguyên file. Kết quả trả về: CSV
//   repo,checked,eligible,license,all_used,all_cap,mine_used,mine_cap,note
// Script chỉ điền ô "GitHub Repository URL"; không bấm nút nào khác.
const REPOS = ["owner/repo"];

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const input = [...document.querySelectorAll("input")].find((i) => (i.placeholder || "").includes("github.com/owner/repo"));
if (!input) throw new Error("không thấy ô GitHub Repository URL: mở đúng bản nháp kiểm slot");

function region() {
  let el = input;
  for (let i = 0; i < 8 && el; i++, el = el.parentElement) {
    if (el.innerText && el.innerText.includes("GitHub Issue URL")) return el;
  }
  return input.parentElement;
}
function slotText() {
  const t = region().innerText;
  const end = t.indexOf("GitHub Issue URL");
  return end > 0 ? t.slice(0, end) : t;
}
function setValue(v) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value").set;
  input.focus();
  setter.call(input, v);
  input.dispatchEvent(new Event("input", { bubbles: true }));
}
async function waitFor(fn, ms) {
  const t0 = Date.now();
  while (Date.now() - t0 < ms) { const v = fn(); if (v) return v; await sleep(250); }
  return null;
}

const today = new Date().toISOString().slice(0, 10);
const rows = ["repo,checked,eligible,license,all_used,all_cap,mine_used,mine_cap,note"];
const q = (s) => (/[",\n]/.test(s) ? '"' + s.replace(/"/g, '""') + '"' : s);

for (const repo of REPOS) {
  const before = slotText();
  setValue(repo);
  const opt = await waitFor(() => [...document.querySelectorAll("button")].find((b) => b.innerText.trim().toLowerCase().startsWith(repo.toLowerCase() + " (")), 8000);
  if (!opt) { rows.push([repo, today, "", "", "", "", "", "", "không thấy repo trong gợi ý"].map(q).join(",")); continue; }
  opt.click();
  const text = await waitFor(() => {
    const t = slotText();
    const done = input.value.toLowerCase().endsWith(repo.toLowerCase()) && /All contributors\s*\d+\s*of\s*\d+/.test(t);
    return done && t !== before ? t : null;
  }, 10000) || slotText();
  await sleep(500);
  const t = slotText();
  const all = t.match(/All contributors\s*(\d+)\s*of\s*(\d+)/);
  const mine = t.match(/Your submissions on this repository\s*(\d+)\s*of\s*(\d+)/);
  const eligible = /✓\s*eligible/i.test(t) ? "yes" : "no";
  const lic = (t.match(/eligible\s*·\s*([^\n]+)/i) || [])[1] || "";
  const note = !input.value.toLowerCase().endsWith(repo.toLowerCase()) ? "ô repo không đổi"
    : t === before ? "số không đổi so với repo trước, cần kiểm lại" : (eligible === "no" ? t.split("\n").find((l) => /eligible|license|stars|archived/i.test(l)) || "" : "");
  rows.push([repo, today, eligible, lic.trim(), all ? all[1] : "", all ? all[2] : "", mine ? mine[1] : "", mine ? mine[2] : "", note.trim()].map(q).join(","));
}
rows.join("\n");
