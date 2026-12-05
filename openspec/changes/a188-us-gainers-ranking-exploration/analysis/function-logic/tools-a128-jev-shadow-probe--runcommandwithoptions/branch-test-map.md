# Branch Test Map: `runCommandWithOptions`

편집 뒤 `ast.json`(분기 22) 기준. 편집 전 번호와의 대응은 `function-logic-map.md` 「편집 뒤」. a188 이 더한 것은 B7 과 그 뒤 대입뿐이고, 나머지 행은 기존 시험의 지도임(이 change 가 새로 시험하지 않은 분기는 「직접 시험 없음」).

| Branch | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|
| B1 | (101행) 모르는 플래그 → `flags.Parse` 오류 | 직접 시험 없음(편집 전 RED 에서 `--ranking` 이 이 경로로 「flag provided but not defined」를 냄 — `red-2.1.txt`) | n/a | n/a |
| B2 | (106행) `--out` 명시 표시 | `TestProfileFlagsRejectedBeforeCredentials`, `TestA188RunSetsTheRankingBeforeCredentials` | n/a(기존) | yes |
| B3 | (111행) 입력 프로필·출력 경로 거절 | `TestProfileFlagsRejectedBeforeCredentials` | n/a(기존) | yes |
| B4 | (116행) TypeSafe 키 없음 거절 | `TestRunRefusesToStartWithoutTheAPIKey` | n/a(기존) | yes |
| B5 | (120행) `--market` 거절 | 직접 시험 없음 | n/a | n/a |
| B6 | (123행) `--top`·`--pool` 범위 거절 | `TestRunFlagsValidatePoolAgainstTop` | n/a(기존) | yes |
| B7 | (127행) `--ranking` 이 `TOP_LOSERS`·`top_gainers`·빈 값 → 거절, 요청 0회, `rankingType` 그대로 | `TestA188UnknownRankingIsRefusedBeforeAnyRequest` | yes(`red-2.1.txt`: 3값 모두 「flag provided but not defined」) | yes(`green-2.2.txt`) |
| (B7 거짓 → 130행 대입) | 생략 → `MARKET_TRADING_AMOUNT`, `TOP_GAINERS`·`MARKET_TRADING_AMOUNT` 명시 → 그 값 | `TestA188RunSetsTheRankingBeforeCredentials` | yes(`red-2.1.txt`: 생략 시 「unset-by-test」, 명시 시 플래그 오류) | yes |
| B8 | (133행) `--session` 있음 | `TestA166JEVRequiredMissingManifest` | n/a(기존) | yes |
| B9 | (135행) 수동 세션창 파싱 오류 | 직접 시험 없음(`TestParseManualWindowRejects` 는 함수 직접) | n/a | n/a |
| B10 | (142행) Open API 경로 오류 | 직접 시험 없음 | n/a | n/a |
| B11 | (146행) 자격증명 읽기 오류 | 직접 시험 없음 | n/a | n/a |
| B12 | (149행) 자격증명 없음 | `TestA188RunSetsTheRankingBeforeCredentials`(이 거절에서 멈춤을 단언) | n/a(멈춤 지점) | yes |
| B13 | (157행) 예산 설정 오류 | 직접 시험 없음 | n/a | n/a |
| B14 | (162행) 예산 공장 열기 오류 | `TestA166JEVRequiredMissingManifest` | n/a(기존) | yes |
| B15 | (167행) client 생성 오류 | 직접 시험 없음 | n/a | n/a |
| B16 | (175행) config 경로 오류 | 직접 시험 없음 | n/a | n/a |
| B17 | (186행) 원장 경로 오류 | 직접 시험 없음 | n/a | n/a |
| B18 | (190행) 원장 열기 오류 | 직접 시험 없음 | n/a | n/a |
| B19 | (196행) 프로필 ≠ current → cohort | `TestA166JEVOffLocalTokenFailure` | n/a(기존) | yes |
| B20 | (198행) cohort 난수 오류 | 직접 시험 없음 | n/a | n/a |
| B21 | (210행) 원장 읽기 오류 | 직접 시험 없음 | n/a | n/a |
| B22 | (222행) 수동 세션 로그 | 직접 시험 없음 | n/a | n/a |
| (fallthrough 225행) | `p.run` | `TestA166JEVOffLocalTokenFailure` | n/a(기존) | yes |
