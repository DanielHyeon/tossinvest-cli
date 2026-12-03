// a217 4.3 — 실제 콘솔을 헤드리스 Chrome(DevTools 프로토콜)으로 몰아 렌더 · 콘솔 오류 · 실패 요청을 잼.
// 사용: node cdp_verify.mjs <콘솔 base URL> <session token> <출력 폴더>
// 누르는 것: session URL 진입, /position-management 열기, REAPPLY preview 버튼 둘(쓰기 없음 — capability 발급만).
// 누르지 않는 것: apply · 주문 · 토글 · 승인 · 해제 · 격리 해제 버튼 전부.
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const [base, token, out] = process.argv.slice(2);
fs.mkdirSync(out, { recursive: true });
const port = 9400 + (process.pid % 400);
const profile = fs.mkdtempSync(path.join(os.tmpdir(), 'a217-cdp-'));
const chrome = spawn('google-chrome', ['--headless=new', `--remote-debugging-port=${port}`, `--user-data-dir=${profile}`,
  '--no-first-run', '--no-default-browser-check', '--window-size=1440,1800', 'about:blank'], { stdio: 'ignore' });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let target;
for (let i = 0; i < 100 && !target; i++) {
  try {
    const list = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
    target = list.find((t) => t.type === 'page');
  } catch { await sleep(100); }
}
const ws = new WebSocket(target.webSocketDebuggerUrl);
await new Promise((r) => ws.addEventListener('open', r));
let seq = 0;
const pending = new Map();
const events = { console: [], exceptions: [], log: [], failedRequests: [], badResponses: [] };
const waiters = [];
ws.addEventListener('message', (m) => {
  const msg = JSON.parse(m.data);
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); return; }
  const p = msg.params || {};
  if (msg.method === 'Runtime.consoleAPICalled' && ['error', 'warning', 'assert'].includes(p.type))
    events.console.push({ type: p.type, text: (p.args || []).map((a) => a.value ?? a.description).join(' ') });
  if (msg.method === 'Runtime.exceptionThrown') events.exceptions.push(p.exceptionDetails?.text);
  if (msg.method === 'Log.entryAdded' && ['error', 'warning'].includes(p.entry?.level)) events.log.push({ level: p.entry.level, text: p.entry.text, url: p.entry.url });
  if (msg.method === 'Network.loadingFailed' && !p.canceled) events.failedRequests.push({ error: p.errorText, type: p.type });
  if (msg.method === 'Network.responseReceived' && p.response?.status >= 400) events.badResponses.push({ status: p.response.status, url: p.response.url });
  for (const w of waiters.splice(0)) if (w.method === msg.method) w.resolve(); else waiters.push(w);
});
const send = (method, params = {}) => new Promise((resolve) => { const id = ++seq; pending.set(id, resolve); ws.send(JSON.stringify({ id, method, params })); });
const once = (method) => new Promise((resolve) => waiters.push({ method, resolve }));
for (const d of ['Page', 'Runtime', 'Log', 'Network']) await send(`${d}.enable`);
const go = async (url) => { const loaded = once('Page.loadEventFired'); await send('Page.navigate', { url }); await loaded; await sleep(300); };
const evaluate = async (expression) => (await send('Runtime.evaluate', { expression, returnByValue: true })).result?.result?.value;
const shot = async (name) => {
  const metrics = await send('Page.getLayoutMetrics');
  const size = metrics.result.cssContentSize;
  await send('Emulation.setDeviceMetricsOverride', { width: 1440, height: Math.ceil(size.height), deviceScaleFactor: 1, mobile: false });
  const png = await send('Page.captureScreenshot', { format: 'png', captureBeyondViewport: true });
  fs.writeFileSync(path.join(out, name), Buffer.from(png.result.data, 'base64'));
  await send('Emulation.clearDeviceMetricsOverride');
};
// 행마다 버튼 라벨 · 사유 줄 · effective 글을 뽑음(화면에 보이는 글 기준).
const rowsExpr = `[...document.querySelectorAll('tbody tr')].map(tr => ({
  symbol: (tr.querySelector('th')?.innerText || '').trim(),
  buttons: [...tr.querySelectorAll('form[action="/position-management/preview"] button')].map(b => b.innerText.trim()),
  notes: [...tr.querySelectorAll('td[data-label="현재 행 action"] > span.submetric')].map(s => s.innerText.trim()),
  effective: (tr.querySelector('td[data-label="desired/effective"] .submetric')?.innerText || '').trim(),
}))`;
const clickPreview = async (symbol, label) => {
  const loaded = once('Page.loadEventFired');
  const ok = await evaluate(`(() => { const tr = [...document.querySelectorAll('tbody tr')].find(r => r.innerText.includes('${symbol}'));
    const b = tr && [...tr.querySelectorAll('form[action="/position-management/preview"] button')].find(x => x.innerText.trim() === '${label}');
    if (!b) return false; b.click(); return true; })()`);
  if (!ok) return false;
  await loaded; await sleep(300); return true;
};
const formsExpr = `[...document.querySelectorAll('form[action="/position-management/apply"]')].map(f => ({
  button: f.querySelector('button')?.innerText.trim(), confirm: !!f.querySelector('input[name="confirm"]'),
  inputs: [...f.querySelectorAll('input')].map(i => i.type + ':' + i.name) }))`;

const summary = { base, steps: [] };
await go(`${base}/?session=${token}`);
await go(`${base}/position-management`);
await shot('position-management.png');
summary.rows = await evaluate(rowsExpr);
summary.freeInputs = await evaluate(`document.querySelectorAll('input[type=text],input[type=number],textarea,select,[contenteditable]').length`);
summary.steps.push({ step: 'lowering preview 217004 → 하이브리드 50', clicked: await clickPreview('217004', '지금 이 정책으로 바꾸기 · 하이브리드 50') });
await shot('preview-lowering.png');
summary.lowering = { url: await evaluate('location.pathname'), forms: await evaluate(formsExpr), text: await evaluate(`document.querySelector('main')?.innerText || document.body.innerText`) };
if (process.env.A217_SHORT === '1') { // 4.4 재실측: 두 화면만(목록 · 하향 preview) — 경고 preview 는 누르지 않음
  summary.events = events;
  fs.writeFileSync(path.join(out, 'summary.json'), JSON.stringify(summary, null, 1));
  ws.close(); chrome.kill('SIGTERM');
  console.log(JSON.stringify({ rows: summary.rows.length, console: events.console.length, exceptions: events.exceptions.length,
    log: events.log.length, failed: events.failedRequests.length, bad: events.badResponses.length, steps: summary.steps }));
  process.exit(0);
}
await go(`${base}/position-management`);
summary.steps.push({ step: 'warning preview 217005 → 균형형', clicked: await clickPreview('217005', '지금 이 정책으로 바꾸기 · 균형형') });
await shot('preview-warning.png');
summary.warning = { url: await evaluate('location.pathname'), forms: await evaluate(formsExpr), text: await evaluate(`document.querySelector('main')?.innerText || document.body.innerText`) };
summary.events = events;
fs.writeFileSync(path.join(out, 'summary.json'), JSON.stringify(summary, null, 1));
ws.close(); chrome.kill('SIGTERM');
console.log(JSON.stringify({ rows: summary.rows.length, console: events.console.length, exceptions: events.exceptions.length,
  log: events.log.length, failed: events.failedRequests.length, bad: events.badResponses.length, steps: summary.steps }));
