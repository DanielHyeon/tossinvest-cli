# Operations

운영 측면의 가이드 — API 회귀 감시 cron 설정, 알림 채널 등.

## Private operator API daemon

모바일/VPN용 JSON과 SSE는 console과 별도 `httpapi` service가 제공한다. 구성, 고정
resource, 무입력 UX 계약, signed capability와 API-only rollback 절차는
[Private operator HTTP API](httpapi.md)를 따른다. Compose publish는
`${TOSSOS_VPN_BIND_IP}:${TOSSOS_API_PORT}:37086`이고 공용/LAN interface 사용은
금지한다. 이 service는 engine autostart를 호출하지 않으며 배포 과정도 운영 toggle을
바꾸지 않는다.

## VPN 원격 콘솔

기본 `tossctl console`은 계속 `127.0.0.1` HTTP와 터미널에 출력된 session URL만
사용한다. Compose 원격 모드는 이 기본값의 완화가 아니라 별도 배포 모드다. 단일
운영자의 명시적 선택으로 host loopback 또는 인증된 VPN membership을 application
접근 경계로 사용하며 별도 로그인은 없다. HTTPS, 실제 peer CIDR, 정확한 Host/Origin,
기존 CSRF는 계속 통과해야 한다. 원격 접근은 조회 전용이 아니며 현재 콘솔이 제공하는
설정·엔진 제어·검증 기능을 그대로 쓸 수 있지만,
새 주문 API나 자동 승인을 추가하지 않는다.

### 사전 준비

호스트의 실제 VPN 주소와 VPN client 대역을 먼저 확인한다. 아래 값은 예시이므로
그대로 쓰지 않는다.

```bash
ip -brief address
ip route
```

모바일에서 해석 가능한 VPN DNS 이름(예: `console.vpn.example`)을 준비하고 그
이름이 SAN에 포함된 인증서를 발급한다. 사설 CA를 쓰면 해당 CA를 모바일 OS의
신뢰 저장소에 설치한다. `--insecure` 우회는 없다.

native 실행 예:

```bash
tossctl console \
  --port 37085 \
  --bind 10.8.0.1 \
  --allowed-cidr 10.8.0.0/24 \
  --public-url https://console.vpn.example:37085 \
  --tls-cert /srv/tossos/secrets/tls.crt \
  --tls-key /srv/tossos/secrets/tls.key \
  --trusted-network
```

모든 remote flag는 한 세트다. 일부만 주거나, 전역 CIDR(`/0`), HTTP URL,
URL host와 맞지 않는 인증서 또는 접근 모드 누락이면 기동 전에
실패한다. `X-Forwarded-For`는 신뢰하지 않으므로 NAT가 client VPN 주소를 보존하지
않는 환경에서는 요청이 닫힌 상태로 거부된다.

Compose는 기본적으로 전용 `172.30.85.0/24` bridge를 만들고 그 대역과 실제 VPN
client 대역을 각각 허용한다. 이 bridge는 호스트의 loopback publish를 거쳐 접근할
때 보이는 source 주소를 한정하기 위한 것이다. 해당 대역이 호스트·VPN의 기존 route와
겹치면 `.env`의 `TOSSOS_CONTAINER_CIDR`을 사용하지 않는 사설 대역으로 바꾼다.
컨테이너 종료 유예는 75초다. 엔진이 실행 중이면 최대 60초 동안 현재 loop와 journal
정합 close를 기다린 후 컨테이너를 종료하기 때문이다.

### Docker Compose

`.env.example`을 `.env`로 복사하고 실제 값을 입력한다. 세 secret 원본은 모두
저장소 밖에 두고 `chmod 600`으로 제한한다. `TOSSOS_UID=$(id -u)`와
`TOSSOS_GID=$(id -g)`를 설정하고 두 값이 0이 아닌지 확인한다. Compose는 이
non-root identity로 실행하므로 0600 secret을 읽을 수 있고 config/data directory도
같은 사용자가 읽고 쓸 수 있다. image 자체의 기본 identity는 `10001:10001`이다.

```bash
cp .env.example .env
install -d -m 700 /srv/tossos/config /srv/tossos/data
docker compose config
docker compose build          # 최초 설치에만. 이후 모든 빌드는 `make image CHANGE=…` 다
docker compose up -d
docker compose ps
```

두 번째 빌드부터는 이 `docker compose build` 를 쓰지 않는다. 그것이 직전 이미지의
이름을 가져가 롤백 대상을 없애기 때문이다 — 아래 「롤백 대상은 태그가 없으면
사라진다」와 `make image` 를 본다.

이미지는 host filesystem이나 Git checkout의 mode 보존 여부와 무관하게 entrypoint를
`0755`로 복사해야 한다. NTFS checkout에서도 재빌드한 container가 exit 126으로
재시작하지 않아야 한다.

Compose의 host publish는
`${TOSSOS_VPN_BIND_IP}:${TOSSOS_CONSOLE_PORT}:37085`이며 bind IP가 없으면
`docker compose config`부터 실패한다. `.env`에 `0.0.0.0`이나 LAN/public interface
주소를 넣지 않는다. 컨테이너 안의 `--bind 0.0.0.0`은 port NAT를 받기 위한
것이며 host publish 제한과 애플리케이션 CIDR 검사를 없애지 않는다. 호스트
방화벽에서도 해당 VPN interface와 client CIDR만 허용한다.

`TOSSOS_DATA_DIR`은 `journal.db`와 `audit.log`가 직접 들어 있는 기존 TossOS
애플리케이션 데이터 디렉터리를 가리킨다. Compose는 이를
`/var/lib/tossos/data`에 직접 마운트하고 컨테이너의 `TOSSOS_DATA_DIR`도 같은
경로로 고정한다. XDG base directory를 가리키는 값이 아니므로
`.../data/tossos`처럼 한 단계 더 중첩하지 않는다.

`/healthz`는 GET/HEAD에 `ok`만 반환하며 계좌·설정 상태를 공개하지 않는다.
모바일에서는 먼저 VPN 연결 후 `TOSSOS_PUBLIC_URL/healthz`, 이어서 `/`를 확인한다.
별도 application login이나 token 입력은 없다.

### LIVE 주문과 엔진 자동 시작

설정 화면의 **거래 정책** 네 토글과 **자동화 게이트**는 엔진이 프로그램 주문을
낼 수 있는지 승인한다. 별도의 **엔진 자동 시작**은 프로세스 수명주기만 승인하며
기본 OFF다.

- 자동 시작 ON 저장은 기존 [엔진 시작]과 같은 경로로 즉시 기동을 한 번 시도한다.
- Docker/콘솔이 재기동될 때 ON이면 같은 시도를 한 번 반복한다.
- automation gate, Guardian 한도, capability attestation, 거래 정책, journal
  flock 중 하나라도 기존 startup interlock을 통과하지 못하면 엔진은 거부된다.
- 자동 시작 OFF는 다음 기동만 막는다. 현재 엔진은 대시보드의 [엔진 정지]로
  graceful shutdown해야 한다.
- Compose의 `restart: unless-stopped`와 enabled 상태의 Docker service가 부팅 후
  콘솔을 다시 띄우고, 콘솔이 이 설정을 판정한다. 별도 privileged daemon이나
  Docker socket mount는 없다.

배포·업데이트 절차는 `engine.autostart`를 임의로 켜지 않는다. ON은 trusted-network
브라우저의 CSRF 설정 폼에서 운영자가 직접 저장하고 audit에 남긴다.

### capability 서베이 자동 시작 (`soak.autostart`)

capability soak은 엔진 인터록이 읽는 attestation을 만드는 프로세스다. 서베이가
멈추면 새 증거가 쌓이지 않고, attestation은 만료된다.

**컨테이너를 재생성하면 서베이는 죽는다.** entrypoint가 서베이를 띄우지 않기
때문이다. 2026-08-11 배포에서 실제로 그렇게 됐고, 그것을 고치는 것이 이 설정이다.

- 이 설정에는 **화면이 없다.** 대시보드의 **[soak 재시작]** 버튼이 성공하면 그
  자체가 승인으로 기록된다(audit `soak.autostart`). 버튼을 한 번 누르는 행위가
  "이 프로필은 서베이를 돌린다"는 의사표시다.
- 기본은 OFF다. 키가 없는 설정 파일은 지금까지와 똑같이 동작한다.
- ON이면 콘솔이 기동할 때 **엔진 자동 시작 다음에** 서베이를 한 번 세운다.
  순서가 정해져 있는 이유는 둘이 같은 계좌의 rate budget을 쓰기 때문이다.
- 서베이가 서지 않아도 콘솔은 뜬다. 실패는 stderr 한 줄이다.
- 승인 기록에 실패해도 재시작은 성공으로 보고한다. 그 시점에 서베이는 이미 돌고
  있고, 실패로 보고하면 운영자가 다시 눌러 방금 선 서베이를 죽인다.
- **끄려면 config의 `soak.autostart`를 false로 고친다.** 콘솔에는 서베이 정지
  표면이 원래 없으므로 끄는 버튼도 없다.

`engine.autostart`와 독립이다. 한쪽을 저장해도 다른 쪽은 바뀌지 않는다.

#### attestation 자동 발급 타이머 — `--config-dir`가 필수다

증거가 쌓여도 누가 판정해 발급하지 않으면 attestation은 안 나온다. 그 일을 하는 것이
`~/.config/systemd/user/tossos-attest.{service,timer}`(6시간 간격, `Persistent=true`)이고,
`soak attest`는 기록만 읽으므로 **계좌 호출이 0건**이다.

**이 유닛은 `--config-dir`를 반드시 넘겨야 한다.** 두 경로의 기본값이 다르기 때문이다.

| 플래그 없을 때 | 해석 결과 |
|---|---|
| 기록 (`resolveSoakRecord`) | `journal.DataDir()` → `~/.local/share/tossos/` |
| attestation (`resolveSoakAttestationPath`) | `engine.automation_gate.attestation_file`가 설정되면 그 경로, 아니면 `DefaultPaths().ConfigDir` → `~/.config/tossctl/` |

a060 이후 콘솔이 세우는 서베이는 **config dir**에 기록한다. 그래서 플래그가 없으면 타이머는
**아무도 쓰지 않는 파일**을 판정하고, 건강한 서베이가 도는 내내 6시간마다
`not earned yet`을 남긴다. 2026-08-12에 실제로 그 상태였고(마지막 사이클 12일 전, GET 6종
전부 "never exercised inside the window") 플래그를 넣자 차단 사유가 9건에서 1건으로
떨어졌다.

`--config-dir`는 읽는 기록을 그 profile로 맞춘다. attestation은 같은 profile의 config가
명시한 `engine.automation_gate.attestation_file`을 우선하고, 그것이 없을 때 profile의
`capability-attestation.json`을 쓴다. 따라서 타이머와 콘솔은 동일 resolver의 결과를
사용하며, 그 경로가 엔진 기동 interlock이 읽는 자리다.

갱신 유닛은 `soak attest --record-renewal-status`를 사용한다. 이 선택지는 기본적으로 꺼져
있으며, 켜면 attestation과 같은 전체 경로에 `.renewal-status.json`을 붙인 owner-only 진단 파일만
기록한다. 실패한 갱신의 원인 코드는 제한된 목록으로 저장되며 계좌·자격증명·원시 오류는 저장하지
않는다. 콘솔의 capability-attestation 구역은 이 진단을 12시간 안의 기록으로만 표시하고, 만료
72시간 전 경고도 별도로 보여 준다. 두 표시는 엔진을 정지시키거나 인터록을 완화하지 않는다.

발급 조건(실측): 최신 사이클 ≤2일 · 무인 갱신 연속 **3일** · 토큰 만료 관측 ≥2회 ·
GET 전체 성공. **즉 서베이 상시 가동이 요건이다** — 그래서 위의 `soak.autostart`가 있다.

유닛을 갱신하기 전에는 후보 바이너리에 이 선택지가 있는지 먼저 확인한다.

```bash
~/.local/bin/tossctl soak attest --help | grep -- --record-renewal-status
```

출력이 없으면 새 유닛을 설치하지 않는다. 출력을 확인한 뒤에만 후보 바이너리와
`deploy/systemd/tossos-attest.{service,timer}`를 함께 사용자 systemd 경로에 복사하고,
`systemctl --user daemon-reload` 및 timer 재시작은 운영자가 직접 승인해 실행한다. 되돌릴 때는
직전 바이너리와 직전 두 unit 파일을 복원한 뒤 같은 순서로 reload한다. 이 절차는 renewal 진단
배포에만 해당하며 엔진 재시작이나 automation gate 변경을 포함하지 않는다.

#### autostart를 켠 뒤에는 [soak 재시작]을 누르지 않는다

**누르면 3일 시계가 0으로 돌아간다.** 2026-08-12 실측: 09:04:54의 재시작이 만든 사이클이
`credentials FAILED (rate_limited)`로 끝나 `credential streak 0 of 3`가 됐고, 20분 전의
`endpoints 9/9` 성공 사이클이 window 밖으로 나가 차단 사유가 1건에서 8건으로 되돌아갔다.

기전: 버튼은 공유 토큰 캐시를 지우고(`PrepareSpawn`) 토큰을 다시 교환한 뒤 곧바로 새 사이클의
read 버스트를 낸다. 직전 order walk(30요청·64초)가 연 429 penalty window와 겹치면
`GET /accounts`가 429를 맞고, 그 판정이 자격증명 실패이므로 streak이 끊긴다.

버튼이 잘못된 것이 아니다 — "지금 것을 버리고 새로 시작하겠다"가 그 버튼의 뜻이고 진행 중
사이클을 버리는 것이 거기 포함된다. 다만 `soak.autostart`가 켜진 뒤로는 **누를 이유가 거의
없다**: 배포(컨테이너 재생성)와 콘솔 재시작을 autostart가 모두 덮는다(2026-08-12 양쪽 다
실운영 확인). 서베이가 실제로 죽어 있을 때만 누른다.

### KR/US 전략 후보 권한 파일 — 읽기 전용 계약

전략 런타임은 KR과 US를 같은 시작 웨이브에서 읽지만, 시장별 권한은 합치지 않는다. 각 시장은
config 디렉터리의 정확한 파일 세 개를 소비한다.

- `candidate-thresholds-KR.json`, `candidate-threshold-evidence-KR.bin`,
  `candidate-threshold-activation-KR.json`
- `candidate-thresholds-US.json`, `candidate-threshold-evidence-US.bin`,
  `candidate-threshold-activation-US.json`

모든 파일은 현재 service UID 소유의 regular file, exact mode `0400`이어야 하며 symlink는
거부된다. 사람 승인 파일의 exact SHA-256은 각각
`TOSSOS_CANDIDATE_THRESHOLD_KR_ACTIVATION_SHA256`과
`TOSSOS_CANDIDATE_THRESHOLD_US_ACTIVATION_SHA256`에 canonical
`sha256:<64 lowercase hex>`로 외부에서 pin한다. 승인 레코드는 set/evidence digest,
market/session, version, actor와 승인 시각을 묶는다. 런타임에는 승인 생성·수정·서명·토글 API가
없다.

스케줄 또는 activation이 OFF/미승인이면 해당 시장은 이 파일과 discovery DB를 읽지 않는다.
파일이 존재하고 검증돼도 이는 후보 평가를 허용하는 읽기 권한일 뿐 LIVE 주문 승인이나 worker
activation이 아니다. Risk snapshot, lane input, first-leg admission과 official Gateway cycle이
전부 결합되기 전에는 KR/US worker 모두 OFF다.

### KR/US account-base FX 권한 — 같은 웨이브, 독립 결과

후보 권한까지 준비된 시장만 account-base FX를 읽는다. KR은 official account identity를 다시
확인한 뒤 same-currency identity evidence를 만들고, US는 official 환율과 별도의 사람 승인 haircut
policy를 결합한다. 두 read는 동시에 시작하지만 한쪽 실패가 peer를 취소하지 않는다.

US policy는 config 디렉터리의 owner-only `fx-risk-policy-manifest.json`과 다음 trust pin을 쓴다.

- `TOSSOS_FX_RISK_POLICY_MANIFEST_SHA256`
- `TOSSOS_FX_RISK_POLICY_KEY_ID`
- `TOSSOS_FX_RISK_POLICY_PUBLIC_KEY_BASE64`

런타임은 rate, haircut, freshness나 evidence digest를 환경변수에서 받지 않는다. Manifest의 signed
값과 official Open API 응답에서만 opaque evidence를 만들며, monotonic generation/time anchor는
rollback을 거부하기 위한 내부 상태일 뿐 시장 activation이나 주문 승인이 아니다. 공개 상태에는
통화 pair와 evidence digest만 보이고 실제 FX evidence는 engine package 밖으로 나오지 않는다.

### KR/US 5차원 위험 정책·현재 사용량 — 읽기 전용 계약

전략 lane이 봉인된 첫 leg 결과를 만든 시장만 5차원 위험 권한을 읽는다. KR/US는 같은 웨이브에서
각각 `risk-bucket-policy-KR.json`, `risk-bucket-policy-US.json`을 소비하며 한쪽 실패가 peer read를
취소하지 않는다. 두 파일은 service UID 소유 regular file, exact mode `0400`, non-symlink여야 한다.

신뢰 핀은 다음 네 값이다.

- `TOSSOS_RISK_BUCKET_KR_MANIFEST_SHA256`
- `TOSSOS_RISK_BUCKET_US_MANIFEST_SHA256`
- `TOSSOS_RISK_BUCKET_POLICY_KEY_ID`
- `TOSSOS_RISK_BUCKET_POLICY_PUBLIC_KEY_BASE64`

서명 본문은 exact account/market/base·quote currency, 유효기간, 사람 approver, 수수료 정책,
SHORT/MEDIUM·market 한도, lane/version→server risk ID/version 매핑, symbol→sector 및 두 한도를
묶는다. TossOS에는 이 파일의 writer나 signer가 없다. 한도 완화·generation 교체·키 교체는 별도
사람 승인 절차에서 새 파일과 digest pin을 배포해야 한다.

현재 사용량은 기존 `journal.db`를 `mode=ro`, `query_only(true)`로 열고 schema v26에서 같은
dimension/value의 모든 historical policy reservation을 읽어 exact `filled + HELD`로 합산한다.
malformed amount, broken policy/snapshot join, `RISK_OVERAGE`, `UNKNOWN_ACTUAL_RISK` 또는 scope latch는
해당 시장 신규 entry만 fail-closed한다. stop, emergency exit, reconciliation과 fill detection은 이
read를 기다리지 않는다. 정책 파일과 journal이 모두 유효해도 이는 q_final 계산 입력일 뿐 worker
activation이나 LIVE 주문 승인으로 승격되지 않는다.

### KR/US 4-가족 활성화 — 사람이 만들고 digest로 핀한다

네 전략군 lane이 조정자 앞에서 판정 주체가 되려면 그 시장에 검증된 4-가족 활성화
매니페스트가 있어야 한다. 없으면 기존 시장 단위 경로가 그대로 돌고 여덟 lane은 전부
OFF다 — **오늘 생산의 상태가 그것이다.**

각 시장은 config 디렉터리의 `strategy-family-activation-KR.json`,
`strategy-family-activation-US.json`을 소비한다. 두 파일은 service UID 소유 regular
file, exact mode `0400`, non-symlink여야 한다.

신뢰 핀은 시장마다 **하나**다.

- `TOSSOS_STRATEGY_FAMILY_ACTIVATION_KR_MANIFEST_SHA256`
- `TOSSOS_STRATEGY_FAMILY_ACTIVATION_US_MANIFEST_SHA256`

**이 매니페스트에는 서명이 없다 [a112 결정 61].** 위 위험 정책 매니페스트가 ed25519
서명과 digest pin을 함께 쓰는 것과 다르다. 이유는 개인키가 배포 호스트 밖에 있을 때만
서명이 pin보다 더 사는 것이 있는데 이 배포는 그렇지 않기 때문이고, 그래서 같은 저장소의
후보 임계값 활성화(`<PREFIX>_<MARKET>_ACTIVATION_SHA256`)와 같은 모양을 쓴다. 신뢰
앵커는 위 env pin 하나이며, TossOS에는 이 파일의 writer가 없다.

서명이 없어도 **손으로 쓸 수는 없다.** 런타임은 파일 바이트가 자기 정규 직렬화와 한
바이트도 다르지 않기를 요구한다(필드 순서·무들여쓰기·끝 개행 없음). 그래서 바이트는
도구가 만든다.

```bash
go run ./tools/a112-family-activation \
  -market KR -generation <이전보다 큰 수> \
  -route-manifest-digest   "$TOSSOS_STRATEGY_LANE_KR_MANIFEST_SHA256" \
  -calibration-digest      "<경로 권한 파일의 calibration_digest>" \
  -calendar-version        "<공식 달력 버전>" \
  -risk-policy-digest      "$TOSSOS_RISK_BUCKET_KR_MANIFEST_SHA256" \
  -build-digest            "<엔진이 보고하는 BuildDigest>" \
  -protection-ready-min-generation <승인하는 보호 자세 하한> \
  -actor "<승인자>" \
  -approved-at 2026-09-04T00:00:00Z \
  -issued-at   2026-09-04T00:30:00Z \
  -expires-at  2026-09-04T12:30:00Z \
  -on CONTINUATION,REVERSAL,WEEKLY_VALUE,BREAKOUT_RETEST \
  -out ~/.config/tossctl/strategy-family-activation-KR.json.new
```

도구는 **service UID로** 돌린다. 런타임은 파일 소유자를 자기 euid와 대조하므로, 다른
사용자로 만든 파일은 배포 시각에 거절된다.

도구는 파일을 `0400`으로 쓰고 마지막 줄에 `TOSSOS_..._MANIFEST_SHA256=sha256:…`을 낸다.
**그 줄을 배포 env에 그대로 넣어야 한다** — 넣지 않으면 파일이 있어도 아무것도 켜지지
않는다(핀이 없으면 fail-closed).

읽는 값 다섯의 출처. 다섯 중 하나라도 배포된 실제 값과 다르면 거절이고, 거절은 전부
"승격 없음"이다. 그 거절은 오늘 "매니페스트를 배포하지 않았다"와 같은 오류로 보이므로
(구별은 태스크 8.8.4가 가져간다) 값은 배포 시각이 아니라 **여기서** 맞춰야 한다.

| 값 | 어디서 읽나 |
|---|---|
| `route_manifest_digest` | 배포 env의 `TOSSOS_STRATEGY_LANE_<MARKET>_MANIFEST_SHA256` (엔진이 경로 권한을 핀하는 그 값) |
| `calibration_digest` | 그 시장 경로 권한 파일 `strategy-lane-authority-<MARKET>.json`의 `calibration_digest` 필드 — projection에는 나오지 않으므로 파일에서 읽는다 |
| `calendar_version` | 엔진이 쓰는 공식 달력의 `version` |
| `risk_policy_digest` | 배포 env의 `TOSSOS_RISK_BUCKET_<MARKET>_MANIFEST_SHA256` (위 절) |
| `build_digest` | 엔진 projection의 `BuildDigest` — REST·SSE·콘솔·private Unix transport가 모두 낸다 (태스크 5.0) |

**재발급은 덮어쓰기가 아니다.** 수명 상한이 24시간이므로 재발급은 매일 있는 일인데,
파일이 `0400`이라 도구는 같은 경로에 두 번 쓸 수 없고 애초에 시도하지도 않는다
(`O_EXCL`, "이미 있으면 덮어쓰지 않는다"로 실패한다). 살아 있는 매니페스트를 읽는
중에 바꾸지 않기 위해서다. 순서는 이렇다.

1. 위 명령으로 `<경로>.new`를 만들고 도구가 낸 digest 줄을 받는다.
2. 배포 env의 핀을 그 새 digest로 바꾼다.
3. 옛 파일을 치우고 `<경로>.new`를 제 이름으로 옮긴다.
4. engine container를 재시작한다 — env 핀은 프로세스 시작 시에 읽는다.

2와 3 사이에는 파일과 핀이 어긋나 그 시장이 OFF다. 그것이 안전한 방향이고, 순서를
뒤집으면(파일 먼저) 옛 핀이 새 파일을 가리키지 못해 마찬가지로 OFF다 — 어느 쪽이든
fail-closed이지 승격이 아니다. **engine lock을 잡는 작업이므로 미국 정규장
마감 뒤이고 KR 첫 세션(NXT 프리마켓 08:00) 개장 전인 창 — 연중 KST
06:00~08:00 — 에서 한다.** 미국 정규장은 06:00(서머타임에는 05:00)에 닫고,
KR NXT 프리마켓은 08:00 에 연다(KR 정규장은 09:00). 미국 정규장 밖 세션(토스
US 데이 · 프리 · 애프터 — 이 창에서는 애프터마켓, 실측 서머타임 05:00~08:50
KST, a112 `receipt-2026-08-16-run4.json`)이 열려 있는 동안 열린 US 포지션이
있으면, 엔진이 그 세션에서 US 손절을 내는지 미측정이므로 그 위험을 알리고
사람이 승인한다. 휴장일이라도 창을 넓힐 수 있는 것은 그날 두 시장의
**모든 세션**(토스 US 데이 · 프리 · 정규 · 애프터, KR NXT · 정규)이 닫힌
구간뿐이다 — 그날 두 시장 달력으로 사람이 확정한다.

`protection_ready_min_generation`은 등식이 아니라 **하한**이다(0 금지). ProtectionReady는
살아 있는 상태라 등식으로 결속하면 어떤 정상 입력으로도 참이 될 수 없다. 이 하한만은
제안 수집 단계가 아니라 **주문 경로**가 결속한다 — 승인한 것보다 오래된 보호 자세에서는
주문이 나가지 않는다.

수명 상한은 24시간이고 `-on`을 비우면 넷 다 OFF다(사람이 만들어 전부 끈 것과 매니페스트가
아예 없는 것은 다른 상태다). partial 3-of-4, 미지의 lane, 중복 서술자, legacy 3-family
승인은 전부 거절이며 해당 시장을 OFF로 유지한다.

**핀이 있는 시장에서 활성화를 쓸 수 없으면 그 시장의 전략 신규 진입이 닫힌다** (태스크
8.7.2). 파일이 없거나, 핀과 바이트가 다르거나, 만료됐거나, 폐기(`-revoked`)됐거나, 결속이
어긋나면 네 가족이 전부 OFF로 되돌아가고 관문이 그 시장의 범위를 모두 멈춰
`FAMILY_GATE_CLOSED`로 닫는다. 기존 시장 단위 경로로 **돌아가지 않는다** — 돌아가면 사람이
매니페스트에서 끈 가족이 만료·폐기되는 순간 되살아난다. 손절·청산·대사·체결 감지는 이
판정과 무관하게 그대로 돈다(닫히는 것은 신규 진입뿐이다). 위 재발급 2와 3 사이의 "OFF"와
24시간 수명 만료가 모두 이 상태다. 다만 **오늘 그 이유는 운영자에게 보이지 않는다** — 로더는
만료·폐기·어긋남을 별도 오류로 구별하지만 스냅샷은 `FAMILY_GATE_CLOSED`/`DORMANT`만 싣는다
(이유의 구별은 태스크 8.8.4).

**핀을 env에서 빼고 재시작하면 4-가족 런타임이 배포되지 않은 상태가 된다.** 그 시장은 기존
시장 단위 경로로 돌아가고, 그 경로의 승인(경로·제안 매니페스트 등)이 살아 있으면 **거래가
계속된다**. 즉 핀 빼기는 "4-가족 런타임 끄기"이지 "그 시장의 진입 멈추기"가 아니다. 앞 판본의
이 절은 핀 빼기를 "급히 끄는 정석 — 아무것도 켜지지 않는다"로 적었는데, 그것은 8.7.2 이전에도
거짓이었다(관문이 서지 않는 것은 그때도 같았다). 그 시장의 진입을 멈추려면 핀은 그대로 두고
`-revoked` 매니페스트를 배포하거나(위 재발급 절차, 핀도 새 바이트로), 기존 경로 쪽 토글·
automation을 쓴다.

**세대 래칫은 없다.** 운영자가 옛 세대의 매니페스트로 핀을 바꾸고 재시작하면 그 옛 세대가
수명 안에서는 받아들여진다. 프로세스 안에서는 핀이 바이트를 고정하므로 세대가 바뀔 수 없고,
재시작을 넘는 래칫은 원장 기록이 필요해 이 태스크 밖이다(선례: 레인 잠금의 엄격 증가 세대,
태스크 5.3.3).

`actor`는 자유 문자열이고 도구도 런타임도 검사하지 않는다. 서명을 뺀 뒤로 "누가 이
활성화를 승인했는가"는 이 필드가 아니라 **핀을 넣은 배포 이력**이 답한다 —
매니페스트 바이트 자체는 승인자를 증명하지 않는다 [a112 결정 61].

### KR/US SHADOW 관측 — 사람이 만들고 digest로 핀한다(노출을 열지 않는다)

SHADOW는 **OFF 레인의 읽기 전용 반사실**이다: "이 레인이 켜져 있었다면 이번 물결에 봉투를
냈을까"를 투영(`lanes[].runtime = SHADOW`, `lanes[].shadowOutcome`)에만 보인다
[a112 7.3.1 · 결정 63 v3]. desired/effective·활성화·조정·dispatch·원장은 바꾸지 않는다 —
**SHADOW 매니페스트로 주문이 나가는 길은 없다.** 핀이 없는 오늘은 여덟 레인 전부
`runtime = UNOBSERVED`, `shadowOutcome = null`이다.

각 시장은 config 디렉터리의 `strategy-family-shadow-KR.json`,
`strategy-family-shadow-US.json`을 소비한다(service UID 소유 regular file, exact mode
`0400`, non-symlink). 신뢰 핀은 시장마다 하나다.

- `TOSSOS_STRATEGY_FAMILY_SHADOW_KR_MANIFEST_SHA256`
- `TOSSOS_STRATEGY_FAMILY_SHADOW_US_MANIFEST_SHA256`

바이트는 도구가 만든다(정규 직렬화 등식 — 손으로 쓴 JSON은 거절된다).

```bash
go run ./tools/a112-family-shadow \
  -market KR -generation <이전보다 큰 수 — 권장> \
  -route-manifest-digest   "$TOSSOS_STRATEGY_LANE_KR_MANIFEST_SHA256" \
  -calibration-digest      "<경로 권한 파일의 calibration_digest>" \
  -calendar-version        "<공식 달력 버전>" \
  -risk-policy-digest      "$TOSSOS_RISK_BUCKET_KR_MANIFEST_SHA256" \
  -build-digest            "<엔진이 보고하는 BuildDigest>" \
  -actor "<승인자>" \
  -approved-at 2026-10-05T00:00:00Z \
  -issued-at   2026-10-05T00:30:00Z \
  -expires-at  2026-10-05T23:00:00Z \
  -shadow CONTINUATION,REVERSAL \
  -out ~/.config/tossctl/strategy-family-shadow-KR.json.new
```

결속 다섯(경로 매니페스트·보정·달력·위험 정책·빌드)의 출처는 위 활성화 절의 표와 같다.
ProtectionReady 하한은 없다(노출이 없으므로). 수명 상한 24시간, 재발급은 위 활성화 절과 같은
`.new` → 핀 교체 → 이름 바꾸기 → 재시작 순서다. `-shadow`를 비우면 넷 다 OFF다.
세대(`-generation`)를 올리는 것은 **권장**이다 — 적재기는 0만 거절하고 단조 증가는 강제하지 않는다
(신뢰 앵커는 세대가 아니라 핀이다).

언제 SHADOW로 보이나(엔진이 지키는 규칙):

- 그 물결의 활성화가 그 레인을 **OFF/OFF**로 둘 때만이다. 활성화가 켠 레인은 SHADOW가 아니다.
- 관측은 **그 물결의 것만** 쓴다. 다음 물결이 오면 새 shadow 결과가 게시되기 전까지 잠깐
  `UNOBSERVED`로 보인다 — 의도된 간극이다(이전 물결을 보여 주면 철회가 늦게 반영된다).
- 매니페스트 만료 시각이 지나거나, 관측 나이가 74초(=2×(폴 5초+주기 한도 30초+shadow 단계
  마감 2초))를 넘으면 새 물결이 없어도 `UNOBSERVED`로 돌아간다.
- 그 시장의 주기가 실패하면(오류·panic·주기 한도 경과) 그 시장의 SHADOW는 즉시 지워진다.
  supervisor가 그 시장의 평가를 abandon으로 기록한 뒤에는 프로세스가 사는 동안 SHADOW를
  보이지 않는다.
- 재시작은 SHADOW를 되살리지 않는다 — 첫 물결 전에는 여덟 레인 전부 `UNOBSERVED`이고,
  유효한 핀이 있으면 첫 물결에서 매니페스트를 다시 읽는다.

**끄기:** 핀을 env에서 빼고 재시작하면 SHADOW가 사라진다. 이것은 진입·주문과 무관하다
(SHADOW는 애초에 진입을 열지 않는다). `-revoked` 매니페스트로 끄려면 위 재발급 절차대로 **핀도 새
바이트로 바꾸고 재시작**해야 한다 — 핀은 프로세스가 사는 동안 고정이고 폐기는 핀 대조 뒤에 읽으므로,
핀 빼기보다 빠르지 않다. 재시작 없이 끄려면 매니페스트 파일을 치운다: 다음 물결부터 적재가 실패해
관측이 비고 `UNOBSERVED`로 돌아간다(핀은 남아 있으므로 정리는 다음 재시작 때 핀을 빼서 한다).

### 교체·회수·복구

- TLS 인증서는 같은 public host SAN을 유지해 교체하고 container를 재생성한다.
- broker session secret은 host에서 `tossctl auth login`으로 사람이 갱신한 뒤
  container를 재생성한다. container 안에서 QR 인증을 자동화하지 않는다.
- container에서는 콘솔의 self-update를 운영 절차로 사용하지 않는다.
  `tossos:local` 같은 tag는 개발 build에만 사용하며 deployment identity로 기록하지 않는다.
- release 교체는 아래 dormant preflight가 만든 exact digest plan을 사람이 별도로 승인한 뒤에만
  수행한다. 이 저장소의 guard는 계획 값만 만들며 Docker 명령을 실행하지 않는다.
- rollback도 automation gate를 켜거나 engine을 시작하지 않으며, mutable 이전 tag나 blanket
  Compose down/up을 사용하지 않는다.

### 롤백 대상은 태그가 없으면 사라진다

digest pin은 **그 digest의 이미지가 아직 있을 때만** 롤백 계획이다. `docker compose build`는
`tossos:local` 태그를 새 이미지로 옮기고 직전 이미지는 태그를 잃는다.

2026-08-12에 그 결과를 실제로 확인했다. 하루 사이 배포한 이미지 두 개(`86c6e4d2`
2026-08-11 23:00, `e3cc6244` 2026-08-12 08:19)가 **둘 다 남아 있지 않았고**, 롤백 파일이
가리키던 `56f478e3`은 살아 있었지만 **schema 29**였다. 저널은 그사이 30으로 전진했으므로
그 핀으로 되돌리면 29 바이너리가 30 저널을 `ErrSchemaTooNew`로 거부해 **콘솔은 healthy인데
엔진만 죽는다** — 2026-08-05에 3분 51초 동안 실제로 겪은 형태다. 즉 롤백 파일이 롤백
대상이 아니라 **함정**이 되어 있었다.

2026-08-13 11:03에 **또 빠졌다.** 위 절이 그 재발을 막으려고 2026-08-12 09:03에 쓰였는데
26시간 뒤에 같은 결과가 났다. 원인은 잊어버림이 아니라 구조였다 — 사람이 실행하는 두
명령(`build` → `up -d`) 사이에 **실행되지 않는 한 줄**이 끼어 있었고, 그 자리의 단계는
빠진다. 문서를 한 번 더 쓰는 것은 이미 결과가 나온 처방이다.

그래서 build와 tag는 **한 명령**이다. 사이에 기억할 단계가 없다.

```bash
make image CHANGE=<change-id>
# → 빌드 전: 지금 tossos:local 인 이미지가 이 빌드에 이름을 잃는지 먼저 본다.
#            잃는다면 거부한다 — 그 이미지에 이름을 준 뒤 다시 실행한다.
# → 빌드 후: 새 이미지에 tossos:<change>-<commit> 을 박는다.
docker image inspect tossos:local --format '{{.Id}}'
# release override의 두 service를 tossos@sha256:<그 id>로 적는다
```

`docker compose build`를 손으로 치면 이 두 보호가 다 빠진다. 교체 경로에서는 쓰지 않는다.

롤백 핀을 갱신할 때는 **그 이미지의 schema가 현재 저널을 읽을 수 있는지** 함께 적는다.
schema가 낮은 핀은 롤백이 아니라 저널 복구 절차의 시작점이다. 마이그레이션이 있었다면
롤백은 이미지만 되돌리는 것이 아니라 **`schema_meta.pre_migration_backup_path`가 가리키는
백업을 복원한 뒤** 그 이미지를 띄우는 것이다.

### Dormant digest-pinned deployment preflight

이 절차는 activation과 분리된 read-only 증거 수집이다. 현재 구현인 `internal/deployguard`는
plain evidence를 검증하고 다음 한 단계의 action **값**만 반환한다. Docker/process 실행기,
engine control, config/journal/protection writer와 broker capability를 갖지 않는다. 따라서 이
preflight를 통과해도 실제 교체 승인이나 시장 activation 권한은 생기지 않는다.

첫 service를 건드리기 전에 한 preimage에 아래 항목을 모두 동결한다.

- service별 current/target image는 `sha256:<64 lowercase hex>` exact digest여야 한다. 실제
  release override의 `image`도 `registry/repository@sha256:<64 lowercase hex>` 형식이어야 하며
  `tossos:local`, `:latest`, 버전 tag만 있는 값은 거부한다.
- `docker compose config`로 render한 결과의 SHA-256, config, activation, KR/US lane,
  autostart, automation, LIVE approval, protection과 journal read snapshot의 SHA-256을 각각
  기록한다. 시크릿 **값**은 해시 입력이나 preimage에 넣지 않고 environment key set만 정렬해
  기록한다.
- service별 environment key set, bind/volume source·target·`ro|rw` mode와 filesystem/volume
  identity digest를 기록한다. config/data/journal volume을 새로 만들거나 바꿔 끼우지 않는다.
- current data/journal schema version, target image readable/writable range, 예상 post-replace
  version, rollback image readable/writable range를 기록한다. target이 current를 읽지 못하거나
  post version을 쓰지 못하거나 rollback image가 post version을 읽고 쓴다는 증거가 없으면
  첫 replace action은 0개다.
- console/API/인증 Unix projection을 포함한 service별 baseline health evidence digest와 UTC
  관측 시각을 기록한다. baseline은 healthy이고 preimage capture 5분 이내여야 한다. KR과 US는
  lane/activation/entry `OFF`, autostart/automation `OFF`, LIVE `UNAPPROVED`, first refusal
  `NOT_CONFIGURED`여야 한다.

증거 수집에 사용할 수 있는 read-only 명령 예시는 다음과 같다. 출력에는 host 경로와 환경
구성이 포함될 수 있으므로 repository 밖의 `0700` 운영 디렉터리에 저장하고 커밋하지 않는다.

```bash
docker compose config --format json
docker compose images --format json
docker image inspect --format '{{json .RepoDigests}}' <current-or-target-image>
sha256sum <rendered-compose> <sanitized-config-snapshot> <activation-snapshot> <protection-snapshot>
```

`docker compose build`, `pull`, `up`, `stop`, `down`은 read-only preflight가 아니므로 위 단계에
포함하지 않는다. 현재 `compose.yaml`의 `tossos:local`은 개발 기본값이고 immutable release
preflight가 의도적으로 거부한다.

교체 순서는 release-pinned `httpapi` → `tossos`이고 한 번에 service 하나만 처리한다. 각
replace, compatibility read와 rollback health bound는 양수이며 최대 5분이다. 한 단계가 exact
running image digest, schema, health evidence, config/activation/lane/autostart/automation/LIVE/
protection/journal digest, environment keys와 mounts를 모두 재증명해야 다음 service action이
나온다. action에는 UTC issued-at과 `issued-at + timeout`인 deadline이 함께 봉인된다. 관측은
그 시간창 안에 있어야 하고 trusted receipt time이 deadline을 지난 경우 typed timeout 결과가
아니면 거부한다. 값 하나라도 drift하면 healthy로 판정하지 않는다.

각 관측의 evidence digest는 임의 식별자가 아니다. action ID/kind/window, service, exact running
image, replace outcome/timeout, health와 observed-at, schema, 보존 state digest 전체, environment
keys와 mount identity의 canonical encoding을 SHA-256으로 다시 계산해 일치해야 한다. 다른 action
증거를 재사용하거나 digest 계산 뒤 필드를 바꾼 결과는 상태 머신을 전진시키지 않는다.
Recovery의 entry 값도 가드가 의도한 `OFF`가 아니라 관측 사실이다. KR/US entry가 모두 완전하고
같을 때만 그 `ON|OFF`를 기록하며, 시장 또는 보존 증거가 누락되거나 서로 다르면 `UNKNOWN`을
기록한다. 가드는 recovery를 만들기 위해 entry를 변경하지 않는다.

Replace 결과는 `NOT_APPLIED`와 `APPLIED`를 구분한다. `APPLIED` 뒤 health/schema/state 검사가
실패하면 현재 service를 포함해 실제 교체된 subset 전체를 역순으로 compatibility-read한 뒤
exact current image digest로 rollback한다. `NOT_APPLIED`면 그 service는 subset에 넣지 않는다.
아직 교체하지 않은 service에는 action이 나오지 않는다.

각 rollback 직전 실제 running image digest와 current schema를 다시 읽는다. rollback image가
그 schema를 읽고 쓸 수 없으면 해당 service에는 destructive rollback action을 내지 않고 새
image를 유지한다. 결과는 typed `ROLLBACK_INCOMPATIBLE`, entry effective `OFF`, retained exact
target digest로 기록한다. 여기서 `OFF`는 가드가 만든 값이 아니라 완전한 보존 증거에서 관측되고
preimage와 일치한 값이다. 이후 나머지 이전 subset만 계속 역순 검토한다. compatibility read가
unhealthy, timeout 또는 보존 증거 불일치이면 그 관측은 schema authority가 아니므로
`ROLLBACK_COMPATIBILITY_FAILED`로 남기고 해당 service의 destructive rollback action을 내지
않는다. rollback 자체가 timeout이면 `ROLLBACK_FAILED` recovery로 중단한다. 어떤 recovery도 autostart,
automation, lane, LIVE approval, protection, journal 또는 volume을 수정해 OFF를 만드는 방식이
아니다. preimage의 기존 OFF/미승인 상태를 그대로 보존하고 증명하는 것이다.

인터넷 router port-forward, `0.0.0.0:37085` host publish, public cloud security
group 개방은 이 명세 밖이며 금지한다. 다중 사용자가 필요하면 trusted-network
범위를 넓히지 말고 IdP/RBAC를 별도 설계한다.

## 편입 전용 보호선 정책 (`engine.adoption.floor_only_exit`, a208)

기본 꺼짐. 켜면 그 뒤의 **새 자동 편입**(`enabled` 경유와 `include_symbols` 지정 경유 둘 다)은 **설정된 공통 정책의 보호선 표를 그대로**
쓰고 부분익절만 하지 않는 사본으로 관리된다(사용자 결정 2026-11-28 「F3 2」). 보호선은 공통 정책보다 느슨해지지 않는다.
손절은 지금처럼 편입 관측가 × (1 − `default_stop_pct`)이고 편입 직후 유예는 없다.

| 공통 정책 | 켰을 때 새 편입 | 보호선 |
|---|---|---|
| HYBRID_50 | `COMMON_LADDER_HYBRID_50_ADOPTED_FLOOR_ONLY`(부분익절 0) | HYBRID_50 과 같음 — +1.8% → 본전, +3.0% → +1.2%, +4.8% → +2.5%, +6.5% → +3.8% 와 고점 −6.5% 추적 |
| RUNNER | `COMMON_LADDER_RUNNER`(기존 편입 RUNNER 사본 — 원래 부분익절 0) | RUNNER 와 같음 |
| BALANCED · 없음(RATCHET) | **토글 무시** — 꺼져 있을 때와 같음(부분익절 그대로) | 공통 정책 그대로 |

- **켜는 법(사람이 직접, §0.7)**: `config.json` 의 `engine.adoption` 블록에 `"floor_only_exit": true` 를 적고 엔진을 다시 시작한다.
  콘솔 설정 화면에는 이 칸이 없다 — 콘솔 저장은 파일의 값을 **이월만** 한다(끄지도 켜지도 않는다).
- **확인**: 기동 audit 에 `engine.adoption.floor_only_exit` 행이 값이 바뀐 기동마다 한 줄 남는다(같은 값 재기동은 행 없음). 값은 `true` ·
  `false` · `ignored` — `ignored` 는 켰지만 공통 정책에 사본이 없어 무시됐다는 뜻이고 detail 에 사유가 있다. 사본이 적용된 편입의 알림 본문은
  「보호선 승격과 손절만 적용되고 중간 익절은 하지 않는다」를 말하고 `exit_policy_id` 가 위 표의 사본 ID 다.
- **공통 정책을 바꾸면 토글 효력도 바뀐다.** 파일에 `floor_only_exit: true` 가 남아 있는 채 공통 정책을 BALANCED → HYBRID_50(또는 RUNNER)으로
  바꾸면, 토글을 다시 켜지 않아도 그 뒤 새 편입부터 사본이 적용된다(기동 audit 값 `ignored` → `true` 한 행). 반대 방향은 `true` → `ignored`.
- **이미 편입된 포지션은 바뀌지 않는다.** 정책은 편입 기록에 스냅숏된다(`COMMON_LADDER_HYBRID_50` 으로 편입된 포지션은 계속 부분익절을 받는다).
  끄는 것도 이후 편입에만 영향이 있다. 운영자 재편입(READOPT)은 이 토글을 따르지 않는다.
- **롤백 — 순서 제약 있음.** 사본 ID(`COMMON_LADDER_HYBRID_50_ADOPTED_FLOOR_ONLY`)를 모르는 옛 이미지(a208 이전)는 그 포지션의 판정을
  **손절까지 포함해** 거부한다(거부 알림만 남음). 롤백 전에 엔진 journal 을 읽기 전용으로 조회해 이 정책 ID 의 열린 exit state(`completed=0`)가
  0 인지 확인하고, 0 이 아니면 그 이미지로 롤백하지 않는다. a208 을 올린 뒤에는 롤백 핀을 a208 포함 이미지로 올린다.
  공통 정책이 RUNNER 일 때의 편입은 옛 이미지도 안다(제약 없음). 또 옛 이미지의 콘솔 저장은 이 키를 지운다 — 다시 올린 뒤 설정 파일의 키와
  기동 audit 행을 확인한다.

## 체결 감지가 멈췄을 때

> a094 D−8.3. 엔진은 **매도를 취소한 뒤 그 주문의 종결 체결 기록이 원장에 올 때까지** 그 포지션의 손절을 내지 않는다 —
> 취소 전에 얼마나 체결됐는지 모르는 채 손절을 내면 초과 매도가 될 수 있기 때문이다. 종결 기록은 체결 감지(`filldetect`
> 루프)만 쓴다. 그래서 체결 감지가 멈추면 그 손절은 **시간이 지나도 풀리지 않는다**(설계상 의도 — 불확실성 아래의 보류).
> 사람이 할 일은 원장을 고치는 것이 아니라 **체결 감지를 되살리는 것**이다.

### 이 절차로 오게 되는 알림

- `exit.liquidation_delayed` critical 중 본문에 「취소된 매도의 종결을 기다리는 중 — 체결 감지 상태를 확인하고 멈췄다면 …」 이
  있는 것(지연 경보 · 연속 청소 실패 경보).
- `exit.liquidation_delayed` critical 중 key 가 `…|cancel:<attempt>` 인 것 — 「취소된 매도의 종결 증거를 기다리는 중」. 이것은
  **감지가 건강해도** 난다(브로커 기록이 종결을 증명하지 못하는 경우 — 아래 「감지는 건강한데」).
- `engine.loop_degraded` critical(루프 `filldetect`) — 체결 감지 주기가 연속 실패 중이다. 이때 운영 모드가 진입 차단으로
  강화되고(`FILL_DETECTION_CYCLE_FAILURE`) 신규 진입은 막히지만 **청산 경로는 열려 있다**.

### ① 확인

1. 엔진 로그에서 체결 감지 주기의 최근 오류와 연속 실패 수를 본다(`Detector.Health().Outage.Consecutive` 가 채우는 값 —
   `engine.loop_degraded` 알림 본문에 같은 수가 있다).
2. 알림이 가리키는 주문 번호(`order_id`)와 취소 attempt(`attempt_id`)를 적어 둔다.
3. 브로커 앱에서 그 주문의 상태를 **읽기만** 한다(취소·체결 여부 확인용 — 이 확인은 원장에 쓰는 근거가 아니다).

### ② 흔한 원인과 조치

| 원인 | 모습 | 조치 |
|---|---|---|
| 인증 | 401 뒤 토큰 재발급 실패가 반복 | 자격증명 파일 · 토큰 캐시 · 같은 키를 쓰는 다른 프로세스(토큰 경합)를 점검 |
| 네트워크 | 전송 오류 · 시한 초과가 반복 | 호스트 네트워크 · VPN · 방화벽 점검 |
| 브로커 응답 해석 실패 | 한 주문의 응답을 해석하지 못함 | **한 주문의 해석 실패가 주기 전체를 멈춘다**(수집은 전부/전무). 오류 줄의 주문 번호와 응답 모양을 기록해 개발에 넘긴다 |

### ③ 수리 뒤 확인

1. 체결 감지 연속 실패 수가 0 으로 돌아왔는지(다음 주기 성공).
2. 보류 중이던 포지션의 취소된 매도에 종결 체결 기록이 생겼는지 — 생기면 그 주문의 발의는 체결 적용이 끝내거나 다음 관측의
   청소가 푼다.
3. 다음 관측에서 손절이 제출됐는지(`order.confirmed` 로그 또는 브로커 앱).

### ④ 하지 말 것

- **원장에 체결 · 종결을 손으로 쓰지 않는다.** 체결 스냅숏은 포지션 투영을 움직이는 적용 경로다 — 사람이 지은 수량은 포지션과
  손익을 틀어지게 한다(a094 D−7.2 철회 사유).
- **엔진을 멈추지 않는다.** 엔진 정지는 모든 포지션의 손절 정지다.
- 운영 모드 · 게이트 토글을 이 절차의 수단으로 바꾸지 않는다(사람 승인 대상이며 체결 감지를 되살리지 않는다).

### 감지는 건강한데 종결 증거가 오지 않을 때

체결 감지 주기가 성공하는데도 그 주문이 계속 미체결(OPEN)로 읽히거나, 체결 · 취소 증거 없는 종결로 읽혀 거절되면(원장의
UNKNOWN_BROKER_STATE, 그 종목의 신규 진입 차단) 손절은 계속 보류된다. 이 상태의 **손 해소 명령은 아직 없다**(a094 D−9.4 —
이름 붙인 후속 change 후보). 브로커 앱에서 그 주문을 확인하고 개발 · 운영 책임자에게 에스컬레이션한다. 그동안 필요하면 사람이
브로커 앱에서 직접 매도하는 것이 유일한 즉시 수단이다(이후 대사가 그 차이를 다룬다).

## 세션 중 IN_DOUBT 해소와 park (a193)

> 엔진이 도는 동안 발주 하나가 결과 불명(IN_DOUBT — 전송 뒤 5xx·응답 유실 등)이 되면, 보조 실행자 `in-doubt-settle` 이 5초 스윕마다
> 그것을 찾아 브로커 목록 조회로 해소한다(주문을 다시 내지 않는다). 그 attempt 가 남아 있는 동안 **그 종목의 모든 새 주문(손절 포함)은
> 거절된다.** 예전에는 이 해소가 다음 엔진 재시작에서야 돌았다(운영 이력 6회, 11.9~46.3시간).

### 오는 알림 (전부 critical, 같은 사실은 한 번)

| key | 뜻 | 할 일 |
|---|---|---|
| `order.in_doubt\|attempt:<id>` | IN_DOUBT 를 처음 봤다 — 해소 시작 | 보통 1분 안에 아래 결과가 이어진다. 기다린다 |
| `order.unresolved_in_doubt\|<position>\|attempt:<id>` (exit 발의) 또는 `order.unresolved_in_doubt\|attempt:<id>` (그 밖의 발주) | 판정 불능 — park 됐다 | 아래 「park 뒤」 |
| `order.in_doubt\|stale:<id>` | 10분 넘게 해소되지 않았다 | 엔진 로그의 `in-doubt-settle` 줄(`order.in_doubt` 이벤트, `attempt_id`)에서 해소 오류를 본다 |
| `order.in_doubt\|ledger-unreadable:<id>` | 원장의 미종결 목록을 10분째 못 읽는다 | 원장 파일·디스크·잠금을 점검한다 |
| `order.in_doubt\|settler-stopped:<id>` | 해소 실행자가 멈췄다(손절 루프는 계속) | 엔진 로그 확인 — 새 IN_DOUBT 는 재시작 전까지 해소되지 않는다 |

### park 뒤

1. **손절 매도의 부재는 지금 증명할 수 없다**(손절 주문은 제출 전 계좌 기준선을 싣지 않는다) — 그래서 손절 attempt 의 결과는 대개 park 이고,
   그 포지션의 손절은 해동할 때까지 **동결**된다.
2. 브로커 앱에서 그 시각 그 종목의 주문을 **읽기만** 해 확인한 뒤 `tossctl engine attempt-resolve`(mutating, 승인 참조·note 필요)로 닫는다.
   비수용으로 닫으면 같은 명령이 발의를 풀고 다음 관측이 손절을 다시 낸다.
3. 세션 중 park 는 진입 게이트에 판정 불능 래치를 걸어 **계정 전체의 신규 진입을 엔진 프로세스가 끝날 때까지** 막는다. 해동 명령은 원장만
   바꾸므로 이 래치는 그대로다(청산은 막지 않는다). 래치를 풀려면 엔진 재시작이 필요하다 — 재시작은 손절 공백이므로 정본 창(「KR/US 4-가족 활성화」 절의 「2와 3 사이에는…」 문단)에서만.
4. **하지 말 것**: 원장을 손으로 고치지 않는다. 같은 종목에 사람이 새 주문을 내기 전에 park 된 주문의 실재를 먼저 확인한다(두 번째 매도 위험).

## 닫힌 포지션 판정 증거 정비 — `tossctl engine exit-evidence-compact` (a206 · a211)

> 닫힌(CLOSED · exit 완료) 포지션의 exit_events 판정 증거 20 열을 비우고 VACUUM 하는 사람 전용 `mutating: true` 명령이다. 원장 행을
> 고치므로 에이전트가 스스로 실행하지 않는다. a211 이 대상 술어를 좁혔다: intent 의 attempt 가 **모두 해소**(CONFIRMED · NOT_DISPATCHED ·
> FAILED_CONFIRMED)이고 주문 번호가 없을 때, 또는 intent 행 자체가 없을 때만 비운다 — UNRESOLVED_IN_DOUBT 처럼 나중에 확정될 수 있는
> attempt 의 행은 남는다. **a211 착지 전 바이너리로는 실행하지 않는다**(a206 술어는 그 행까지 비웠다).

1. **바이너리.** a211 착지 커밋 이후의 main 을 **primary checkout 에서** 빌드한다(연결 worktree 빌드는 `vcs.revision` 스탬프가 빠진다).
   ```bash
   cd <primary checkout>            # git worktree list 의 첫 줄
   git status --short               # 비어 있어야 함
   go build -o <출력 경로>/tossctl ./cmd/tossctl
   go version -m <출력 경로>/tossctl | grep -E 'vcs\.(revision|modified)'
   git merge-base --is-ancestor 62a76889fe5473650a105f413a63897f52110397 <vcs.revision 값> && echo ok   # ok 여야 함
   ```
   `vcs.revision` 줄이 없거나 `vcs.modified=true` 면 실행하지 않는다.
2. **SchemaVersion 대조.** 바이너리가 아는 스키마와 운영 저널의 `user_version` 이 같아야 한다 — 다르면 실행하지 않는다. `journal.Open` 의
   마이그레이션이 백업보다 먼저 돌기 때문이다(ROADMAP 「a206 이월」의 미해결 항목, 이 대조가 그때까지의 완화). 바이너리 쪽 값을 출력하는
   명령은 없으므로 그 커밋의 상수를 읽는다. 저널 쪽은 읽기 전용 연결이다(`-shm` 이 생길 수 있음 — 콘솔과 같은 읽기 전용 동작, 데이터 아님).
   ```bash
   git -C <primary checkout> show <vcs.revision 값>:internal/journal/schema.go | grep '^const SchemaVersion'
   python3 -c "import sqlite3,sys; c=sqlite3.connect('file:'+sys.argv[1]+'?mode=ro', uri=True); print(c.execute('PRAGMA user_version').fetchone()[0])" <config-dir>/journal.db
   ```
   `<config-dir>` 는 엔진이 쓰는 저널 디렉터리다(`engine run` 과 같은 `--config-dir` — 기본 경로와 다르면 반드시 넘긴다).
3. **창 · 정지.** 엔진 잠금을 잡는 작업이므로 이 문서 「KR/US 4-가족 활성화」 절에서 재발급 4단계 목록 바로 뒤 문단(「2와 3 사이에는…」으로
   시작하는 문단)의 「미국 정규장 마감 뒤이고 KR 첫 세션(NXT 프리마켓 08:00) 개장 전인 창」에서만 한다(숫자 · 정규장 밖 세션 승인 조건은 그 문단이 정본). **실행 직전에 미국 정규장이 끝났고 08:00(KR NXT 프리마켓) 전인지 직접 확인**한다. 엔진과 콘솔을 멈춘다 —
   엔진 정지 = 손절 없음, 콘솔이 열려 있으면 마지막 checkpoint 가 busy 로 실패한다.
   엔진 정지 작업은 위 정본 창 안에서 하고 08:00(KR NXT 프리마켓 개장) 전에 끝낸다.
4. **dry-run → 적용.** dry-run 출력의 `rows=` 값을 적어 두고, 적용 직전에 audit 의 지금 줄 수를 적어 둔다(5 에서 이 실행의 줄만 보려고).
   ```bash
   <출력 경로>/tossctl --config-dir <config-dir> engine exit-evidence-compact          # rows= · targets= 확인, 아무것도 쓰지 않음
   N=$( [ -f <config-dir>/audit.log ] && wc -l < <config-dir>/audit.log || echo 0 )   # 읽기 전용
   <출력 경로>/tossctl --config-dir <config-dir> engine exit-evidence-compact --apply \
     --operator <운영자> --approval <승인 참조> --note "<무엇을 확인했는지>"
   ```
5. **audit 짝 확인.** `--apply` 는 저널을 열기 전에 시작 줄(`outcome=started`)을 쓰고(못 쓰면 아무것도 바꾸지 않고 거절), 그 뒤 돌아가는
   모든 경로에서 끝 줄(결과 수치 · `backup=<경로>` · `outcome=ok` 또는 `outcome=failed: <오류>`)을 쓴다. `tail -2` 로 보지 않는다 — 앞선
   실행이 짝 없는 시작 줄을 남겼으면 다시 실행한 뒤의 줄이 「시작, 시작, 끝」이 되어 마지막 두 줄이 다른 실행을 섞는다. 4 에서 적은 줄 수
   뒤의 이 action 줄을 **전부** 본다(읽기 전용).
   ```bash
   tail -n +"$((N + 1))" <config-dir>/audit.log | grep '"journal.exit_evidence_compact"'
   ```
   이 실행의 줄은 시작 하나 · 끝 하나여야 한다. **끝 줄의 `rows=` 가 4 의 dry-run `rows=` 와 같은지 확인한다** — 다르면(특히 `rows=0` 인데
   `outcome=ok`) 저널 파일이 그 사이 바뀌었거나 사라져 `journal.Open` 이 빈 원장을 만든 것일 수 있으므로 엔진을 기동하지 말고 저널 경로부터 확인한다.
   시작 줄 다음에 끝 줄이 없으면 프로세스가 도중에 죽었거나, 끝 줄 쓰기가 실패했거나, 시작 줄 write 는 됐지만 fsync 가 실패해 명령이
   거절한 것(이때는 아무것도 바뀌지 않음 — `internal/audit/audit.go` 의 Record 는 write 뒤 fsync 실패를 오류로 돌려줌)이다 — 명령 출력(오류)을 함께 본다. `outcome=failed` 면
   오류 문구가 백업이 있는지 · 비운 증거가 이미 커밋됐는지를 말한다(VACUUM · checkpoint 실패는 다시 실행하면 VACUUM 만 다시 함).
6. **재기동 · 확인.** 엔진 · 콘솔을 기동하고 읽기 전용으로 확인한다(콘솔 orders · exit 이력에 읽기 오류 0).
7. **백업 처분은 그 실행을 다룬 change 의 종결 리뷰 뒤에** 한다(a206 교훈 — 리뷰가 술어 결함을 찾았을 때 대조할 사본이 없었다).
8. 알려진 결과: a206(2026-11-28 실행)이 이미 비운 행 가운데 UNRESOLVED_IN_DOUBT attempt 에 묶인 것(2026-12-01 실측 7 행)은, 그 attempt 를
   `attempt-resolve` 로 CONFIRMED 로 해소하면 콘솔 orders 가 그 주문을 증거 없는(unknown 근거) 행에 연결한다. 사본이 없어 복구할 수 없다.

## 엔진 취소의 `already-processing` 뒤 진입이 막힐 때

엔진 청산 전 취소가 `409 already-processing`으로 확정 미수락(FAILED_CONFIRMED)되면 대상 주문이 살아 있을 수 있으므로 같은 종목의 신규 진입만 차단한다. 청산·손절·flatten·대사·보호 경로는 계속 열린다. **엔진을 멈추지 않는다.**

### ① 읽기 전용 확인

원장은 읽기 전용으로만 열고 수정하지 않는다. 아래 질의의 결과는 후보 목록이며 해제 판정은 실행 중인 gateway가 한다.

```sql
sqlite3 'file:<journal.db>?mode=ro'

SELECT a.id AS latch_attempt, i.account_ref, i.market, i.trading_day, i.symbol, a.target_order_id, a.settled_at,
       (SELECT MAX(t.id) FROM attempt_transitions t WHERE t.attempt_id = a.id AND t.to_state = 'FAILED_CONFIRMED') AS latch_seq
  FROM mutation_attempts a JOIN intents i ON i.id = a.intent_id
 WHERE a.kind = 'CANCEL' AND a.state = 'FAILED_CONFIRMED'
   AND a.detail LIKE '%[a165 %branch=cancel_already_processing%outcome=definitive]'
 ORDER BY latch_seq DESC;
```

특정 `latch_attempt`의 r2 후보는 다음처럼 읽는다. `r2=1`은 후보 표지일 뿐이며 원장을 고치거나 수동 해제하지 않는다.

```sql
WITH l AS (
  SELECT a.id, a.target_order_id AS target, TRIM(i.account_ref) AS account,
         LOWER(TRIM(i.market)) AS market, UPPER(TRIM(i.symbol)) AS symbol, i.trading_day AS latch_day,
         (SELECT MAX(t.id) FROM attempt_transitions t WHERE t.attempt_id = a.id AND t.to_state = 'FAILED_CONFIRMED') AS latch_seq
    FROM mutation_attempts a JOIN intents i ON i.id = a.intent_id
   WHERE a.id = '<latch_attempt>' AND a.kind = 'CANCEL' AND a.state = 'FAILED_CONFIRMED' AND a.target_order_id <> ''
), owners AS (
  SELECT COUNT(DISTINCT o.intent_id) AS n
    FROM l, mutation_attempts o JOIN intents oi ON oi.id = o.intent_id
   WHERE o.state = 'CONFIRMED' AND o.kind IN ('PLACE','AMEND') AND o.broker_order_id = l.target
     AND TRIM(oi.account_ref) = l.account AND LOWER(TRIM(oi.market)) = l.market AND UPPER(TRIM(oi.symbol)) = l.symbol
)
SELECT c.id AS cancel_attempt, c.state, TRIM(ci.account_ref) AS account, LOWER(TRIM(ci.market)) AS market,
       UPPER(TRIM(ci.symbol)) AS symbol, c.target_order_id, l.latch_day, ci.trading_day AS cancel_day,
       l.latch_seq,
       (SELECT MIN(t.id) FROM attempt_transitions t WHERE t.attempt_id = c.id AND t.from_state = '' AND t.to_state = 'RECORDED') AS recorded_seq,
       owners.n AS owner_count,
       (c.state = 'CONFIRMED' AND owners.n = 1
        AND (SELECT MIN(t.id) FROM attempt_transitions t
              WHERE t.attempt_id = c.id AND t.from_state = '' AND t.to_state = 'RECORDED') > l.latch_seq) AS r2
  FROM l, owners, mutation_attempts c JOIN intents ci ON ci.id = c.intent_id
 WHERE c.kind = 'CANCEL' AND c.id <> l.id AND c.target_order_id = l.target
   AND TRIM(ci.account_ref) = l.account AND LOWER(TRIM(ci.market)) = l.market AND UPPER(TRIM(ci.symbol)) = l.symbol
 ORDER BY recorded_seq;
```

대상 주문 상태는 브로커 앱에서 읽기만 확인한다. 체결 감지 상태와 위 `latch_attempt`를 함께 기록해 에스컬레이션한다.

### ② 지원되는 해제 경로

1. 엔진의 다음 주기 재취소가, latch 뒤에 기록을 시작한 같은 계좌·시장·종목·바이트 동일 주문 번호의 CANCEL attempt로 CONFIRMED가 되면 해제한다. 거래일은 비교하지 않는다. 단 그 범위에서 같은 주문 번호의 PLACE/AMEND 주인이 정확히 하나여야 한다. 번호 재사용·주인 없음·다른 범위는 해제 근거가 아니다.
2. 체결 감지가 대상 주문의 terminal snapshot을 원장에 기록하면 해제한다.

브로커 앱이나 `tossctl order cancel`로 직접 취소한 사실만으로는 해제하지 않는다. 그 뒤 체결 감지가 종결을 원장에 기록해야 한다. `tossctl engine attempt-resolve`는 R3 FAILED_CONFIRMED 행의 해제 수단이 아니며, 원장을 손으로 고치거나 수동 해제 명령을 만들지 않는다.

### ③ 경보와 에스컬레이션

청산 루프가 계속 취소하지 못하면 기존 `exit.liquidation_delayed` 경보가 유지된다. 브로커에서 주문이 이미 끝났는데 latch가 남으면 「체결 감지가 멈췄을 때」 절을 따른다. 주문이 아직 working이면 차단은 의도된 상태다. 진입이 필요해도 먼저 사람의 브로커 확인과 종결 증거를 기다린다.

## 손절이 한 주도 나가지 않았을 때 (`exit.stop_sold_nothing`)

엔진이 보호하기로 한 포지션의 손절(기준선 이탈 전량 · 사다리 손절)이 RECONCILE 확정 하한 때문에 **0주**로 깎이면, 알림이 켜진 엔진은
critical `exit.stop_sold_nothing` 을 남긴다(a091). 그 사이클에는 매도가 나가지 않았고, 불일치가 풀리면 같은 단계를 다시 제안한다.

### 무엇이 났나

- **키**는 `exit.stop_sold_nothing|<포지션 id>` 하나다 — 같은 포지션의 0주가 되풀이되면 행은 하나로 접히고, 행 **본문은 첫 원인과
  그 시각**이다. 그 뒤 관측마다의 원인은 엔진 로그의 같은 종류 줄(`detail`)에 남는다.
- **원인 범주**(본문): 확정 하한을 계산하지 못했다(계좌 조회 실패) · 매도가능 수량이 0이다(다른 미체결 매도가 주식을 잡고 있을 수
  있다 — 2026-08-02 이 경우) · 엔진의 미체결 매도가 남은 수량을 모두 쓰고 있다 · 계좌 스냅숏을 읽지 못했다 / 낡았다.
- **이 종류가 나지 않는 경우**(옛 종류 `exit.proposal_capped`, normal): 알림이 꺼진 엔진 · 계좌 보유 0(엔진 밖 종결 진행 중) · 익절 ·
  일부라도 나간 부분 캡 · 종료 중 취소.

### 확인

1. 브로커 앱에서 그 종목의 **보유 · 매도가능 수량 · 미체결 주문**을 본다. 사람이 낸 매도 주문이 주식을 잡고 있으면 매도가능이 0이다.
2. 콘솔 · 엔진 로그에서 같은 포지션의 `exit.stop_sold_nothing` 줄이 계속 나는지(원인이 바뀌었는지) 본다.
3. 손절 가격 아래로 내려간 상태라면 **사람이 브로커 앱에서 직접 매도**하는 것이 즉시 수단이다(이후 대사가 차이를 다룬다).

### 알림 승인 · 진입 차단 해제 — 사람 명령

알림이 켜져 있는데 전송이 실패 · 부재하면 이 행도 다른 critical 처럼 배달 실행자가 실패로 세어 진입을 막고 운영 모드를
ENTRY_BLOCKED 로 올린다(의도된 동작). 풀기: 행을 확인 · 승인 `tossctl engine alerts ack` → 모드 해제 `tossctl engine mode-release`.
둘 다 `mutating: true` — **에이전트가 자동 실행하지 않는다**, 사람이 승인하고 실행한다.

### ntfy 구독 필터

ntfy 는 이벤트 종류를 `Tags` 머리에 싣는다. `exit.proposal_capped` 로 걸러 받던 구독은 이 종류(보호 청산 0주, 알림 켜짐)를 더 이상
그 필터로 받지 못한다 — `exit.stop_sold_nothing` 을 구독 필터에 더한다.

### 하지 말 것

- **엔진을 멈추지 않는다.** 엔진 정지는 모든 포지션의 손절 정지다.
- 원장에 수량을 손으로 쓰지 않는다 — 보유 · 매도가능은 계좌가 정본이고 대사가 수렴시킨다.

## 확정 거절된 손절 뒤 주기 끝 매도가능 판독 (a225)

사람이 앱(MTS)에서 건 매도처럼 **원장 밖 매도**가 매도가능을 묶으면, 보호 손절(기준선 이탈 · 사다리 손절)이 브로커에서
`dispatch_rejected_by_broker` 로 확정 거절된다. 그때 엔진은:

1. 그 관측 주기의 판정 · 제출이 모두 끝난 뒤(주기 끝, a197 외부 매수 단계 바로 뒤) 그 종목의 브로커 매도가능을 **한 번** 읽는다.
   - **시한 1.5 초**(넘기면 판독 실패). 주기당 **한 포지션**, 포지션마다 **10 초에 한 번** 이하. 판독 직전 원장으로 그 포지션이 열려 있고 같은 세대인지 다시 본다.
   - 같은 주기에 a197 이 미체결 목록을 읽었으면 이 판독은 **다음 주기 끝으로 미뤄진다**(대기열 유지).
   - 판독은 기록 전용 exit retrier · 계좌 예산 `Critical` 로 돈다. 성공하면 진입 게이트의 holdings 신선도 도장을 찍는다(확정 하한과 같음).
2. **바로 다음 주기**의 그 포지션 손절이 판독 요청 뒤 **10 초 이내**이고 정수 매도가능이 `1 ≤ 매도가능 < 판정 수량` 이면 그 수량으로 줄여 낸다.
   그 밖(0 · 빈 값 · 1 미만 · 판독 실패 · 낡음 · 세대 다름 · 매도가능 ≥ 판정 수량 · 확정 하한이 적용된 제출)은 **판정 수량 그대로** — 손절을 0 주로 만들거나 막지 않는다.
   기억은 한 번만 쓰이고(익절 제출도 소비하지만 상한은 손절에만), 재시작하면 잃는다(그때는 종전처럼 전량 제출 → 거절).

**지연 공시**: 이 판독이 도는 시간(최대 1.5 초)만큼 **모든 포지션의 다음 관측이 늦어질 수 있다**. 인증 토큰을 새로 받아야 하는 판독이면
토큰 획득 대기(`getAcct` → `ensureAccountSeq`)는 시한으로 끊을 수 없어 그만큼 더 늦어질 수 있다(a197 과 같음).

**로그**(엔진 청산 주문 로거, warn · `exit.proposal_capped` normal — 새 critical 없음, 알림 행 없음):

| `stage` | 뜻 |
|---|---|
| `a225_sellable_cap` | 「매도가능이 판정 수량보다 작아 손절을 N 주만 냈다(판정 M 주) — 원장 밖 매도(앱 주문 등) · 원장 매도 · 원장/브로커 보유 표류일 수 있음, 남은 몫은 덮는 주문이 없으면 다음 판정 전까지 보호되지 않음」(수치는 `quantity` · `proposed` 필드). 포지션별 연속 구간에 한 줄. |
| `a225_sellable_read_failed` | 판독 실패 · 시한 초과 · 판독기 없음 · 단계 패닉(거둠). 다음 손절은 판정 수량. |
| `a225_sellable_expired` | 읽은 값이 다음 주기에 쓰이지 않고(제출이 없었거나 10 초 초과) 버려짐. 운영에서 이 줄의 빈도로 10 초 창을 재평가한다. |

줄은 모두 그 주기의 판정 · 제출이 끝난 뒤 주기 끝에 쓴다(상한 · 만료 줄도 손절 제출 뒤) — 로그 쓰기 대상이 막히거나 패닉해도 손절은 나간다(a129 와 같은 규칙).

**남는 위험**: 판독 뒤 사람이 앱 매도를 취소하면 다음 손절은 판독값만큼만 나간다(창: 한 주기 · 10 초 이내, 한 번). 남은 몫은 상한 주문이 종결된 뒤
다음 판정이 다시 손절로 내고, 그동안은 사람의 앱 주문 외에는 보호되지 않는다. 계좌 예산이 켜진 배선에서는 이 판독의 429 힌트가
다음 주기 확정 하한 판독을 미룰 수 있다(RECONCILE ∧ 429 ∧ 예산 ON — 운영 예산은 OFF). 다른 포지션이 매 주기 a197 판독을 받으면
(반대 미체결로 손절이 매 주기 거절되고 a197 이 치우지 못함) a225 판독이 계속 미뤄지고, 그동안 그 손절은 a225 이전과 같은 0 주 반복이다(미룸 상한 없음).

**토글 없음**: 결함 수리라 끄는 설정이 없다. 되돌리려면 직전 이미지로 롤백한다(메모리 상태만이라 데이터 무관).

## API 회귀 감시 (`tossctl monitor api`)

토스 웹 API는 예고 없이 변경됩니다. 과거 두 차례 user-facing 회귀가 있었습니다:

- [#15 / #17](https://github.com/JungHoonGhae/tossinvest-cli/issues/15) — User-Agent 핑거프린팅 차단 (v0.3.6 fix)
- [#29](https://github.com/JungHoonGhae/tossinvest-cli/issues/29) — `/sections/all` body 계약 변경 (v0.4.8 fix)

`monitor api` 명령은 6개 read-only endpoint 를 schema-invariant probe 로 호출해 이런 변경을 사용자보다 먼저 감지합니다.

### 동작 흐름

```
[당신 머신: tossctl monitor api]
       ↓ (당신 세션 쿠키)
[토스 서버] ← 본인 계좌 조회
       ↓ (응답)
[당신 머신: 응답 schema 체크]
       ↓ (실패 시만)
[당신이 설정한 Discord webhook] → 당신 채널
```

`monitor api` 는 본인 머신에서만 실행되며, 본인 세션으로 본인 계좌만 조회합니다. webhook URL 은 코드에 기본값이 없어 사용자가 직접 설정합니다.

### Probe 목록

| 이름 | Endpoint | 보호하는 명령 |
| --- | --- | --- |
| `account-list` | `GET /api/v1/account/list` | `account list` |
| `account-summary-overview` | `GET /api/v3/my-assets/summaries/markets/all/overview` | `account summary` |
| `portfolio-positions` | `POST /api/v2/dashboard/asset/sections/all` (`SORTED_OVERVIEW`) | `portfolio positions` |
| `watchlist` | `POST /api/v2/dashboard/asset/sections/all` (`WATCHLIST`) | `watchlist list` |
| `quote-stock-infos` | `GET /api/v2/stock-infos/A005930` | `quote get` |
| `pending-orders` | `GET /api/v1/trading/orders/histories/all/pending` | `orders list` |

각 probe 는 status 200 + 핵심 JSON 경로 존재 + 타입을 검사합니다. Toss 가 새 필드를 추가하는 변경은 통과시키고, 핵심 필드가 사라지거나 빈 응답을 받으면 실패합니다.

#### Official Open API FX contract probe

KR·US 전략 런타임의 account-base 계산은 다음 읽기 계약도 요구합니다.

| 이름 | Source | Endpoint | 실행 예산 | 상태 |
| --- | --- | --- | --- | --- |
| `official-exchange-rate` | `official-open-api` | `GET /api/v1/exchange-rate?baseCurrency=USD&quoteCurrency=KRW` | 한 실행당 최대 1회, 자동 재시도 없음 | schema contract만 등록; live runner 비활성 |

이 probe는 status 200과 `result.baseCurrency`, `quoteCurrency`, `rate`, `midRate`,
`validFrom`, `validUntil`의 string 타입을 fail-closed로 검사합니다. 다만 기존 `monitor api`의
`monitor.Run`은 WTS 세션 쿠키 전용이고 official Open API OAuth transport를 소유하지 않습니다.
따라서 `OfficialReadContractProbes()`는 `Probes()`와 의도적으로 분리되어 있으며 현재
`tossctl monitor api`나 cron에서 실행되지 않습니다. 별도 OAuth runner가 설계·검증되기 전
WTS runner에 이 URL을 섞으면 모든 실행이 인증 실패하거나 잘못된 credential domain을
사용하므로 금지합니다.

`GET /api/v1/exchange-rate`는 US 전략 진입 전용 의존성이므로 전역 엔진 기동 capability
attestation에는 포함하지 않습니다. 별도 official OAuth evidence가 없으면 US 전략 레인만
`FX_AUTHORITY_UNAVAILABLE`로 fail-closed 되고, reconcile·protection·exit·fill 안전 루프와 KR
시장은 계속 동작해야 합니다. 운영자가 schema checker를 실행된 soak evidence로 간주해서는
안 됩니다.

### Cron + 알림 합성

`monitor api` 는 exit 0/1 만 반환합니다. 알림 채널은 cron 라인의 `||` 우항에서 사용자가 자유롭게 합성합니다. `crontab -e`:

```cron
# 매시간 정각, 실패 시 Discord 알림
0 * * * * /usr/local/bin/tossctl monitor api --quiet || \
  curl -sS -X POST -H 'Content-Type: application/json' \
    -d '{"content":"⚠️ tossctl regression"}' \
    'https://discord.com/api/webhooks/...'
```

Discord 외 Slack · ntfy · macOS notification · 이메일 등 다른 채널 합성 예시는 [`AGENTS.md`](../AGENTS.md). launchd · systemd timer 등 다른 스케줄러도 동일하게 동작합니다 (exit code 기반).

### 출력 예시

정상 (모든 probe 통과):

```
  ✓ account-list — status=200 (43ms)
  ✓ account-summary-overview — status=200 (53ms)
  ✓ portfolio-positions — status=200 (52ms)
  ✓ watchlist — status=200 (16ms)
  ✓ quote-stock-infos — status=200 (44ms)
  ✓ pending-orders — status=200 (19ms)

6 passed, 0 failed
```

실패 (예: #29 같은 body-contract 회귀):

```
  ✓ account-list — status=200 (43ms)
  ✓ account-summary-overview — status=200 (53ms)
  ✓ watchlist — status=200 (15ms)
  ✓ quote-stock-infos — status=200 (44ms)
  ✓ pending-orders — status=200 (19ms)
  ✗ portfolio-positions — status=200: result.sections is empty — likely body-contract regression (#29-class)

5 passed, 1 failed
```

webhook 페이로드:

```
🚨 tossctl API regression detected (0.4.9)
2026-05-13 10:00 UTC — 1/6 probes failed

❌ portfolio-positions — POST wts-cert-api.tossinvest.com/api/v2/dashboard/asset/sections/all
    status=200, result.sections is empty — likely body-contract regression (#29-class)
```

### 새 probe 추가

새 read-only endpoint 의존이 생기면 `internal/monitor/probes.go` 의 `Probes()` 반환 슬라이스에 항목 추가:

```go
{
    Name:   "new-endpoint",
    Method: "POST",
    URL:    cert + "/api/v2/...",
    Body:   `{"types":["..."]}`,
    Check: func(status int, body []byte) error {
        if err := expectStatus(status, body, 200); err != nil {
            return err
        }
        return expectPath(body, "result.someKey", "array")
    },
},
```

새 Check 함수는 schema 진단 메시지만 반환하면 됩니다 — `expectStatus` / `expectPath` 가 기본 패턴.
## 서명된 공식 릴리스 시스템 업데이트

`tossctl console` → 설정 → 시스템 업데이트에서 **서명된 최신 릴리스
확인·다운로드**를 누른다. 요청 폼의 URL·repository·tag·대상 경로 값은 선택자로
사용하지 않는다. 바이너리에 고정된 공식 repository, 현재 GOOS/GOARCH asset,
GitHub Actions workflow와 Sigstore public-good 신뢰 루트만 사용한다.

검증 조건:

- GitHub의 canonical latest stable tag이며 현재 release semver보다 새 버전이다.
  `dev` 빌드는 최초 release bootstrap으로만 예외 처리하고 화면에 표시한다.
- archive SHA-256과 SLSA v1 subject digest가 일치한다.
- Fulcio chain/SCT, Rekor inclusion/checkpoint와 integrated timestamp가 검증된다.
- 인증서 issuer와 SAN이 공식 `release.yml@refs/tags/<tag>`와 정확히 일치한다.
- provenance의 repository, workflow path, tag ref, source commit과 다운로드한
  Go binary의 VCS revision이 일치하고 modified build가 아니다.

네트워크는 `api.github.com`, GitHub의 고정 release asset host,
`tmaproduction.blob.core.windows.net/attestations/` 및 Sigstore public-good
TUF 서비스가 필요하다. 최초 실행에서는 TUF metadata 갱신 때문에 시간이 더 걸릴
수 있다. 응답·redirect·pagination·bundle 수·archive 확장 크기는 모두 제한되며
검증 실패 시 현재 실행 파일과 기존 candidate를 유지한다.

성공해도 설치는 일어나지 않는다. 설정 화면에 tag, asset, archive SHA-256,
signer workflow, candidate SHA-256이 표시되고, 사람이 별도 **설치 및 재기동**을
눌러야 한다. 콘솔을 재시작하면 candidate 자체는 검사할 수 있지만 process-local
서명 영수증은 사라지므로 출처를 “확인 안 됨”으로 표시한다.

기존 candidate 보존 후 새 candidate의 directory sync가 실패하면 자동 복구를
시도한다. 복구까지 실패한 경우 오류에 표시되는 recovery 경로의 파일을 보존하고
운영자가 수동으로 비교·복구한다. 다운로드는 엔진 정지·재기동, gate 변경,
계좌 접근이나 주문을 수행하지 않는다.

시스템 업데이트 메뉴가 없는 구버전은 이 기능을 호출할 수 없다. 메뉴가 포함된
바이너리를 최초 한 번 설치한 뒤에는 공식 릴리스마다 수동 `install`을 반복할
필요가 없다. `tossctl update`는 checksum-only 레거시 경로이므로 자동화하지
않고, 확인만 필요하면 `tossctl update --check`를 사용한다.

## 로컬 개발 빌드 시스템 업데이트

임시 Claude/Codex 작업 디렉터리의 바이너리를 `install` 명령으로 직접 덮어쓰지
않는다. 저장소 gate가 끝난 뒤 다음 target으로 현재 설치 경로의 고정 sibling
candidate를 만든다.

```bash
make stage-local-update
```

`tossctl console` → 설정 → 시스템 업데이트에서 candidate SHA-256과 build
metadata를 확인하고 설치한다. 설치는 다음 조건을 모두 만족해야 한다.

- 실계좌 검증이 진행 중이지 않다.
- 실제 engine journal flock을 획득할 수 있다.
- 실행 중인 콘솔이 시작할 때 본 현재 바이너리와 설치 직전 바이너리가 같다.
- 화면에서 검토한 SHA-256과 준비된 candidate 바이트가 같다.

성공하면 현재 경로는 원자적으로 교체되고 직전 바이너리는
`<tossctl>.rollback`에 남는다. 후보 경로는 HTTP 요청으로 선택할 수 없고 항상
`<tossctl>.candidate`이다. target이나 콘솔은 gate를 켜거나 주문을 실행하지
않는다.
