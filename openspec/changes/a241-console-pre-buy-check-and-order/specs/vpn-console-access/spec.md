## MODIFIED Requirements

### Requirement: trusted-network 접근은 application credential을 요구하지 않는다

trusted-network 모드는 access token, login form, login session 또는 application identity provider를 요구해서는 안 된다 (SHALL NOT).
허용 peer가 canonical HTTPS
Host로 요청하면 network·Host 보안 검사를 통과한 뒤 dashboard를 직접 제공해야 한다
(SHALL). application login을 제거하더라도 TLS, allowed CIDR, exact Host,
Origin/Referer, CSRF와 기존 action audit을 우회해서는 안 된다 (SHALL NOT).
지정가 매수 발주 route(`console-pre-buy-order`)는 이 검사에 더해 **주문 peer 허용 목록**에 든 실제 peer 만
받아야 한다 (SHALL) — 콘솔 전체 허용 CIDR 안이라는 것만으로는 주문할 수 없다.

#### Scenario: 정상 모바일 접근
- **WHEN** 허용 VPN peer가 canonical HTTPS Host로 dashboard를 GET한다
- **THEN** token 입력, login redirect 또는 session cookie 없이 dashboard가 반환된다

#### Scenario: loopback host-publish 접근
- **WHEN** Compose가 host의 127.0.0.1에만 publish된 trusted-network console을 제공한다
- **THEN** 같은 호스트 브라우저는 token 파일을 읽지 않고 dashboard를 직접 연다

#### Scenario: 상태변경 안전 유지
- **WHEN** application login 없이 설정 또는 engine POST를 보낸다
- **THEN** same-origin과 CSRF가 모두 맞아야 기존 handler에 도달하고 기존 action audit 및 interlock이 그대로 적용된다

#### Scenario: 허용 CIDR 안이지만 주문 peer 가 아닌 기기
- **WHEN** 콘솔 허용 CIDR 안의 peer 가 CSRF · same-origin 이 맞는 매수 확정 POST 를 보내지만 그 peer IP 가 주문 peer 허용 목록에 없다
- **THEN** 요청은 거부되고 브로커 호출은 0 이며 audit 에 거부 사유가 남는다
