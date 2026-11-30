// 출처: 2026-11-29 검증 에이전트 세션 스크래치패드에서 옮김(a209 종결 1단계). 집계 판정은 원본과 같고, 경로 유도 · null 가드 · HTTP 상태 확인 · 실패 시 rc 2 · 브라우저 닫기를 더함(2026-11-30 리뷰 수리).
// 실행: PLAYWRIGHT_DIR=<gstack>/node_modules/playwright CHROME=/usr/bin/google-chrome node check2.js (인자 없음, 출력은 stdout 집계)
// 콘솔 주소는 TOSSOS_CONSOLE_URL(기본 https://127.0.0.1:37085). GET 이동 · DOM 읽기만 하며 클릭 · 입력 없음.
// 보조 집계: 매도·종결 행의 발주 주체 문구와 연결 행의 decision/snapshot 값 존재 여부만 셈(값 자체는 출력 안 함).
const { chromium } = require(process.env.PLAYWRIGHT_DIR || require('path').join(require('os').homedir(), 'gstack/node_modules/playwright'));
(async () => {
  const b = await chromium.launch({ executablePath: process.env.CHROME || '/usr/bin/google-chrome', headless: true });
  try {
    const p = await (await b.newContext({ ignoreHTTPSErrors: true })).newPage();
    const url = (process.env.TOSSOS_CONSOLE_URL || 'https://127.0.0.1:37085') + '/orders?side=SELL&state=closed';
    const resp = await p.goto(url, { waitUntil: 'networkidle' });
    if (!resp || resp.status() !== 200) throw new Error(`HTTP ${resp && resp.status()}`);
    const r = await p.evaluate(() => {
      const o = {};
      for (const tr of document.querySelectorAll('tr.order-row')) {
        const status = tr.querySelector('td[data-label="상태·체결"] > strong')?.textContent.trim() ?? '?';
        const g = tr.querySelector('.detail-grid'); const linked = g?.textContent.includes('exit 근거') ?? false;
        const origin = tr.querySelector('td[data-label="발주 주체"]')?.textContent.replace(/\s+/g, ' ').trim() ?? '?';
        let ids = '';
        if (linked) { const codes = [...g.querySelectorAll('code')].slice(1, 3).map(c => c.textContent.trim()); ids = codes.length === 2 && codes.every(c => c && c !== '—') ? 'decision+snapshot present' : 'decision/snapshot missing'; }
        const k = `${status} | ${linked ? 'linked' : 'unlinked'} | origin=${origin} | ${ids}`;
        o[k] = (o[k] || 0) + 1;
      }
      return o;
    });
    console.log(JSON.stringify(r, null, 1));
  } finally {
    await b.close();
  }
})().catch(e => { console.error('SCRIPT_FAIL', e.message); process.exit(2); });
