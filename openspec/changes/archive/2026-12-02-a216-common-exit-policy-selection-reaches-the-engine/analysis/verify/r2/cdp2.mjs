// a216 4.3 재확인 — 이미 떠 있는 헤드리스 Chrome(CDP)에서 /optimization 한 화면을 읽고 찍음. 버튼은 누르지 않음.
import fs from 'node:fs';
const [,, V, port, label] = process.argv;
const sessionURL = fs.readFileSync(`${V}/out/console.log`, 'utf8').match(/http:\/\/127\.0\.0\.1:\d+\/\?session=[A-Za-z0-9_-]+/)[0];
const base = sessionURL.split('/?')[0];
const page = (await (await fetch(`http://127.0.0.1:${port}/json/list`)).json()).find(t => t.type === 'page');
const ws = new WebSocket(page.webSocketDebuggerUrl);
await new Promise(r => ws.addEventListener('open', r, { once: true }));
let id = 0; const pending = new Map(); const events = [];
ws.addEventListener('message', ev => { const m = JSON.parse(ev.data); if (m.id && pending.has(m.id)) { pending.get(m.id)(m); pending.delete(m.id); } else events.push(m); });
const send = (method, params = {}) => new Promise(r => { const i = ++id; pending.set(i, r); ws.send(JSON.stringify({ id: i, method, params })); });
const wait = ms => new Promise(r => setTimeout(r, ms));
for (const d of ['Page', 'Runtime', 'Log', 'Network']) await send(`${d}.enable`);
const errors = [];
const collect = () => { for (const e of events.splice(0)) {
  if (e.method === 'Runtime.exceptionThrown') errors.push(`exception ${e.params.exceptionDetails.text}`);
  if (e.method === 'Runtime.consoleAPICalled' && ['error', 'warning'].includes(e.params.type)) errors.push(`console.${e.params.type}`);
  if (e.method === 'Log.entryAdded' && e.params.entry.level === 'error') errors.push(`log ${e.params.entry.text}`.replace(/session=[A-Za-z0-9_-]+/, 'session=<redacted>'));
  if (e.method === 'Network.loadingFailed') errors.push(`request failed ${e.params.errorText}`);
  if (e.method === 'Network.responseReceived' && e.params.response.status >= 400) errors.push(`HTTP ${e.params.response.status} ${e.params.response.url.replace(/session=[A-Za-z0-9_-]+/, 'session=<redacted>')}`);
} };
const text = async (expr) => (await send('Runtime.evaluate', { expression: expr, returnByValue: true })).result.result.value;
await send('Page.navigate', { url: sessionURL }); await wait(1200); collect();
await send('Page.navigate', { url: `${base}/optimization?category=exit-protection` }); await wait(1500); collect();
const m = await send('Page.getLayoutMetrics');
await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: Math.ceil(m.result.cssContentSize.height), deviceScaleFactor: 1, mobile: false });
fs.writeFileSync(`${V}/out/${label}.png`, Buffer.from((await send('Page.captureScreenshot', { format: 'png', captureBeyondViewport: true })).result.data, 'base64'));
await send('Emulation.clearDeviceMetricsOverride');
const out = {
  label,
  banner: await text(`[...document.querySelectorAll('#exit-protection p.danger')].map(n=>n.innerText)`),
  card: await text(`[...document.querySelectorAll('dl.setting-values')].map(d=>d.innerText).join('\\n')`),
  notices: await text(`[...document.querySelectorAll('[role=status] > ul.common-policy-notices li')].map(n=>n.innerText)`),
  noticeListRole: await text(`[...document.querySelectorAll('ul.common-policy-notices')].map(u=>u.getAttribute('role'))`),
  floorOnly: await text(`[...document.querySelectorAll('.common-policy-floor-only')].map(n=>n.innerText)`),
  buttons: await text(`[...document.querySelectorAll('form[action="/optimization/exit-policy"]')].filter(f=>f.querySelector('[name=option_id]')).map(f=>{const b=f.querySelector('button'); const d=b.getAttribute('aria-describedby'); return {option:f.querySelector('[name=option_id]').value, disabled:b.disabled, label:b.innerText, describedby:d, reason:d?(document.getElementById(d)||{}).innerText:null}})`),
  errors,
};
fs.writeFileSync(`${V}/out/${label}.json`, JSON.stringify(out, null, 1));
console.log(JSON.stringify(out, null, 1));
ws.close();
