# Branch Test Map: `TestTheSeamsWithVerbExemptionsAreEnumeratedAndArgued`

- Source: `internal/console/orders_static_test.go` (189-272) — a241 L3 편집 뒤 판. AST branches 17.
- RED/GREEN 원문: `analysis/tdd/l3-red-static.txt` · `analysis/tdd/l3-green.txt`.

| Branch | Anchor | Scenario | Test | RED observed | GREEN observed |
|---|---|---|---|---|---|
| B1 | `range at 212:2` | `for field, cap := range consoleCapabilities {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B2 | `if at 213:3` | `if len(cap.VerbExemptions) == 0 {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B3 | `if at 217:3` | BuyLimit 을 넣기 전 「carries verb exemptions and is not enumerated here」 로 실패했던 갈래 | `TestTheSeamsWithVerbExemptionsAreEnumeratedAndArgued` | 예 — want 에 넣기 전 실패(`analysis/tdd/l3-red-static.txt`) | PASS(`analysis/tdd/l3-green.txt`) |
| B4 | `range at 223:3` | `for name, why := range cap.VerbExemptions {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B5 | `if at 224:4` | `if !names[name] {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B6 | `if at 228:4` | `if strings.TrimSpace(why) == "" {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B7 | `range at 233:3` | `for name := range names {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B8 | `if at 234:4` | `if _, ok := cap.VerbExemptions[name]; !ok {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B9 | `range at 240:2` | `for field := range want {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B10 | `if at 241:3` | `if len(consoleCapabilities[field].VerbExemptions) == 0 {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B11 | `range at 251:2` | `for _, verb := range []string{"order", "conditional"} {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B12 | `range at 253:3` | `for _, v := range mutationVerbs {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B13 | `if at 254:4` | `if v == verb {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B14 | `if at 258:3` | `if !found {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B15 | `range at 264:2` | `for _, v := range accountVerbs {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B16 | `if at 265:3` | `if v == "order" {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
| B17 | `if at 269:2` | `if !found {` — 기존 경로 | 편집 밖 분기 — 조건 · 본문 그대로(지도 리터럴의 칸만 더함) | 해당 없음(a241 이 바꾸지 않은 분기) | 해당 없음 |
