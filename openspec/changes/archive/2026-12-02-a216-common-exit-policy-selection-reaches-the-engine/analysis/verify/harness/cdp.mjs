// a216 4.3 — 임시 콘솔을 헤드리스 Chrome(CDP)으로 열어 세 값 · 안내 · 버튼 · preview 를 보고 콘솔 오류 · 실패 요청을 셈.
// 주문 · 토글 · 승인(적용) 버튼은 누르지 않음 — preview 폼 제출(읽기 전용 검토 단계)만 함.
import fs from 'node:fs';
const [,, V, port] = process.argv;
const log = fs.readFileSync(`${V}/out/console.log`, 'utf8');
const sessionURL = log.match(/http:\/\/127\.0\.0\.1:\d+\/\?session=[A-Za-z0-9_-]+/)[0];
const base = sessionURL.split('/?')[0];
const list = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
const page = list.find(t => t.type === 'page');
const ws = new WebSocket(page.webSocketDebuggerUrl);
await new Promise(r => ws.addEventListener('open', r, { once: true }));
let id = 0; const pending = new Map(); const events = [];
ws.addEventListener('message', ev => {
  const msg = JSON.parse(ev.data);
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); } else events.push(msg);
});
const send = (method, params = {}) => new Promise(r => { const i = ++id; pending.set(i, r); ws.send(JSON.stringify({ id: i, method, params })); });
const wait = ms => new Promise(r => setTimeout(r, ms));
for (const d of ['Page', 'Runtime', 'Log', 'Network']) await send(`${d}.enable`);
const errors = [];
const collect = (label) => {
  for (const e of events.splice(0)) {
    if (e.method === 'Runtime.exceptionThrown') errors.push(`${label}: exception ${e.params.exceptionDetails.text}`);
    if (e.method === 'Runtime.consoleAPICalled' && ['error', 'warning'].includes(e.params.type)) errors.push(`${label}: console.${e.params.type} ${JSON.stringify(e.params.args.map(a => a.value))}`);
    if (e.method === 'Log.entryAdded' && e.params.entry.level === 'error') errors.push(`${label}: log ${e.params.entry.text} ${e.params.entry.url || ''}`.replace(/session=[A-Za-z0-9_-]+/, 'session=<redacted>'));
    if (e.method === 'Network.loadingFailed') errors.push(`${label}: request failed ${e.params.errorText}`);
    if (e.method === 'Network.responseReceived' && e.params.response.status >= 400) errors.push(`${label}: HTTP ${e.params.response.status} ${e.params.response.url.replace(/session=[A-Za-z0-9_-]+/, 'session=<redacted>')}`);
  }
};
const go = async (url, label) => { await send('Page.navigate', { url }); await wait(1500); collect(label); };
const text = async (expr) => (await send('Runtime.evaluate', { expression: expr, returnByValue: true })).result.result.value;
const shot = async (file) => {
  const m = await send('Page.getLayoutMetrics');
  const { width, height } = m.result.cssContentSize;
  await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: Math.ceil(height), deviceScaleFactor: 1, mobile: false });
  const s = await send('Page.captureScreenshot', { format: 'png', captureBeyondViewport: true });
  fs.writeFileSync(file, Buffer.from(s.result.data, 'base64'));
  await send('Emulation.clearDeviceMetricsOverride');
};
const out = {};
await go(sessionURL, 'session');
await go(`${base}/optimization?category=exit-protection`, 'optimization');
await shot(`${V}/out/optimization-exit-protection.png`);
out.card = await text(`[...document.querySelectorAll('dl.setting-values')].map(d=>d.innerText).join('\\n---\\n')`);
out.notices = await text(`[...document.querySelectorAll('.common-policy-notices li, .common-policy-floor-only')].map(n=>n.innerText)`);
out.buttons = await text(`[...document.querySelectorAll('form[action="/optimization/exit-policy"]')].map(f=>({option:(f.querySelector('[name=option_id]')||{}).value, disabled:f.querySelector('button').disabled, label:f.querySelector('button').innerText}))`);
out.headers = await text(`[...document.querySelectorAll('table.preset-compare thead th')].map(t=>t.innerText.replace(/\\s+/g,' '))`);
for (const option of ['COMMON_LADDER_HYBRID_50', 'COMMON_LADDER_RUNNER']) {
  await text(`(()=>{const f=[...document.querySelectorAll('form[action="/optimization/exit-policy"]')].find(f=>(f.querySelector('[name=option_id]')||{}).value==='${option}'); f.requestSubmit(); return true})()`);
  await wait(1500); collect(`preview ${option}`);
  await shot(`${V}/out/preview-${option}.png`);
  out[`preview_${option}`] = await text(`[...document.querySelectorAll('.preview-review dl')].map(d=>d.innerText).join('\\n')`);
  out[`preview_${option}_controls`] = await text(`({checkboxes:document.querySelectorAll('input[type=checkbox]').length, buttons:document.querySelectorAll('button').length})`);
  await go(`${base}/optimization?category=exit-protection`, 'optimization-back');
}
await go(`${base}/settings/strategy`, 'settings');
out.summary = await text(`[...document.querySelectorAll('[data-entry-summary]')].map(n=>n.innerText)`);
out.errors = errors;
fs.writeFileSync(`${V}/out/cdp-result.json`, JSON.stringify(out, null, 1));
console.log(JSON.stringify(out, null, 1));
ws.close();
