// 출처: 2026-11-29 검증 에이전트 세션 스크래치패드에서 옮김(a209 종결 1단계). 집계 판정은 원본과 같고, 경로 유도 · 출력 디렉터리 거절 가드 · 표본 0 판정 불가를 더함(2026-11-30 리뷰 수리).
// 실행: PLAYWRIGHT_DIR=<gstack>/node_modules/playwright CHROME=/usr/bin/google-chrome node check.js <출력 디렉터리> (전체 페이지 스크린샷을 그 디렉터리에 씀 — 계좌 데이터라 커밋 금지)
// a209 3.2 읽기 전용 화면 확인 — 콘솔 주소는 TOSSOS_CONSOLE_URL(기본 https://127.0.0.1:37085), GET 이동 · DOM 읽기만 하며 클릭 · 입력 없음.
// 출력은 개수와 판정 문구만(종목 · 수량 · 가격 · ID 는 출력하지 않음).
const path = require('path');
const { execFileSync } = require('child_process');

// 스크린샷은 계좌 데이터라 출력 디렉터리가 없거나 저장소 안이면 브라우저를 띄우기 전에 거절함.
const OUT = process.argv[2] ? path.resolve(process.argv[2]) : '';
if (!OUT) {
  console.error('REFUSED: 출력 디렉터리 인자가 없음 — 저장소 밖 경로를 주어야 함(스크린샷은 계좌 데이터)');
  process.exit(2);
}
let top = '';
try {
  top = execFileSync('git', ['rev-parse', '--show-toplevel'], { cwd: __dirname, encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim();
} catch (_) { /* 스크립트 자리가 git 밖이면 저장소 검사 생략 */ }
if (top && (OUT === top || OUT.startsWith(top + path.sep))) {
  console.error(`REFUSED: 출력 디렉터리가 저장소(${top}) 안임 — 스크린샷이 커밋될 수 있음`);
  process.exit(2);
}
const { chromium } = require(process.env.PLAYWRIGHT_DIR || path.join(require('os').homedir(), 'gstack/node_modules/playwright'));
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
    if (res.rows === 0) {
      // 빈 페이지 · 로그인 화면이 「모호 0 · 에러 0」으로 통과하지 않게 함.
      console.error(`SAMPLE_ZERO: ${p} 행 0 — 표본 0, 판정 불가`);
      await browser.close();
      process.exit(2);
    }
    await page.screenshot({ path: `${OUT}/orders-${i}.png`, fullPage: true });
  }
  console.log(JSON.stringify({ consoleErrors, failed }, null, 1));
  await browser.close();
})().catch(e => { console.error('SCRIPT_FAIL', e.message); process.exit(2); });
