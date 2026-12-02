## REMOVED Requirements

### Requirement: One effective Codex project registration
**Reason**: TossOS 는 GBrain 을 개발 도구에서 제거한다(사용자 결정 2026-12-02 「이대로」). GBrain MCP 를 등록하지 않으므로 등록 유일성 요구가 대상이 없다.
**Migration**: 의미 · 식별자 검색은 `rg` 와 CodeGraph(`codegraph_explore`)로 한다. `.mcp.json` · `.codex/config.toml` 의 GBrain 항목은 이 change 가 지운다.

### Requirement: Preserve project ownership and agent isolation
**Reason**: 위와 같음 — TossOS 가 띄우는 GBrain 프로세스가 없으므로 소유권 · 격리 요구가 대상이 없다.
**Migration**: 없음. 전역 gbrain 설치는 다른 프로젝트 소유이며 TossOS 는 건드리지 않는다.
