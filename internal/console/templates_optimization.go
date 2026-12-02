package console

const optimizationTemplates = `
{{define "optimization"}}
{{template "head" .}}
<div class="optimization-title">
  <div>
    <h1>최적화 <span class="muted">전략 파라미터</span></h1><span class="status-pill scope">{{if .ExitProtection}}편집 가능{{else}}읽기 전용{{end}}</span>
    <p class="muted">서버가 정한 preset 하나를 골라 before/after를 검토한 뒤 적용한다. 설정과 LIVE 권한은 항상 분리된다.</p>
  </div>
  {{if .Overview}}<dl class="status-strip" aria-label="최적화 최상위 상태" {{if .LifecycleErr}}data-lifecycle-state="error"{{else if not .LifecycleReady}}data-lifecycle-state="unavailable"{{else}}data-lifecycle-state="ready"{{end}}>
    <div><dt>Desired</dt><dd><strong>{{if .LifecycleReady}}v{{.Snapshot.Version}}{{else}}확인 불가{{end}}</strong></dd></div>
    <div><dt>Effective</dt><dd><strong>{{if .LifecycleReady}}v{{.Snapshot.EffectiveVersion}}{{else}}확인 불가{{end}}</strong>{{if .LifecycleReady}}<small>{{if eq .Snapshot.Version .Snapshot.EffectiveVersion}}desired와 일치{{else}}desired와 불일치{{end}}</small>{{end}}</dd></div>
    <div data-evidence-state="{{.Evidence.Status}}"><dt>성과 근거</dt><dd><strong>{{if not .LifecycleReady}}확인 불가{{else if eq .Evidence.Status "complete"}}완료{{else if eq .Evidence.Status "insufficient"}}부족 · 추천 불가{{else if eq .Evidence.Status "stale"}}오래됨 · 근거 추천 중지{{else}}사용 불가 · 추천 없음{{end}}</strong></dd></div>
    <div><dt>Effective entry</dt><dd><strong>{{if and .LifecycleReady .Snapshot.EffectiveEntry}}ON{{else}}OFF{{end}}</strong><small>{{if and .LifecycleReady .Snapshot.EffectiveEntry}}현재 manifest 승인됨{{else}}manifest 재승인 전 진입 없음{{end}}</small></dd></div>
    <div><dt>LIVE 권한</dt><dd><strong>별도 · 변경 안 함</strong></dd></div>
    <div><dt>재시작</dt><dd>{{if not .LifecycleReady}}확인 불가{{else if .Snapshot.RestartRequired}}필요{{else}}불필요{{end}}</dd></div>
  </dl>{{else}}<p class="muted optimization-summary">Desired {{if .LifecycleReady}}v{{.Snapshot.Version}}{{else}}확인 불가{{end}} · Effective {{if .LifecycleReady}}v{{.Snapshot.EffectiveVersion}}{{else}}확인 불가{{end}} · entry {{if not .LifecycleReady}}확인 불가 (lifecycle 미확인){{else if .Snapshot.EffectiveEntry}}ON{{else}}OFF{{end}}</p>{{end}}
</div>
{{if .Notice}}<p class="notice" role="status">{{.Notice}}</p>{{end}}
{{if .Warning}}<p class="notice" role="alert">{{.Warning}}</p>{{end}}
{{if .LifecycleErr}}<p class="danger" role="alert">lifecycle을 읽지 못했다: <code>{{.LifecycleErr}}</code>. 마지막 값을 현재값처럼 사용하지 않고 모든 변경을 닫았다.</p>{{end}}
{{if and .LifecycleReady (ne .Evidence.Status "complete")}}<p class="aside evidence-banner" role="status"><strong>성과 근거 {{.Evidence.Status}}</strong> · 근거 기반 추천 candidate를 만들지 않는다.</p>{{with .Evidence.Missing}}<details class="tech"><summary>기술 정보</summary>{{range .}} <code>{{.}}</code>{{end}}</details>{{end}}{{end}}
<div class="optimization-shell">
  <nav class="optimization-nav" aria-label="최적화 카테고리">
    {{range .Categories}}
    <a href="/optimization?category={{.ID}}" {{if .Active}}class="on" aria-current="page"{{end}}>
      <span>{{.Label}}</span><small>{{.Status}}</small>
    </a>
    {{end}}
    <details class="tech"><summary>기술 정보</summary><dl>{{range .Categories}}{{$label := .Label}}{{with .Tech}}<dt>{{$label}}</dt><dd><code>{{.}}</code></dd>{{end}}{{end}}</dl></details>
    <div class="optimization-related" aria-label="최적화 관련 읽기 전용 화면">
      <p class="muted optimization-related-title">관련 화면</p>
      <ul>
        <li><a href="/strategy-runtime">전략 lane</a></li>
        <li><a href="/strategy-runtime/market-schedule">시장·일정</a></li>
        <li><a href="/performance-history">레인 성과</a></li>
      </ul>
    </div>
  </nav>

  <div class="optimization-content">
  {{if .Overview}}
    <section aria-labelledby="optimization-overview-title">
      <h2 id="optimization-overview-title">개요</h2>
      <p>무엇을 바꿀 수 있는지와 실제 적용 여부를 먼저 확인한다. 설정 저장은 lane, LIVE, automation gate, kill switch 또는 현재 포지션을 바꾸지 않는다.</p>
      <dl>
        <dt>마지막 actor</dt><dd>{{if .Snapshot.Actor}}<code>{{.Snapshot.Actor}}</code>{{else}}없음{{end}}</dd>
        <dt>마지막 reason</dt><dd>{{if .Snapshot.Reason}}<code>{{.Snapshot.Reason}}</code>{{else}}없음{{end}}</dd>
        <dt>settings digest</dt><dd>{{if .Snapshot.SettingsDigest}}{{template "tech" .Snapshot.SettingsDigest}}{{else}}미생성{{end}}</dd>
        <dt>evidence</dt><dd><code>{{.Evidence.Status}}</code>{{with .Evidence.Missing}}<details class="tech"><summary>기술 정보</summary>{{range .}} <code>{{.}}</code>{{end}}</details>{{end}}</dd>
        <dt>effective entry</dt><dd>{{if .Snapshot.EffectiveEntry}}ON{{else}}OFF · manifest 재승인 필요{{end}}</dd>
      </dl>
    </section>
  {{end}}

  {{if .ExitProtection}}
    {{template "hypothetical-form" .}}
    <section id="exit-protection" aria-labelledby="exit-protection-title">
      <p class="muted">현재 변경 가능 항목 1개 · <code>exit.common-policy</code></p>
      <h2 id="exit-protection-title">청산/보호 · 익절 정책</h2>
      <p>신규 관리 포지션에만 적용할 공통 정책이다. 기존 포지션 snapshot과 LIVE/lane 상태는 자동으로 재결합하지 않는다.</p>
      <ol class="optimization-steps" aria-label="익절 보호 설정 적용 순서">
        <li><strong>1 · preset 선택</strong><span>서버가 제공한 세 정책 중 하나만 선택</span></li>
        <li><strong>2 · before/after 확인</strong><span>별도 읽기 전용 preview에서 영향 범위 검토</span></li>
        <li><strong>3 · 3초 확인 후 적용</strong><span>체크박스와 승인 버튼으로 명시적 적용</span></li>
      </ol>
      {{if .LegacyLoadErr}}<p class="danger">다음 기동 값(config)을 읽지 못했다: <code>{{.LegacyLoadErr}}</code></p>{{end}}
      {{if eq .Snapshot.Version 0}}<p class="aside">lifecycle command seam 미배선 · 조회만 가능하다.</p>{{end}}
      {{range .Fields}}
      <fieldset class="setting-row{{if .ConfigurationError}} setting-error{{end}}" {{if .ConfigurationError}}aria-readonly="true"{{end}}>
        <legend>{{.Label}} <code>{{.Key}}</code></legend>
        <p>{{.Description}}</p>
        {{if .ConfigurationError}}<p class="danger configuration-error" role="alert"><strong>설정 오류 · 읽기 전용</strong><br>{{.ConfigurationError}} owner descriptor를 바로잡기 전에는 preset preview와 apply를 제공하지 않는다.</p>{{end}}
        <dl class="setting-values">
          <div><dt>기본값</dt><dd>{{.Default}}</dd></div>
          <div><dt>{{if .CommonPolicy}}콘솔 선택 · Desired{{else}}Desired{{end}}</dt><dd><strong>{{.Desired}}</strong></dd></div>
          {{if .CommonPolicy}}<div><dt>다음 기동 값(config)</dt><dd><strong>{{.NextStart}}</strong></dd></div>{{end}}
          <div><dt>{{if .CommonPolicy}}실행 중 엔진 값 · Effective{{else}}Effective{{end}}</dt><dd><strong>{{.Effective}}</strong></dd></div>
          <div><dt>단위</dt><dd>{{.Unit}}</dd></div>
          <div><dt>적용</dt><dd>{{.ApplyTiming}}</dd></div>
          <div><dt>안전 방향</dt><dd>{{.Safety}}</dd></div>
          <div><dt>Owner</dt><dd>{{template "tech" .Owner}}</dd></div>
          <div><dt>출처</dt><dd><code>{{.PolicyID}}</code> {{.PolicyVersion}} {{if .Evidence}}· evidence <code>{{.Evidence}}</code>{{end}}</dd></div>
        </dl>
      </fieldset>
      {{end}}
      {{with .CommonPolicyNotices}}<div role="status"><ul class="notice common-policy-notices">{{range .}}<li>{{.}}</li>{{end}}</ul></div>{{end}}
      {{if .CommonPolicyFloorOnly}}<p class="aside common-policy-floor-only">편입 floor-only(다음 기동 값 기준): {{.CommonPolicyFloorOnly}}</p>{{end}}

      {{with .PresetMatrix}}
      <div class="table-scroll" role="region" aria-label="공통 익절 보호 정책 preset 비교" tabindex="0">
        <table class="preset-compare">
          <thead><tr><th scope="col">단계</th>{{range .Policies}}<th scope="col"><strong>{{.Label}}</strong>{{if .Recommended}}<br><span class="status-pill">추천 · 자동 저장 안 함</span>{{end}}<br><code>{{.ID}}</code>{{if .Selected}} · <strong>현재 선택(config · 다음 기동 값)</strong>{{end}}<br><small>{{.Summary}}</small>{{if eq .ID "COMMON_LADDER_HYBRID_50"}}<br><small>약 50%를 남기고 T4부터 high-water -6.5% 보호를 사용한다.</small>{{end}}</th>{{end}}</tr></thead>
          <tbody>{{range .Rows}}<tr><th scope="row">{{.Label}}</th>{{range .Cells}}<td><dl><dt>목표 수익률</dt><dd><strong>{{.Target}}</strong></dd><dt>진입가 대비 보호</dt><dd>{{.Stop}}</dd><dt>잔량 기준 익절</dt><dd>{{.Partial}}</dd></dl></td>{{end}}</tr>{{end}}</tbody>
          <tfoot><tr><th scope="row">선택</th>{{range $.Policies}}<td>{{if $.ExitPolicyWritable}}
          <form method="post" action="/optimization/exit-policy" class="choice-action">
            <input type="hidden" name="csrf" value="{{$.CSRF}}">
            <input type="hidden" name="base_version" value="{{$.Snapshot.Version}}">
            <input type="hidden" name="category" value="exit-protection">
            <input type="hidden" name="setting_key" value="exit.common-policy">
            <input type="hidden" name="option_id" value="{{.ID}}">
            <button type="submit" {{if .Disabled}}disabled aria-disabled="true" aria-describedby="policy-reason-{{.ID}}"{{end}}>{{.ButtonLabel}}</button>{{if .Disabled}}
            <p class="muted policy-disabled-reason" id="policy-reason-{{.ID}}">{{.DisabledReason}}</p>{{end}}
          </form>
          {{else}}<p class="muted preset-readonly" role="status">읽기 전용 · owner descriptor 확인 필요</p>
          {{end}}</td>{{end}}</tr></tfoot>
        </table>
      </div>
      {{end}}

      <section aria-labelledby="broker-protection-title">
        <h3 id="broker-protection-title">브로커 상주 보호</h3>
        <p class="muted">현재 공통 보호선과 브로커에 남아 있는 보호주문을 함께 읽는다. 종목·가격·수량·사유 입력과 LIVE 전체 활성화는 없다.</p>
        {{if .ProtectionLoadErr}}<p class="danger" role="alert">보호 상태를 읽지 못했다: {{.ProtectionLoadErr}}</p>{{end}}
        {{if not .ProtectionWired}}
        <div class="detail-grid" aria-readonly="true">
          <div><strong>브로커 보호: 미검증/사용 불가</strong>{{template "tech" "a045"}}<p class="muted">엔진이 꺼져도 손절이 남는 기능이다.</p></div>
          <dl><dt>Capability</dt><dd>지원 확인 전 사용 불가</dd><dt>Activation</dt><dd>OFF</dd>
            <dt>Desired</dt><dd>OFF</dd><dt>Effective</dt><dd>UNWIRED</dd><dt>적용 시점</dt><dd>운영자 별도 승인 후 다음 엔진 기동</dd>
            <dt>Provenance</dt><dd>signed attestation 및 engine command seam 없음</dd></dl>
        </div>
        {{end}}
        {{range .Protections}}
        <article class="detail-grid" aria-label="{{.Symbol}} 브로커 보호 상태">
          <div><strong>{{.Symbol}}</strong><p class="muted">{{.Explanation}}</p></div>
          <dl><dt>Capability</dt><dd>{{.Capability}}</dd><dt>Activation</dt><dd>{{.Activation}}</dd>
            <dt>Desired / Effective</dt><dd>{{.Desired}} / <strong>{{.Effective}}</strong></dd>
            <dt>Effective trigger</dt><dd>{{.EffectiveTrigger}}</dd><dt>보호 수량</dt><dd>{{.ProtectedQuantity}}</dd>
            <dt>Broker ID</dt><dd><code>{{.BrokerID}}</code></dd><dt>Updated at</dt><dd>{{.UpdatedAt}}</dd>
            <dt>Reconcile</dt><dd>{{.ReconcileReason}}</dd><dt>적용 시점</dt><dd>{{.ApplyTiming}}</dd>
            <dt>Provenance</dt><dd>{{.Provenance}}</dd></dl>
          {{if .WeakeningActionToken}}
          <form method="post" action="/optimization/exit-protection/preview">
            <input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="action_token" value="{{.WeakeningActionToken}}">
            <button type="submit" class="secondary">{{.WeakeningAction}}</button>
          </form>
          {{end}}
        </article>
        {{end}}
      </section>
      {{if .History}}
      <details class="history-panel">
        <summary>이 카테고리 rollback 후보 보기</summary>
        <p>Rollback도 과거 row를 수정하지 않고 현재 registry로 새 candidate를 만든다.</p>
        <div class="table-scroll" role="region" aria-label="익절 보호 설정 이력" tabindex="0">
        <table><tr><th>Version</th><th>Actor / reason</th><th>Desired</th><th>동작</th></tr>
        {{range .History}}<tr><td>v{{.Version}}</td><td><code>{{.Actor}}</code><br><code>{{.Reason}}</code></td>
          <td>{{index .Desired "exit.common-policy"}}</td><td>
          {{if ne .Version $.Snapshot.Version}}<form method="post" action="/optimization/exit-policy">
            <input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="action" value="rollback-preview">
            <input type="hidden" name="base_version" value="{{$.Snapshot.Version}}"><input type="hidden" name="target_version" value="{{.Version}}">
            <input type="hidden" name="category" value="exit-protection"><button type="submit">이 version rollback 미리보기</button>
          </form>{{else}}현재{{end}}</td></tr>{{end}}
        </table></div>
      </details>
      {{end}}
    </section>
  {{end}}

  {{if .PositionManagement}}
    <section aria-labelledby="position-management-title">
      <h2 id="position-management-title">종목별 관리</h2>
      <p class="relay-summary">설정 저장과 position lifecycle command를 섞지 않는다. <a class="button-link" href="/position-management">현재 포지션 상속·override·release 상태 보기</a> · owner descriptor adapter가 아직 settingmeta registry에 연결되지 않아 이 category는 읽기 전용이며 label/default를 임의로 만들지 않는다.</p>{{template "tech" "a044"}}
    </section>
  {{end}}

  {{if .CandidateFilters}}
    <section id="candidate-filters" aria-labelledby="candidate-filters-title">
      <h2 id="candidate-filters-title">후보 필터</h2>
      <p class="aside"><strong>미승인 · passed 구조적 0 · verdict 비활성</strong></p>
      <p class="muted">owner가 승인한 registry option 전에는 숫자 0을 기본 threshold처럼 표시하지 않고 모든 행을 읽기 전용으로 유지한다. 주문·RiskIntent·LIVE 상태는 변경하지 않는다.</p>{{template "tech" "a046"}}
      <nav class="filter-bar" aria-label="후보 필터 시장 전환"><a href="#candidate-filters-KR">KR regular</a><a href="#candidate-filters-US">US regular</a></nav>
      {{with .CandidateFilterMatrix}}<div class="table-scroll" role="region" aria-label="후보 필터 KR US 행렬" tabindex="0"><table class="veto-matrix">
        <thead><tr><th scope="col">판정 key</th><th id="candidate-filters-KR" scope="col">KR regular</th><th id="candidate-filters-US" scope="col">US regular</th></tr></thead>
        <tbody>{{range .Rows}}<tr><th scope="row"><code>{{.Key}}</code><br>{{.Label}}</th>{{if .Common}}<td class="matrix-common" colspan="2">{{template "candidate-filter-matrix-cell" .KR}}</td>{{else}}<td>{{template "candidate-filter-matrix-cell" .KR}}</td><td>{{template "candidate-filter-matrix-cell" .US}}</td>{{end}}</tr>{{end}}</tbody>
      </table></div>{{end}}
    </section>
  {{end}}

  {{if .StrategyRuntime}}
    <section aria-labelledby="strategy-runtime-title">
      <h2 id="strategy-runtime-title">전략·실행</h2>
      <div class="aside"><strong>lane desired OFF · engine autostart OFF · scheduler desired OFF</strong></div>
      <p class="relay-summary">lane ON, autostart, automation gate, LIVE trading은 서로 다른 권한이다. 이 카테고리는 서버가 확정한 desired/effective와 blocker를 읽기만 하며 어느 권한도 켜지 않는다. <span class="actions">
        <a class="button-link" href="/strategy-runtime">전략 lane 상태 보기</a>
        <a class="button-link secondary-link" href="/strategy-runtime/market-schedule">시장·일정 상태 보기</a>
      </span></p>
    </section>
  {{end}}

  {{if .PerformanceHistory}}
    <section aria-labelledby="performance-history-title">
      <h2 id="performance-history-title">성과·이력</h2>
      <div class="aside"><strong>{{.PerformanceWindow.Text}} · 읽기 전용</strong></div>
      <p class="relay-summary">서버가 고정한 조회 범위의 성과를 보여주며 이 카테고리에서 값을 입력하거나 저장하지 않는다. 측정 불가를 0으로 꾸며내지 않고 누락 사유를 함께 표시한다. <a class="button-link" href="/performance-history">레인 성과 상세 보기</a></p>
      {{if .Audit}}<div class="table-scroll" role="region" aria-label="설정 변경 감사 이력" tabindex="0"><table>
        <tr><th>Version</th><th>Key</th><th>Before → After</th><th>Actor / reason</th><th>Audit</th></tr>
        {{range .Audit}}<tr><td>v{{.Version}}</td><td><code>{{.Key}}</code></td><td>{{if .BeforeOptionID}}{{.BeforeOptionID}}{{else}}미승인{{end}} → {{if .AfterOptionID}}{{.AfterOptionID}}{{else}}미승인{{end}}</td>
        <td><code>{{.Actor}}</code><br><code>{{.Reason}}</code></td><td><code>{{.AuditID}}</code></td></tr>{{end}}
      </table></div>{{else}}<p class="muted">아직 적용 이력이 없다.</p>{{end}}
    </section>
  {{end}}
  </div>
</div>
{{template "foot" .}}
{{end}}

{{define "candidate-filter-matrix-cell"}}
{{if not .Registered}}<p class="muted">{{.Market}} {{.Session}} · 이 시장에 등록 없음</p>{{else}}
<dl><dt>시장 / 세션</dt><dd>{{.Market}} / {{.Session}}</dd>
<dt>default state</dt><dd>미승인 (<code>{{.DefaultState}}</code>)</dd><dt>desired</dt><dd>미승인 — 숫자 값 없음 (<code>{{.DesiredState}}</code>)</dd>
<dt>effective</dt><dd>미승인 — verdict 비활성 (<code>{{.EffectiveState}}</code>)</dd><dt>단위 / 유효 범위</dt><dd>{{.Unit}} / {{.ValidRange}}</dd>
<dt>판정 방향</dt><dd>{{.Direction}}</dd><dt>표본 / evidence</dt><dd><code>{{.SampleState}}</code> / <code>{{.EvidenceState}}</code></dd>
<dt>적용 시점</dt><dd>{{.ApplyTiming}}</dd><dt>누락</dt><dd>{{range .MissingEvidence}}<code>{{.}}</code> {{end}}</dd>
<dt>preview / CAS</dt><dd>CAS 필수 · {{.PreviewContract}}</dd>{{if .LegacyValue}}<dt>legacy provenance</dt><dd><code>{{.LegacyValue}}</code> · <code>{{.Provenance}}</code> — desired/effective로 승격하지 않음</dd>{{end}}</dl>
<details class="tech filter-description"><summary>설명</summary><p class="muted">{{.Help}}</p></details>
{{end}}
{{end}}

{{define "optimization-preview"}}
{{template "head" .}}
<p><a href="/optimization?category={{.Preview.Category}}">최적화 / {{.Preview.Category}}</a></p>
<p class="muted">2단계 · 읽기 전용 검토</p>
<h1>설정 변경 미리보기</h1>
<p class="notice"><strong>아직 적용되지 않았다.</strong> before/after, 적용 시점과 권한 불변을 확인한다.</p>
<section class="preview-review" aria-labelledby="preview-diff-title" aria-readonly="true">
  <h2 id="preview-diff-title">바뀌는 항목 · {{len .Preview.Changes}}개</h2>
  <div class="table-scroll" role="region" aria-label="설정 변경 before after" tabindex="0"><table>
    <tr><th>Key</th><th>Before</th><th>After</th><th>적용</th><th>안전 방향</th></tr>
    {{range .Preview.Changes}}<tr><td><code>{{.Key}}</code></td><td>{{if .BeforeOptionID}}{{.BeforeOptionID}}{{else}}미승인{{end}}</td>
    <td><strong>{{if .AfterOptionID}}{{.AfterOptionID}}{{else}}미승인{{end}}</strong></td><td>{{.ApplyTiming}}</td><td>{{.Safety}}</td></tr>{{end}}
  </table></div>
  <dl>
    <dt>Base version</dt><dd>v{{.Preview.BaseVersion}}</dd><dt>Evidence</dt><dd><code>{{.Preview.Evidence.Status}}</code> {{.Preview.Evidence.Digest}}</dd>
    <dt>기존 포지션</dt><dd>{{if .Preview.ExistingPositionsUnchanged}}변경 안 함{{else}}거부{{end}}</dd>
    <dt>LIVE/lane/gate</dt><dd>{{if .Preview.LiveStateUnchanged}}변경 안 함{{else}}거부{{end}}</dd>
    <dt>재시작</dt><dd>{{if .Preview.RestartRequired}}필요{{else}}불필요{{end}}</dd>
    <dt>effective entry</dt><dd>{{if .Preview.EffectiveEntryAfterApply}}유지{{else}}OFF · manifest 재승인 필요{{end}}</dd>
    {{with .CommonPolicy}}<dt>다음 기동 값(config) — 실제로 바뀌는 before</dt><dd>{{.Before}}{{if .ConfigUnchanged}} · config 불변 — 이력만 맞춤{{end}}</dd>
    <dt>편입 floor-only(after 기준)</dt><dd>{{.FloorOnly}}</dd>{{end}}
  </dl>
</section>
<section class="sticky-save" aria-labelledby="preview-approval-title" {{if .Preview.RiskConfirmationRequired}}data-risk-preview data-not-before-ms="{{.NotBeforeUnixMilli}}"{{end}}>
  <p class="muted">3단계 · 최종 확인</p>
  <h2 id="preview-approval-title">이 변경만 승인·적용</h2>
  {{if .Preview.RiskConfirmationRequired}}
  <p class="danger">보호 또는 위험 계약에 영향을 줄 수 있어 3초 확인 대기가 적용된다. 문구나 사유를 직접 입력하지 않는다.</p>
  <p class="notice" role="status" aria-live="polite" data-risk-countdown>{{if .Waiting}}{{.WaitSecs}}초 남음{{else}}승인 가능{{end}}</p>
  {{end}}
  <form method="post" action="/optimization/exit-policy">
    <input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="action" value="apply">
    <input type="hidden" name="capability" value="{{.Preview.Capability}}">
    {{if .Preview.RiskConfirmationRequired}}<label class="confirm-check"><input type="checkbox" name="confirm" value="yes" required data-risk-confirm> before/after, 기존 포지션 불변, LIVE 권한 분리를 확인했다.</label>
    {{else}}<input type="hidden" name="confirm" value="yes">{{end}}
    <div class="actions approval-actions"><a class="button-link secondary-link" href="/optimization?category={{.Preview.Category}}">취소</a><button type="submit" {{if .Preview.RiskConfirmationRequired}}data-risk-submit disabled{{end}}>이 changed subset 승인·적용</button></div>
  </form>
</section>
{{if .Preview.RiskConfirmationRequired}}<script>{{optimizationPreviewScript}}</script>{{end}}
{{template "foot" .}}
{{end}}

{{define "optimization-commit-after-external"}}<!doctype html>
<html lang="ko"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="same-origin"><title>거부됨 — tossctl console</title>
<style>{{template "style"}}</style></head><body><main>
<h1>config 는 저장되었을 수 있음 — 최적화 이력 확정 실패</h1>
<p class="danger">적용의 config 저장은 끝났지만 최적화 이력 확정이 실패했다. 사유: {{.Detail}}</p>
<p><a href="/optimization?category=exit-protection">최적화 · 공통 정책의 『다음 기동 값』을 확인하라</a> — 화면의 값이 진실이고, 같은 정책을 다시 적용하면 이력이 맞춰진다.</p>
</main></body></html>
{{end}}

{{define "optimization-conflict"}}
{{template "head" .}}
<p><a href="/optimization?category={{.Category}}">최적화 / {{.Category}}</a></p>
<h1>설정 version 충돌</h1>
<p class="danger" role="alert">base v{{.BaseVersion}} 승인 중 latest v{{.LatestVersion}}을 확인했다. stale draft를 자동 retry하지 않았다.</p>
<section aria-labelledby="optimization-conflict-diff">
  <h2 id="optimization-conflict-diff">Attempted → latest field diff</h2>
  <p>시도한 draft는 비교용으로만 읽기 전용으로 보존했다. 최신 desired/effective를 확인한 뒤 명시적으로 돌아가거나 새 preview를 만든다.</p>
  <div class="table-scroll" role="region" aria-label="충돌한 설정 비교" tabindex="0"><table>
    <tr><th>Key</th><th>Attempted</th><th>Latest desired</th><th>Latest effective</th></tr>
    {{range .Rows}}<tr><td><code>{{.Key}}</code></td><td>{{.Attempted}}</td><td>{{.LatestDesired}}</td><td>{{.LatestEffective}}</td></tr>{{end}}
  </table></div>
  <div class="actions conflict-actions">
    <a class="button-link secondary-link" href="/optimization?category={{.Category}}">최신값으로 돌아가기</a>
    {{if .CanRepreview}}<form method="post" action="/optimization/exit-policy">
      <input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="base_version" value="{{.LatestVersion}}">
      <input type="hidden" name="category" value="{{.Category}}"><input type="hidden" name="setting_key" value="{{.RepreviewKey}}">
      <input type="hidden" name="option_id" value="{{.RepreviewOption}}"><button type="submit">보존한 draft로 새 preview</button>
    </form>{{end}}
  </div>
</section>
{{template "foot" .}}
{{end}}

{{define "performance-history"}}
{{template "head" .}}
<p><a href="/optimization">최적화</a> / <code>performance-history</code></p>
<h1>성과 이력 <span class="muted">레인별 · 읽기 전용</span></h1><span class="status-pill scope">읽기 전용</span>
<details class="scope"><summary>이 화면의 경계</summary>
<p class="page-intro muted">StockOS lane-console 정보 구조처럼 필터 상태, 결과, 근거와 누락 이유를 한 화면에 둡니다.
이 화면은 기존 journal·position 관측에서 만든 파생 결과만 읽으며 주문, 설정 저장, lane 토글 또는 LIVE 승인을 제공하지 않는다.</p>
</details>

<section aria-labelledby="performance-filter-title">
  <h2 id="performance-filter-title">서버 조회 기본값</h2>
  <div class="filter-bar" aria-label="고정된 성과 조회 범위" aria-readonly="true">
    {{if .Window.Unmeasured}}<span class="status-pill">{{.Window.Text}}</span>{{else}}{{range .Window.Parts}}<span class="status-pill">{{.}}</span>
    {{end}}{{end}}
  </div>
  <p class="muted">화면 필터일 뿐 거래 정책 기본값이 아니다. 입력하거나 저장할 값이 없다.</p>
</section>

{{if .Unwired}}
<p class="aside"><strong>performance.db 조회 seam 미배선</strong> — 성과를 0으로 꾸미지 않는다.</p>
{{else if .LoadErr}}
<p class="danger">성과를 읽지 못했다. 값은 변경되지 않았다: <code>{{.LoadErr}}</code></p>
{{else}}
<section aria-labelledby="performance-state-title">
  <h2 id="performance-state-title">측정 상태</h2>
  <dl>
    <dt><code>complete</code></dt><dd>{{.View.States.Complete}}건 · 전체 식별자 chain 확인</dd>
    <dt><code>link_missing</code></dt><dd>{{.View.States.LinkMissing}}건 · {{.View.Explanation "link_missing"}}</dd>
    <dt><code>not_measured</code></dt><dd>{{.View.States.NotMeasured}}개 거래 · {{.View.Explanation "not_measured"}}</dd>
    <dt><code>insufficient_sample</code></dt><dd>{{.View.States.InsufficientSample}}개 묶음 · {{.View.Explanation "insufficient_sample"}}</dd>
  </dl>
</section>

{{if .View.Aggregates}}
{{range .View.Aggregates}}
<section aria-labelledby="lane-{{.LaneID}}-{{.PolicyID}}">
  <h2 id="lane-{{.LaneID}}-{{.PolicyID}}"><code>{{.LaneID}}</code> · <code>{{.PolicyID}}</code></h2>
  {{if eq .Status "insufficient_sample"}}
  <p class="aside"><strong>insufficient_sample · 추천 근거로 사용 불가</strong></p>
  {{else}}<p class="ok"><strong>complete</strong></p>{{end}}
  <dl>
    <dt>시장 / 표본 / 기간</dt><dd>{{.Market}} / {{.Samples}}건 / 최근 {{$.View.Query.PeriodDays}}일</dd>
    <dt>lane provenance</dt><dd><code>{{.LaneID}}@{{.LaneVersion}}</code></dd>
    <dt>policy provenance</dt><dd><code>{{.PolicyID}}@{{.PolicyVersion}}</code></dd>
    <dt>query semantics</dt><dd><code>{{.SemanticsVersion}}</code></dd>
    <dt>observation source</dt><dd>{{if .ObservationProvenance}}<code>{{.ObservationProvenance}}</code>{{else}}<code>not_measured</code>{{end}}</dd>
  </dl>
  <table class="data-table">
    <caption>지표 정의와 표본</caption>
    <thead><tr><th scope="col">지표</th><th scope="col">값</th><th scope="col">단위</th><th scope="col">표본</th><th scope="col">기간</th><th scope="col">provenance</th><th scope="col">쉬운 정의</th></tr></thead>
    <tbody>{{range .Metrics}}
      <tr>
        <th scope="row" data-label="지표">{{.Label}}</th>
        <td data-label="값">{{if eq .Status "not_measured"}}<code>not_measured</code>{{else}}<strong>{{.Value}}</strong>{{end}}</td>
        <td data-label="단위">{{.Unit}}</td>
        <td data-label="표본">{{.Samples}}건</td>
        <td data-label="기간">최근 {{$.View.Query.PeriodDays}}일</td>
        <td data-label="provenance"><code>{{.Provenance}}</code></td>
        <td data-label="쉬운 정의">{{.Help}}</td>
      </tr>
    {{end}}</tbody>
  </table>
</section>
{{end}}
{{else}}
<p class="aside">고정 조회 범위에 complete lineage 거래가 없다. 빈 결과는 성과 0이 아닙니다.</p>
{{end}}

<section aria-labelledby="performance-attribution-title">
  <h2 id="performance-attribution-title">시장·캠페인별 성과 귀속 <code>attribution</code></h2>
  <p class="muted">파생 DB에 저장된 exact identifier chain만 표시한다. 누락값은 symbol/time으로 추정하지 않는다.</p>
  {{if .AttributionErr}}<p class="aside">Attribution generation을 읽지 못했다. aggregate를 0으로 바꾸지 않는다: <code>{{.AttributionErr}}</code></p>
  {{else if .Attributions}}
  <div class="table-scroll" role="region" aria-label="Market · campaign attribution" tabindex="0"><table class="data-table">
    <thead><tr><th scope="col">계좌</th><th scope="col">시장·종목</th><th scope="col">Lane</th><th scope="col">Campaign·leg</th><th scope="col">상태</th><th scope="col">수량</th><th scope="col">원통화 PnL</th><th scope="col">보고통화 PnL·FX</th><th scope="col">누락 근거</th></tr></thead>
    <tbody>{{range .Attributions}}<tr>
      <td data-label="계좌"><code>{{.AccountLabel}}</code></td>
      <td data-label="시장·종목"><code>{{.Row.Key.Market}}</code> · <code>{{.Row.Key.Ticker}}</code></td>
      <td data-label="Lane"><code>{{.Row.Key.LaneID}}@{{.Row.Key.LaneVersion}}</code></td>
      <td data-label="Campaign·leg"><code>{{.Row.Key.CampaignID}}</code> · <code>{{.Row.Key.LegID}}</code></td>
      <td data-label="상태"><code>{{.Row.LineageStatus}}</code>{{if .Row.FullyClosed}} · closed{{else}} · residual open{{end}}</td>
      <td data-label="수량">acquired <code>{{.Row.AcquiredQuantity}}</code> / closed <code>{{.Row.ClosedQuantity}}</code> / residual <code>{{.Row.ResidualQuantity}}</code></td>
      <td data-label="원통화 PnL"><code>{{.Row.Source.NetPnL.Status}}</code> · {{.Row.Source.NetPnL.Value}} {{.Row.Source.Currency}}</td>
      <td data-label="보고통화 PnL·FX"><code>{{.Row.Reporting.NetPnL.Status}}</code> · {{.Row.Reporting.NetPnL.Value}} {{.Row.Reporting.Currency}} · FX <code>{{.Row.Reporting.FXSource}}@{{.Row.Reporting.FXSourceVersion}}</code></td>
      <td data-label="누락 근거">lineage {{range .Row.MissingLineage}}<code>{{.}}</code> {{end}} measurement {{range .Row.MissingMeasurements}}<code>{{.}}</code> {{end}}</td>
    </tr>{{end}}</tbody>
  </table></div>
  {{else}}<p class="aside">저장된 attribution generation에 표시할 row가 없다. 이는 손익 0이 아니다.</p>{{end}}
</section>
{{end}}
{{template "foot" .}}
{{end}}

{{define "protection-preview"}}
{{template "head" .}}
<p><a href="/optimization?category=exit-protection">최적화 · 청산/보호</a></p>
<h1>보호 약화 확인</h1>
<p class="danger" role="alert"><strong>브로커 보호가 약해질 수 있다.</strong> preview 뒤 최소 3초 동안 영향 범위를 확인한다.</p>
<dl><dt>종목</dt><dd>{{.Preview.Symbol}}</dd><dt>Before</dt><dd>{{.Preview.Before}}</dd><dt>After</dt><dd>{{.Preview.After}}</dd>
  <dt>영향 포지션</dt><dd>{{.Preview.AffectedPositions}}</dd><dt>영향 수량</dt><dd>{{.Preview.AffectedQuantity}}</dd>
  <dt>보호 공백 가능성</dt><dd>{{.Preview.CoverageGap}}</dd><dt>적용 시점</dt><dd>{{.Preview.ApplyTiming}}</dd></dl>
<form method="post" action="/optimization/exit-protection/apply">
  <input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="capability" value="{{.Preview.Capability}}">
  <label><input type="checkbox" name="confirm" value="yes" required> 위 before/after와 보호 공백 가능성을 확인했다.</label>
  <p><button type="submit">3초 후 현재 행에만 적용</button></p>
</form>
<p><a href="/optimization?category=exit-protection">취소하고 현재 상태 다시 보기</a></p>
{{template "foot" .}}
{{end}}

{{define "market-schedule"}}
{{template "head" .}}
<p><a href="/optimization?category=strategy-runtime">최적화</a> / <code>strategy-runtime</code></p>
<h1>시장·일정</h1><span class="status-pill scope">읽기 전용</span>
<details class="scope"><summary>이 화면의 경계</summary>
<p class="muted">서버가 정의한 시장·세션 선택지와 official exchange calendar 근거를 읽는 화면이다. 임의 종목, 운영 사유, 시각 또는 휴장일을 입력하지 않으며 주문·운영 토글·설정을 변경하지 않는다.</p>
</details>
{{if .LoadErr}}<p class="danger">상태를 읽지 못해 닫힌 기본값을 표시한다. 신규 진입은 fail-closed다.</p>{{end}}
{{if .Unwired}}<p class="aside">scheduler seam 미배선 — 닫힌 기본값만 표시한다.</p>{{end}}
<section aria-labelledby="scheduler-state-heading"><h2 id="scheduler-state-heading">Scheduler 상태</h2><div class="table-scroll" role="region" aria-label="Scheduler 상태" tabindex="0"><table>
<tr><th>항목</th><th>기본값</th><th>Desired</th><th>Effective</th></tr>
<tr><th>Scheduler</th><td>OFF</td><td>{{.SchedulerDesired}}</td><td><strong>{{.SchedulerEffective}}</strong></td></tr>
<tr><th>자동 시작</th><td>OFF</td><td>{{.AutoStartDesired}}</td><td>{{.AutoStartEffective}}</td></tr>
<tr><th>시장</th><td>선택 시장 없음</td><td colspan="2">{{.Market}}</td></tr><tr><th>세션</th><td>정규장</td><td colspan="2">{{.Session}}</td></tr>
<tr><th>적용 시점</th><td>다음 엔진 기동</td><td colspan="2">{{.ApplyTiming}}</td></tr></table></div>
<p class="muted">서버 정의 시장 범위: 선택 시장 없음, 한국, 미국. 서버 정의 세션: 정규장.</p></section>
<section aria-labelledby="calendar-heading"><h2 id="calendar-heading">거래소 달력 · 읽기 전용</h2><div class="table-scroll" role="region" aria-label="Exchange calendar · 읽기 전용" tabindex="0"><table>
<tr><th>Source</th><td>{{.CalendarSource}}</td></tr><tr><th>Version</th><td><code>{{.CalendarVersion}}</code></td></tr>
<tr><th>Updated at</th><td>{{.CalendarUpdatedAt}}</td></tr></table></div>
<p>6시간 freshness 또는 장 시작 전 refresh 조건이 실패하면 신규 entry는 대기한다. calendar는 이 화면에서 수정할 수 없다.</p></section>
<section aria-labelledby="decision-heading"><h2 id="decision-heading">현재 결정</h2><div class="table-scroll" role="region" aria-label="현재 결정" tabindex="0"><table>
<tr><th>Typed reason</th><td><code>{{.DecisionReason}}</code></td></tr><tr><th>다음 전환</th><td>{{.NextTransition}}</td></tr></table></div>
<p>{{.DecisionHelp}}</p><p><strong>신규 entry가 대기하거나 꺼져 있어도 exit·reconcile·fill detection은 계속된다.</strong></p></section>
{{template "foot" .}}
{{end}}

{{define "strategy-runtime"}}
{{template "head" .}}
<p><a href="/optimization">최적화</a> / <code>strategy-runtime</code> / <a href="/strategy-runtime/market-schedule">시장·일정</a></p>
<h1>KR · US strategy runtime</h1><span class="status-pill scope">읽기 전용</span>
<details class="scope"><summary>이 화면의 경계</summary>
<p class="muted page-intro">서버 소유 market-keyed projection을 읽기만 한다. 입력·저장·활성화·LIVE·주문·보호 변경 기능은 없다.</p>
</details>
{{if .LoadErr}}<p class="danger" role="alert">runtime projection을 읽지 못했다. 두 시장 모두 신규 진입 OFF와 typed unknown을 표시한다.</p>{{end}}
{{if .Unwired}}<p class="aside">runtime endpoint 미기동 — KR과 US의 dormant OFF/UNOBSERVED/UNWIRED truth를 표시한다.</p>{{end}}
<details class="tech runtime-contract"><summary>공통 projection schema와 golden registry</summary>
<section aria-labelledby="strategy-runtime-contract"><h2 id="strategy-runtime-contract">공통 투영 계약</h2>
<dl><dt>Schema</dt><dd><code>{{.SchemaVersion}}</code></dd><dt>Generated at</dt><dd>{{.GeneratedAt}}</dd>
<dt>Config digest</dt><dd><code>{{.ConfigDigest}}</code></dd><dt>Build digest</dt><dd><code>{{.BuildDigest}}</code></dd></dl>
<p class="muted">활성화 매니페스트에 적는 두 값이다. 엔진이 보고한 값만 표시하며, 관측이 없으면 <code>not_observed</code>다.</p>
<section aria-labelledby="projection-registry"><h2 id="projection-registry">필드 레지스트리 <code>golden</code></h2><p class="muted">Console, REST와 SSE가 공유하는 필드다.</p>
<ul>{{range .Fields}}<li><code>{{.Key}}</code> · {{.Label}} · <code>{{.JSONPointer}}</code></li>{{end}}</ul></section>
</section></details>
<p><a href="/strategy-runtime">상태 새로고침</a> · GET으로 다시 읽기만 하며 설정이나 주문을 보내지 않는다.</p>
<div class="runtime-grid">{{range .Markets}}
<article class="detail-grid runtime-market" aria-readonly="true" data-market="{{.Market}}" data-market-status="{{.Status}}">
  <div><h2>{{.Market}} strategy runtime</h2><span class="status-pill {{.StatusClass}}">{{.Status}}</span>{{if .ErrorCode}} <code>{{.ErrorCode}}</code>{{end}}</div>
  <dl>
    <dt>Lane ID / version</dt><dd><code>{{.LaneID}}</code> / <code>{{.LaneVersion}}</code></dd>
    <dt>Lane desired → effective</dt><dd><strong>{{.LaneDesired}} → {{.LaneEffective}}</strong></dd>
    <dt>Evidence ID</dt><dd><code>{{.EvidenceID}}</code></dd><dt>Evidence digest</dt><dd><code>{{.EvidenceDigest}}</code></dd>
    <dt>Evidence freshness</dt><dd>{{.EvidenceFreshness}}</dd>
    <dt>Campaign / leg</dt><dd><code>{{.CampaignID}}</code> / <code>{{.LegID}}</code></dd>
    <dt>Horizon risk</dt><dd><code>{{.RiskBucket}}</code> · <code>{{.RiskPolicyVersion}}</code> · {{.RiskStatus}}</dd>
    <dt>Scheduler desired → effective</dt><dd>{{.SchedulerDesired}} → {{.SchedulerEffective}}</dd>
    <dt>Calendar</dt><dd><code>{{.CalendarSource}}</code> · <code>{{.CalendarVersion}}</code> · {{.CalendarFreshness}}</dd>
    <dt>Activation</dt><dd>{{.ActivationDesired}} → {{.ActivationEffective}} · {{.ActivationStatus}} · <code>{{.ActivationDigest}}</code></dd>
    <dt>Protection readiness</dt><dd><strong>{{.ProtectionReadiness}}</strong> · <code>{{.ProtectionRefusal}}</code></dd>
    <dt>Reconciliation</dt><dd>{{.ReconciliationStatus}} · <code>{{.ReconciliationRefusal}}</code></dd>
    <dt>First typed refusal</dt><dd><code>{{.FirstRefusal}}</code></dd><dt>Observed at</dt><dd>{{.ObservedAt}}</dd>
  </dl>
</article>
{{end}}</div>
<p><strong>신규 entry가 OFF이거나 runtime이 unavailable이어도 exit·reconcile·보호 감독은 계속된다.</strong></p>
{{template "foot" .}}
{{end}}
{{define "hypothetical-form"}}
<section aria-labelledby="hypothetical-title">
<h2 id="hypothetical-title">가정값 손절 비교</h2>
<p>직접 입력한 연구용 가정입니다. 실시간 시세, 검증된 정책, 보유 종목 또는 주문 가능 여부가 아닙니다. KR/US는 연구 계산 범위이며 Parker 전략은 KR 전용입니다.</p>
<p>손절가 계산에는 시장, 진입가, 가정 호가와 가격 범위가 필요합니다. 수량 계산에는 위험 예산과 두 상한이 추가로 필요합니다. ATR과 신호봉 저가는 직접 입력하며 봉 또는 ATR을 검증하지 않습니다. 목표가와 손익비는 계산하지 않습니다.</p>
<p>초기 손절은 전략 청산 및 공통 익절 보호와 별개입니다. 비용·세금·스프레드·갭·슬리피지·환율과 실제 체결 위험은 포함되지 않아 가격 위험 예산이 총손실을 제한하지 않습니다.</p>
<form method="post" action="/optimization/hypothetical">
<input type="hidden" name="csrf" value="{{.CSRF}}">
<div class="hypothetical-fields"><div><label for="hyp-market">시장 및 통화</label>
<select id="hyp-market" name="market" {{if .HypotheticalMarketError}}aria-invalid="true" aria-describedby="hyp-error-market"{{end}}><option value="">선택</option><option value="KR" {{if eq .HypotheticalMarket "KR"}}selected{{end}}>KR / KRW</option><option value="US" {{if eq .HypotheticalMarket "US"}}selected{{end}}>US / USD</option></select>{{if .HypotheticalMarketError}}<span id="hyp-error-market" class="danger" role="alert">{{.HypotheticalMarketError}}</span>{{end}}</div>
{{range .HypotheticalFields}}
<div><label for="hyp-{{.Key}}">{{.Label}}</label><input id="hyp-{{.Key}}" name="{{.Key}}" value="{{.Value}}" inputmode="decimal" maxlength="32" {{if .Error}}aria-invalid="true" aria-describedby="hyp-error-{{.Key}}"{{end}}>{{if .Error}}<span id="hyp-error-{{.Key}}" class="danger">{{.Error}}</span>{{end}}</div>
{{end}}
</div>
<p>가격 범위 안에서 한 가지 호가 간격을 가정합니다. 실제 거래소 호가표를 검증하지 않습니다.</p>
<button type="submit">계산</button>
</form>
{{with .HypotheticalResult}}
<p>수량과 금액은 계획값이며 체결 결과가 아닙니다. 비용과 갭 등은 포함되지 않습니다.</p>
<div class="table-scroll" role="region" aria-label="연구 후보별 계산 결과" tabindex="0"><table class="hypothetical-results"><tr><th>연구 후보</th><th>상태</th><th>손절가</th><th>주당 거리</th><th>거리 비율 (반올림)</th><th>수량</th><th>가격 위험</th><th>매수금액</th></tr>
{{range .Arms}}<tr><th scope="row">{{.Name}}</th><td>{{.State}}</td><td>{{if .Stop}}{{.Stop}}{{else}}알 수 없음{{end}}</td><td>{{if .Distance}}{{.Distance}}{{else}}알 수 없음{{end}}</td><td>{{if .Percent}}{{.Percent}}{{else}}알 수 없음{{end}}</td><td>{{if .Quantity}}{{.Quantity}}{{else}}알 수 없음{{end}}</td><td>{{if .Risk}}{{.Risk}}{{else}}알 수 없음{{end}}</td><td>{{if .Notional}}{{.Notional}}{{else}}알 수 없음{{end}}</td></tr>{{end}}
</table></div><p>통화: {{if .Currency}}{{.Currency}}{{else}}알 수 없음{{end}} · 정책 적용 불가 · 승인된 성과 근거 없음</p>
{{end}}
</section>
{{end}}
{{define "hypothetical-result"}}{{template "head" .}}<p><a href="/optimization?category=exit-protection">최적화로 돌아가기</a></p><h1>가정값 계산 결과</h1>{{template "hypothetical-form" .}}{{template "foot" .}}{{end}}
`
