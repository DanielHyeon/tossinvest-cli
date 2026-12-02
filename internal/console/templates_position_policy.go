package console

const positionPolicyTemplates = `
{{define "position-policy"}}
{{template "head" .}}
<h1>포지션 정책 <span class="muted">관리 상태</span></h1><span class="status-pill scope">편집 가능</span>
<details class="scope"><summary>이 화면의 경계</summary>
<p class="muted page-intro">StockOS lane console처럼 범위·현재값·실효값·적용 시점을 한 화면에서 확인한다.
직접 입력은 없고 서버가 제공한 현재 행 action과 preset만 선택한다.</p>
</details>
{{if .Notice}}<p class="notice" role="status">{{.Notice}}</p>{{end}}
{{if .LoadErr}}<p class="danger" role="alert">불러오기 실패: <code>{{.LoadErr}}</code></p>{{end}}
{{if not .Wired}}<p class="aside">engine-owned PositionPolicyCommander가 배선되지 않아 조회만 가능하다.</p>{{end}}
{{if .QuarantineErr}}<p class="aside" role="status">판정 격리 상태를 읽지 못했다: <code>{{.QuarantineErr}}</code>. 격리된 포지션이 있어도 이 화면에 표시되지 않는다.</p>{{end}}
{{if .ExitJournalKnown}}{{if not .ExitJournal.Readable}}
{{template "journalstate" .ExitJournal}}
<p class="aside" role="status">exit 평가 근거를 확인할 수 없어 현재 보호선과 다음 exit 단계를 표시하지 않는다.</p>
{{end}}{{end}}

<section aria-labelledby="auto-adoption-heading">
<h2 id="auto-adoption-heading">{{.Descriptor.AutoAdoptionSection}}</h2>
<p class="muted">외부 편입의 저장·편집은 <a href="/settings/standing#adoption">설정·상시</a>에서 한다. 이 표는 기본값·저장된 desired·실행 중 엔진이 읽은 effective를 분리해 보이며, 어느 한쪽으로 덮어쓰지 않는다.</p>
<table class="data-table"><caption>자동편입 설정의 기본값·저장값·실행값</caption><thead><tr>
<th scope="col">구분</th><th scope="col">enabled</th><th scope="col">합성 손절</th><th scope="col">include</th><th scope="col">exclude</th>
</tr></thead><tbody>
<tr><th scope="row" data-label="구분">기본값</th><td data-label="enabled">OFF</td><td data-label="합성 손절">{{.Descriptor.StopDefault}}</td><td data-label="include">없음</td><td data-label="exclude">없음</td></tr>
<tr><th scope="row" data-label="구분">저장값 · desired</th><td data-label="enabled"><strong>{{.Desired.EnabledText}}</strong></td><td data-label="합성 손절"><strong>{{.Desired.StopText}}</strong></td>
<td data-label="include"><code>{{.Desired.IncludesText}}</code></td><td data-label="exclude"><code>{{.Desired.ExcludesText}}</code></td></tr>
<tr><th scope="row" data-label="구분">실행값 · effective</th><td data-label="enabled"><strong>{{.Effective.EnabledText}}</strong></td><td data-label="합성 손절"><strong>{{.Effective.StopText}}</strong></td>
<td data-label="include"><code>{{.Effective.IncludesText}}</code></td><td data-label="exclude"><code>{{.Effective.ExcludesText}}</code></td></tr>
</tbody></table>
{{if .DesiredErr}}<p class="aside" role="status">desired 알 수 없음</p>{{template "tech" .DesiredErr}}{{end}}
{{if .DesiredVerdict}}<p class="danger" role="alert">desired validation 거부 · <code>{{.DesiredVerdict}}</code></p>{{end}}
{{if .RuntimeErr}}<p class="aside" role="status">effective 알 수 없음</p>{{template "tech" .RuntimeErr}}{{end}}
<p class="muted">손절 option 2~20%, 0.5% step · {{.Descriptor.ExcludePrecedence}} · 1주: {{.Descriptor.OneShareBehavior}} · 적용 시점: {{.Descriptor.ApplyTiming}}</p>

<h3>실행 중 편입 대사 차단</h3>
{{if .Blocks}}
<p class="muted">source <code>{{.BlockSource}}</code>. 아래는 편입을 실제로 보류하는 tracker projection이며 원장 전체 cause 목록이 아니다.</p>
<div class="cards">{{range .Blocks}}<article class="card"><h3>{{.Target}}</h3>
<dl><dt>scope</dt><dd><code>{{.Scope}}</code></dd><dt>reason</dt><dd><code>{{.Reason}}</code></dd>
<dt>detail</dt><dd>{{if .Detail}}{{.Detail}}{{else}}—{{end}}</dd><dt>시작·경과</dt><dd>{{.StartedAt}} · {{.Age}}</dd>
<dt>지속성</dt><dd>{{if .Permanent}}<strong class="danger">영구 차단</strong>{{else}}일시 차단{{end}}</dd></dl></article>{{end}}</div>
{{else}}<p class="aside">현재 runtime projection에 active 대사 차단이 없다.</p>{{end}}
</section>

<section aria-labelledby="position-policy-heading">
<h2 id="position-policy-heading">{{.Descriptor.PositionSection}}</h2>
<p>기본값 <strong>공통 정책 상속</strong> · desired는 generation별 override · effective는 저장된 exit snapshot이다.
적용 시점: <strong>{{.Descriptor.ApplyTiming}}</strong>.</p>
<p class="muted">외부 편입 행의 <strong>지금 이 정책으로 바꾸기</strong>는 진입가 · 고점 · 이미 한 익절을 유지한 채 exit 정책만 바꾸고 다음 관측 주기에 반영된다(재기동 불필요). 엔진이 진입한 포지션은 개시 때 정한 정책으로 끝까지 관리된다.</p>
{{template "tech" .Descriptor.Provenance}}
{{if .Rows}}
<table class="data-table"><caption>현재 포지션 policy scope</caption><thead><tr>
<th>계좌·종목</th><th>generation</th><th>현재 상태</th><th>desired/effective</th><th>현재 행 action</th>
</tr></thead><tbody>{{range .Rows}}<tr>
<th scope="row" data-label="계좌·종목"><code>{{.State.AccountRef}}</code><span class="submetric">{{.State.Market}} · {{.State.Symbol}}{{if .Name}} · {{.Name}}{{end}}</span></th>
<td data-label="generation">{{.State.AdoptionGeneration}} <span class="submetric">version {{.State.Version}}</span></td>
<td data-label="현재 상태"><span class="status-pill">{{.Management.Label}}</span>
<span class="submetric">status <code>{{.Management.Status}}</code> · reason <code>{{.Management.Reason}}</code></span>
<span class="submetric">policy lifecycle {{.State.Status}} · provenance {{.State.Provenance}} · eligibility {{.State.Eligibility}}</span>
{{if .Block.Present}}<span class="submetric bad">대사 차단 · {{.Block.Target}} · {{.Block.Reason}}{{if .Block.Detail}} · {{.Block.Detail}}{{end}} · {{.Block.Age}}{{if .Block.Permanent}} · 영구 차단{{end}}</span>{{end}}
{{if .State.HasPendingExit}}<span class="submetric bad">active exit 있음</span>{{end}}
{{if .Quarantine.Present}}<span class="submetric bad">판정 격리 v{{.Quarantine.Version}} · {{.Quarantine.ReasonText}} · {{.Quarantine.Age}} 경과 · 유지 보호선 {{.Quarantine.ProtectionText}}</span>
<span class="submetric bad">이 포지션은 지금 exit 판정 대상이 아니다 — 손절도 평가되지 않는다</span>{{end}}</td>
<td data-label="desired/effective"><strong>{{.State.DesiredLabel}}</strong><span class="submetric">effective {{.State.EffectiveLabel}}</span>
<span class="exit-line-status">exit <strong class="status-pill {{if .ExitLine.Fresh}}ok{{else}}bad{{end}}">{{.ExitLine.StatusText}}</strong>{{if .ExitLine.Reason}} · {{.ExitLine.Reason}}{{end}}</span>
<span class="safety-line" role="group" aria-label="현재 exit 보호선과 다음 단계">현재 보호선 <strong>{{.ExitLine.CurrentProtection}}</strong> · 다음 익절 <strong>{{.ExitLine.NextTarget}}</strong> · 다음 보호선 <strong>{{.ExitLine.NextProtection}}</strong></span>
<span class="submetric">관측가 {{.ExitLine.ObservedPrice}} · 고점 {{.ExitLine.HighWater}} · 평가 {{.ExitLine.EvaluatedAt}}</span></td>
<td data-label="현재 행 action"><div class="actions">{{range .Actions}}<form method="post" action="/position-management/preview">
<input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="action_token" value="{{.Token}}">
<button type="submit" {{if .Danger}}class="secondary"{{end}} aria-label="{{.Label}} preview">{{.Label}}</button></form>{{end}}
{{if and .Quarantine.Present .Quarantine.Token}}<form method="post" action="/position-management/quarantine/preview">
<input type="hidden" name="csrf" value="{{$.CSRF}}"><input type="hidden" name="quarantine_token" value="{{.Quarantine.Token}}">
<button type="submit" class="secondary" aria-label="판정 격리 해제 preview">판정 격리 해제</button></form>{{end}}</div>
{{range .PolicyNotes}}<span class="submetric">{{.}}</span>{{end}}</td>
</tr>{{end}}</tbody></table>
{{else}}<p class="aside">관리할 현재 포지션 행이 없다.</p>{{end}}
</section>
<details class="explain"><summary>서버 제공 손절 option 37개 보기</summary><div class="filter-group">{{range .Descriptor.StopOptions}}<span class="status-pill" data-option-id="{{.ID}}">{{.Label}}</span>{{end}}</div></details>
<p class="muted">이 change는 LIVE/automation toggle을 켜지 않는다. 외부 편입 ON/OFF는 canonical control plane 승인과 함께 별도 적용된다.</p>
{{template "foot" .}}
{{end}}

{{define "position-policy-preview"}}
{{template "head" .}}
<h1>정책 변경 preview</h1>
<section><dl><dt>범위</dt><dd><code>{{.Preview.Before.AccountRef}}</code> · {{.Preview.Before.Market}} · {{.Preview.Before.Symbol}}</dd>
<dt>generation/version</dt><dd>{{.Preview.Before.AdoptionGeneration}} / {{.Preview.Before.Version}}</dd>
<dt>before</dt><dd>{{.Preview.Before.Status}} · desired {{.Preview.Before.DesiredLabel}} · effective {{.Preview.Before.EffectiveLabel}}</dd>
<dt>after</dt><dd>{{.Preview.After.Status}} · desired {{.Preview.After.DesiredLabel}} · effective {{.Preview.After.EffectiveLabel}}</dd>
<dt>reason</dt><dd><code>{{.Preview.Reason}}</code> (server-defined)</dd>
<dt>적용 효과</dt><dd>{{if .Release}}현재 generation을 exit observer 대상에서 제거한다. 보존된 과거 snapshot은 다시 실행되지 않는다.{{else if .Readopt}}엔진 관측가로 fresh t0와 합성 손절을 만들고 high-water·rung·pending을 초기화한 새 generation을 시작한다.{{else if .Reapplying}}열린 포지션의 exit 정책을 지금 바꾼다. 해제 단계가 없어 보호 공백이 없다.{{else}}기존 exit snapshot과 LIVE toggle은 변경하지 않는다.{{end}}</dd>
<dt>restart</dt><dd>불필요 · LIVE toggle은 변경하지 않음</dd></dl></section>
{{with .Preview.Reapply}}<section aria-labelledby="reapply-heading"><h2 id="reapply-heading">바뀌는 값</h2><dl>
<dt>정책</dt><dd><code>{{.Before.PolicyID}}</code> → <code>{{.TargetPolicyID}}</code></dd>
<dt>보호선</dt><dd>현재 <strong>{{.Before.Baseline}}</strong> · 새 정책 계산 <strong>{{.ComputedProtection}}</strong> · 이 선택으로 적용 <strong>{{.AppliedProtection}}</strong></dd>
<dt>도달 단계</dt><dd>{{$.RungText .Before.ActiveRung}} → {{$.RungText .TargetActiveRung}} · 고점이 이미 지난 단계의 부분익절은 소급해 내지 않는다</dd>
<dt>부분익절 비율</dt><dd>{{.Before.TakenRatioTotal}} (유지)</dd>
<dt>유지</dt><dd>진입가 · 고점 · 이미 한 익절은 유지 — 진입가 {{.Before.EntryPrice}} · 초기 손절 {{.Before.InitialStop}} · 고점 {{.Before.HighWater}}</dd>
<dt>반영 시점</dt><dd>다음 관측 주기 · 재기동 불필요 · LIVE toggle 불변</dd></dl>
{{if .LastObservedPrice}}{{if .ProtectionAtOrAboveLast}}<p class="danger" role="alert">적용하면 다음 관측 주기에 잔량 전량이 손절 매도될 수 있음(기준: 저장된 마지막 관측가 {{.LastObservedPrice}})</p>{{end}}{{else}}<p class="aside" role="status">저장된 관측가 없음 — 현재가와 비교 못 함</p>{{end}}
</section>{{end}}
{{if .Lower}}<p class="aside">새 정책의 보호선이 현재보다 낮다. 기본은 현재 보호선을 유지한다 — 낮추려면 아래의 별도 선택을 쓴다.</p>
<form method="post" action="/position-management/apply">
<input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="capability" value="{{.Token}}">
<button type="submit">보호선 유지하고 적용 ({{.Preview.Reapply.AppliedProtection}})</button></form>
<p class="danger" role="alert"><strong>보호선 하향 위험.</strong> 보호선을 {{.Preview.Reapply.Before.Baseline}} → {{.Lower.AppliedProtection}} 로 낮춘다.
이 화면을 읽고 최소 3초 후 명시적으로 체크한 뒤 진행하라. 문구 입력은 요구하지 않는다.</p>
<form method="post" action="/position-management/apply">
<input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="capability" value="{{.LowerToken}}">
<label><input type="checkbox" name="confirm" value="yes" required> 보호선이 낮아지는 위험을 확인했다</label>
<button type="submit" class="secondary">3초 확인 후 보호선 낮춰 적용 ({{.Lower.AppliedProtection}})</button></form>
{{else}}
{{if .LowerErr}}<p class="aside" role="status">보호선 낮춰 적용 선택을 만들지 못했다 — 유지 적용만 가능: <code>{{.LowerErr}}</code></p>{{end}}
{{if .Danger}}<p class="danger" role="alert"><strong>보호 공백 위험.</strong> active exit가 있으면 409로 거부된다.
이 화면을 읽고 최소 {{.WaitSecs}}초 후 명시적으로 체크한 뒤 진행하라. 문구 입력은 요구하지 않는다.</p>{{end}}
{{if not .Danger}}<p class="aside">일반 정책 변경은 추가 대기나 입력 없이 이 preview 그대로 적용된다.</p>{{end}}
<form method="post" action="/position-management/apply">
<input type="hidden" name="csrf" value="{{.CSRF}}"><input type="hidden" name="capability" value="{{.Token}}">
{{if .Danger}}<label><input type="checkbox" name="confirm" value="yes" required> 보호 공백 설명을 확인했다</label>{{end}}
<button type="submit">{{if .Danger}}3초 확인 후 danger action 적용{{else}}preview 그대로 적용{{end}}</button></form>
{{end}}
<p><a href="/position-management">취소하고 현재값 다시 보기</a></p>
{{template "foot" .}}
{{end}}
`
