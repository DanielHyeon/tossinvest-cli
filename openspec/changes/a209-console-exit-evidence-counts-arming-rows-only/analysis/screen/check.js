// 출처: 2026-11-29 검증 에이전트 세션 스크래치패드에서 옮김(a209 종결 1단계). 원본과 동작 같음 — 경로만 유도로 바꿈.
// 실행: PLAYWRIGHT_DIR=<gstack>/node_modules/playwright CHROME=/usr/bin/google-chrome node check.js <출력 디렉터리> (전체 페이지 스크린샷을 그 디렉터리에 씀 — 계좌 데이터라 커밋 금지)
// 콘솔 주소는 TOSSOS_CONSOLE_URL(기본 https://127.0.0.1:37085). GET 이동 · DOM 읽기만 하며 클릭 · 입력 없음.
// a209 3.2 읽기 전용 화면 확인 — GET 이동과 DOM 읽기만 함. 클릭 · 입력 없음.
// 출력은 개수와 판정 문구만(종목 · 수량 · 가격 · ID 는 출력하지 않음).
const { chromium } = require(process.env.PLAYWRIGHT_DIR || require('path').join(require('os').homedir(), 'gstack/node_modules/playwright'));
const OUT = process.argv[2];
const BASE = process.env.TOSSOS_CONSOLE_URL || 'https://127.0.0.1:37085';
const PAGES = ['/orders', '/orders?side=SELL&state=closed'];
const AMBIG = '하나의 주문에 서로 다른 exit 판단 근거가 연결되어 표시하지 않는다';

(async () => {
  const browser = await chromium.launch({ executablePath: process.env.CHROME || '/usr/bin/google-chrome', headless: true });
  const ctx = await browser.newContext({ ignoreHTTPSErrors: true, viewport: { width: 1400, height: 1000 } });
  const page = await ctx.newPage();
  const consoleErrors = [], failed = [];
  page.on('console', m => { if (m.type() === 'error') consoleErrors.push(m.text().slice(0, 200)); });
  page.on('pageerror', e => consoleErrors.push('pageerror: ' + String(e).slice(0, 200)));
  page.on('requestfailed', r => failed.push(`${r.method()} ${new URL(r.url()).pathname} ${r.failure() && r.failure().errorText}`));
  page.on('response', r => { if (r.status() >= 400) failed.push(`${r.request().method()} ${new URL(r.url()).pathname} HTTP ${r.status()}`); });

  for (const [i, p] of PAGES.entries()) {
    const resp = await page.goto(BASE + p, { waitUntil: 'networkidle' });
    await page.waitForTimeout(3000); // 늦은 콘솔 에러 수집 창(meta refresh 15초 전)
    const res = await page.evaluate((AMBIG) => {
      const rows = [...document.querySelectorAll('tr.order-row')];
      const summary = (document.querySelector('.filter-bar + p') || {}).textContent || '';
      const out = { rows: rows.length, summary: summary.replace(/\s+/g, ' ').trim(), byKind: {} };
      for (const tr of rows) {
        const side = (tr.querySelector('td[data-label="방향·구분"] strong') || {}).textContent || '?';
        const status = (tr.querySelector('td[data-label="상태·체결"] > strong') || {}).textContent || '?';
        const grid = tr.querySelector('.detail-grid');
        const text = grid ? grid.textContent : '';
        const linked = text.includes('exit 근거');
        const unlinked = text.includes('근거 미연결');
        const ambig = text.includes(AMBIG);
        const reason = linked ? ((grid.querySelector('span.bad') || {}).textContent || '') : '';
        const pill = linked ? ((grid.querySelector('.status-pill') || {}).textContent || '') : '';
        const action = linked ? ((grid.querySelectorAll('span')[3]?.querySelector('strong') || {}).textContent || '') : '';
        const key = `${side.trim()} | ${status.trim()} | ${linked ? 'linked' : unlinked ? 'unlinked' : 'none'} | ambig=${ambig} | pill=${pill.trim()} | reason=${reason.trim()} | action=${action.trim()}`;
        out.byKind[key] = (out.byKind[key] || 0) + 1;
      }
      out.ambiguousStringInBody = (document.body.innerHTML.match(/ambiguous_exit_evidence/g) || []).length;
      out.ambiguousKoInBody = document.body.textContent.split(AMBIG).length - 1;
      return out;
    }, AMBIG);
    res.path = p; res.http = resp && resp.status();
    console.log(JSON.stringify(res, null, 1));
    await page.screenshot({ path: `${OUT}/orders-${i}.png`, fullPage: true });
  }
  console.log(JSON.stringify({ consoleErrors, failed }, null, 1));
  await browser.close();
})().catch(e => { console.error('SCRIPT_FAIL', e.message); process.exit(2); });
