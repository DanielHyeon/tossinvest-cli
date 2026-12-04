## probe-current-HEAD.txt
| 시나리오 | 토글 | 정책 | 매도 발의(주기:수량@가격) | 마지막 hw | 마지막 baseline | 눌림 기록 |
|---|---|---|---|---|---|---|
| L1 US wrong quote then normal 103 over hours | false | RATCHET | c2:4 @140000 | 140000 | 116 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | false | RATCHET | c2:4 @121 | 140000 | 116 | 0 |
| L4 US wrong quote, its order expires, then normal 103 | false | RATCHET | c2:4 @140000, c3:10 @103 | 140000 | 116 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | false | RATCHET | c2:4 @121 | 140000 | 116 | 0 |
| L5c control: same without the wrong quote | false | RATCHET | c2:4 @121 | 121 | 102.12335692618807 | 0 |
| L3 KR wrong quote then normal 70400 over hours | false | RATCHET | c2:10 @50.2 | 70500 | 68000 | 0 |
| L1 US wrong quote then normal 103 over hours | false | LADDER | c2:10 @140000 | 140000 | 103.5 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | false | LADDER | c2:10 @121 | 140000 | 103.5 | 0 |
| L4 US wrong quote, its order expires, then normal 103 | false | LADDER | c2:10 @140000, c3:10 @103 | 140000 | 103.5 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | false | LADDER | c2:10 @121 | 140000 | 103.5 | 0 |
| L5c control: same without the wrong quote | false | LADDER | c2:10 @121 | 121 | 103.5 | 0 |
| L3 KR wrong quote then normal 70400 over hours | false | LADDER | c2:10 @50.2 | 70500 | 68000 | 0 |
| L1 US wrong quote then normal 103 over hours | true | RATCHET | c2:4 @140000 | 140000 | 116 | 4 |
| L2 US pending take-profit, then wrong quote, then normal | true | RATCHET | c2:4 @121 | 140000 | 137200 | 4 |
| L4 US wrong quote, its order expires, then normal 103 | true | RATCHET | c2:4 @140000, c3:10 @103 | 140000 | 116 | 4 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | true | RATCHET | c2:4 @121, c4:10 @121 | 140000 | 137200 | 4 |
| L5c control: same without the wrong quote | true | RATCHET | c2:4 @121 | 121 | 118.58 | 0 |
| L3 KR wrong quote then normal 70400 over hours | true | RATCHET | c2:10 @50.2 | 70500 | 68000 | 0 |
| L1 US wrong quote then normal 103 over hours | true | LADDER | c2:10 @140000 | 140000 | 103.5 | 4 |
| L2 US pending take-profit, then wrong quote, then normal | true | LADDER | c2:10 @121 | 140000 | 137200 | 4 |
| L4 US wrong quote, its order expires, then normal 103 | true | LADDER | c2:10 @140000, c3:10 @103 | 140000 | 103.5 | 4 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | true | LADDER | c2:10 @121, c4:10 @121 | 140000 | 137200 | 4 |
| L5c control: same without the wrong quote | true | LADDER | c2:10 @121 | 121 | 118.58 | 0 |
| L3 KR wrong quote then normal 70400 over hours | true | LADDER | c2:10 @50.2 | 70500 | 68000 | 0 |
| U0 control: US all USD | false | RATCHET | 0 | 103 | 80 | 0 |
| U1 US one KRW-tagged 140000 | false | RATCHET | c2:4 @140000 | 140000 | 116 | 0 |
| U1 tag-same: US 140000 tagged USD | false | RATCHET | c2:4 @140000 | 140000 | 116 | 0 |
| U2 US one KRW-tagged 140000 as the FIRST observation | false | RATCHET | c1:4 @140000 | 140000 | 116 | 0 |
| K0 control: KR all KRW | false | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | false | RATCHET | c2:10 @50.2 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | false | RATCHET | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | false | RATCHET | c2:10 @67000 | 70500 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | false | RATCHET | c2:10 @79 | 102 | 80 | 0 |
| U0 control: US all USD | false | LADDER | c2:2 @103 | 103 | 101 | 0 |
| U1 US one KRW-tagged 140000 | false | LADDER | c2:10 @140000 | 140000 | 103.5 | 0 |
| U1 tag-same: US 140000 tagged USD | false | LADDER | c2:10 @140000 | 140000 | 103.5 | 0 |
| U2 US one KRW-tagged 140000 as the FIRST observation | false | LADDER | c1:10 @140000 | 140000 | 103.5 | 0 |
| K0 control: KR all KRW | false | LADDER | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | false | LADDER | c2:10 @50.2 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | false | LADDER | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | false | LADDER | c2:10 @67000 | 70500 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | false | LADDER | c2:10 @79 | 102 | 100 | 0 |
| U0 control: US all USD | true | RATCHET | c3:10 @101 | 103 | 102.12335692618807 | 3 |
| U1 US one KRW-tagged 140000 | true | RATCHET | c2:4 @140000 | 140000 | 116 | 4 |
| U1 tag-same: US 140000 tagged USD | true | RATCHET | c2:4 @140000 | 140000 | 116 | 4 |
| U2 US one KRW-tagged 140000 as the FIRST observation | true | RATCHET | c1:4 @140000 | 140000 | 116 | 4 |
| K0 control: KR all KRW | true | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | true | RATCHET | c2:10 @50.2 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | true | RATCHET | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | true | RATCHET | c2:10 @67000 | 70500 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | true | RATCHET | c2:10 @79 | 102 | 80 | 0 |
| U0 control: US all USD | true | LADDER | c2:2 @103 | 103 | 101 | 3 |
| U1 US one KRW-tagged 140000 | true | LADDER | c2:10 @140000 | 140000 | 103.5 | 4 |
| U1 tag-same: US 140000 tagged USD | true | LADDER | c2:10 @140000 | 140000 | 103.5 | 4 |
| U2 US one KRW-tagged 140000 as the FIRST observation | true | LADDER | c1:10 @140000 | 140000 | 103.5 | 4 |
| K0 control: KR all KRW | true | LADDER | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | true | LADDER | c2:10 @50.2 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | true | LADDER | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | true | LADDER | c2:10 @67000 | 70500 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | true | LADDER | c2:10 @79 | 102 | 100 | 0 |

## probe-candidateC1.txt
| 시나리오 | 토글 | 정책 | 매도 발의(주기:수량@가격) | 마지막 hw | 마지막 baseline | 눌림 기록 |
|---|---|---|---|---|---|---|
| L1 US wrong quote then normal 103 over hours | false | RATCHET | 0 | 103 | 80 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | false | RATCHET | c2:4 @121 | 121 | 102.12335692618807 | 0 |
| L4 US wrong quote, its order expires, then normal 103 | false | RATCHET | 0 | 103 | 80 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | false | RATCHET | c2:4 @121 | 121 | 102.12335692618807 | 0 |
| L5c control: same without the wrong quote | false | RATCHET | c2:4 @121 | 121 | 102.12335692618807 | 0 |
| L3 KR wrong quote then normal 70400 over hours | false | RATCHET | 0 | 70500 | 68000 | 0 |
| L1 US wrong quote then normal 103 over hours | false | LADDER | c3:2 @103 | 103 | 101 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | false | LADDER | c2:10 @121 | 121 | 103.5 | 0 |
| L4 US wrong quote, its order expires, then normal 103 | false | LADDER | c3:2 @103 | 103 | 101 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | false | LADDER | c2:10 @121 | 121 | 103.5 | 0 |
| L5c control: same without the wrong quote | false | LADDER | c2:10 @121 | 121 | 103.5 | 0 |
| L3 KR wrong quote then normal 70400 over hours | false | LADDER | 0 | 70500 | 68000 | 0 |
| L1 US wrong quote then normal 103 over hours | true | RATCHET | 0 | 103 | 102.12335692618807 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | true | RATCHET | c2:4 @121 | 121 | 118.58 | 1 |
| L4 US wrong quote, its order expires, then normal 103 | true | RATCHET | 0 | 103 | 102.12335692618807 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | true | RATCHET | c2:4 @121 | 121 | 118.58 | 0 |
| L5c control: same without the wrong quote | true | RATCHET | c2:4 @121 | 121 | 118.58 | 0 |
| L3 KR wrong quote then normal 70400 over hours | true | RATCHET | 0 | 70500 | 68000 | 0 |
| L1 US wrong quote then normal 103 over hours | true | LADDER | c3:2 @103 | 103 | 102.12335692618807 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | true | LADDER | c2:10 @121 | 121 | 118.58 | 1 |
| L4 US wrong quote, its order expires, then normal 103 | true | LADDER | c3:2 @103 | 103 | 102.12335692618807 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | true | LADDER | c2:10 @121 | 121 | 118.58 | 0 |
| L5c control: same without the wrong quote | true | LADDER | c2:10 @121 | 121 | 118.58 | 0 |
| L3 KR wrong quote then normal 70400 over hours | true | LADDER | 0 | 70500 | 68000 | 0 |
| U0 control: US all USD | false | RATCHET | 0 | 103 | 80 | 0 |
| U1 US one KRW-tagged 140000 | false | RATCHET | 0 | 103 | 80 | 0 |
| U1 tag-same: US 140000 tagged USD | false | RATCHET | c2:4 @140000 | 140000 | 116 | 0 |
| U2 US one KRW-tagged 140000 as the FIRST observation | false | RATCHET | 0 | 103 | 80 | 0 |
| K0 control: KR all KRW | false | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | false | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | false | RATCHET | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | false | RATCHET | c2:10 @67000 | 70500 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | false | RATCHET | c2:10 @79 | 102 | 80 | 0 |
| U0 control: US all USD | false | LADDER | c2:2 @103 | 103 | 101 | 0 |
| U1 US one KRW-tagged 140000 | false | LADDER | c3:2 @103 | 103 | 101 | 0 |
| U1 tag-same: US 140000 tagged USD | false | LADDER | c2:10 @140000 | 140000 | 103.5 | 0 |
| U2 US one KRW-tagged 140000 as the FIRST observation | false | LADDER | c2:2 @103 | 103 | 101 | 0 |
| K0 control: KR all KRW | false | LADDER | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | false | LADDER | 0 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | false | LADDER | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | false | LADDER | c2:10 @67000 | 70500 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | false | LADDER | c2:10 @79 | 102 | 100 | 0 |
| U0 control: US all USD | true | RATCHET | c3:10 @101 | 103 | 102.12335692618807 | 3 |
| U1 US one KRW-tagged 140000 | true | RATCHET | c4:10 @101 | 103 | 102.12335692618807 | 3 |
| U1 tag-same: US 140000 tagged USD | true | RATCHET | c2:4 @140000 | 140000 | 116 | 4 |
| U2 US one KRW-tagged 140000 as the FIRST observation | true | RATCHET | c3:10 @101 | 103 | 102.12335692618807 | 3 |
| K0 control: KR all KRW | true | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | true | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | true | RATCHET | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | true | RATCHET | c2:10 @67000 | 70500 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | true | RATCHET | c2:10 @79 | 102 | 80 | 0 |
| U0 control: US all USD | true | LADDER | c2:2 @103 | 103 | 101 | 3 |
| U1 US one KRW-tagged 140000 | true | LADDER | c3:2 @103 | 103 | 101 | 3 |
| U1 tag-same: US 140000 tagged USD | true | LADDER | c2:10 @140000 | 140000 | 103.5 | 4 |
| U2 US one KRW-tagged 140000 as the FIRST observation | true | LADDER | c2:2 @103 | 103 | 101 | 3 |
| K0 control: KR all KRW | true | LADDER | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | true | LADDER | 0 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | true | LADDER | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | true | LADDER | c2:10 @67000 | 70500 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | true | LADDER | c2:10 @79 | 102 | 100 | 0 |

## probe-candidateC2.txt
| 시나리오 | 토글 | 정책 | 매도 발의(주기:수량@가격) | 마지막 hw | 마지막 baseline | 눌림 기록 |
|---|---|---|---|---|---|---|
| L1 US wrong quote then normal 103 over hours | false | RATCHET | 0 | 103 | 80 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | false | RATCHET | c2:4 @121 | 121 | 102.12335692618807 | 0 |
| L4 US wrong quote, its order expires, then normal 103 | false | RATCHET | 0 | 103 | 80 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | false | RATCHET | c2:4 @121 | 121 | 102.12335692618807 | 0 |
| L5c control: same without the wrong quote | false | RATCHET | c2:4 @121 | 121 | 102.12335692618807 | 0 |
| L3 KR wrong quote then normal 70400 over hours | false | RATCHET | 0 | 70500 | 68000 | 0 |
| L1 US wrong quote then normal 103 over hours | false | LADDER | c3:2 @103 | 103 | 101 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | false | LADDER | c2:10 @121 | 121 | 103.5 | 0 |
| L4 US wrong quote, its order expires, then normal 103 | false | LADDER | c3:2 @103 | 103 | 101 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | false | LADDER | c2:10 @121 | 121 | 103.5 | 0 |
| L5c control: same without the wrong quote | false | LADDER | c2:10 @121 | 121 | 103.5 | 0 |
| L3 KR wrong quote then normal 70400 over hours | false | LADDER | 0 | 70500 | 68000 | 0 |
| L1 US wrong quote then normal 103 over hours | true | RATCHET | 0 | 103 | 102.12335692618807 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | true | RATCHET | c2:4 @121 | 121 | 118.58 | 1 |
| L4 US wrong quote, its order expires, then normal 103 | true | RATCHET | 0 | 103 | 102.12335692618807 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | true | RATCHET | c2:4 @121 | 121 | 118.58 | 0 |
| L5c control: same without the wrong quote | true | RATCHET | c2:4 @121 | 121 | 118.58 | 0 |
| L3 KR wrong quote then normal 70400 over hours | true | RATCHET | 0 | 70500 | 68000 | 0 |
| L1 US wrong quote then normal 103 over hours | true | LADDER | c3:2 @103 | 103 | 102.12335692618807 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | true | LADDER | c2:10 @121 | 121 | 118.58 | 1 |
| L4 US wrong quote, its order expires, then normal 103 | true | LADDER | c3:2 @103 | 103 | 102.12335692618807 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | true | LADDER | c2:10 @121 | 121 | 118.58 | 0 |
| L5c control: same without the wrong quote | true | LADDER | c2:10 @121 | 121 | 118.58 | 0 |
| L3 KR wrong quote then normal 70400 over hours | true | LADDER | 0 | 70500 | 68000 | 0 |
| U0 control: US all USD | false | RATCHET | 0 | 103 | 80 | 0 |
| U1 US one KRW-tagged 140000 | false | RATCHET | 0 | 103 | 80 | 0 |
| U1 tag-same: US 140000 tagged USD | false | RATCHET | c2:4 @140000 | 140000 | 116 | 0 |
| U2 US one KRW-tagged 140000 as the FIRST observation | false | RATCHET | 0 | 103 | 80 | 0 |
| K0 control: KR all KRW | false | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | false | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | false | RATCHET | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | false | RATCHET | c2:10 @67000 | 70500 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | false | RATCHET | 0 | 100 | 80 | 0 |
| U0 control: US all USD | false | LADDER | c2:2 @103 | 103 | 101 | 0 |
| U1 US one KRW-tagged 140000 | false | LADDER | c3:2 @103 | 103 | 101 | 0 |
| U1 tag-same: US 140000 tagged USD | false | LADDER | c2:10 @140000 | 140000 | 103.5 | 0 |
| U2 US one KRW-tagged 140000 as the FIRST observation | false | LADDER | c2:2 @103 | 103 | 101 | 0 |
| K0 control: KR all KRW | false | LADDER | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | false | LADDER | 0 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | false | LADDER | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | false | LADDER | c2:10 @67000 | 70500 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | false | LADDER | 0 | 100 | 80 | 0 |
| U0 control: US all USD | true | RATCHET | c3:10 @101 | 103 | 102.12335692618807 | 3 |
| U1 US one KRW-tagged 140000 | true | RATCHET | c4:10 @101 | 103 | 102.12335692618807 | 3 |
| U1 tag-same: US 140000 tagged USD | true | RATCHET | c2:4 @140000 | 140000 | 116 | 4 |
| U2 US one KRW-tagged 140000 as the FIRST observation | true | RATCHET | c3:10 @101 | 103 | 102.12335692618807 | 3 |
| K0 control: KR all KRW | true | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | true | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | true | RATCHET | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | true | RATCHET | c2:10 @67000 | 70500 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | true | RATCHET | 0 | 100 | 80 | 0 |
| U0 control: US all USD | true | LADDER | c2:2 @103 | 103 | 101 | 3 |
| U1 US one KRW-tagged 140000 | true | LADDER | c3:2 @103 | 103 | 101 | 3 |
| U1 tag-same: US 140000 tagged USD | true | LADDER | c2:10 @140000 | 140000 | 103.5 | 4 |
| U2 US one KRW-tagged 140000 as the FIRST observation | true | LADDER | c2:2 @103 | 103 | 101 | 3 |
| K0 control: KR all KRW | true | LADDER | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | true | LADDER | 0 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | true | LADDER | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | true | LADDER | c2:10 @67000 | 70500 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | true | LADDER | 0 | 100 | 80 | 0 |

## probe-candidateC3.txt
| 시나리오 | 토글 | 정책 | 매도 발의(주기:수량@가격) | 마지막 hw | 마지막 baseline | 눌림 기록 |
|---|---|---|---|---|---|---|
| L1 US wrong quote then normal 103 over hours | false | RATCHET | 0 | 103 | 80 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | false | RATCHET | c2:4 @121 | 121 | 102.12335692618807 | 0 |
| L4 US wrong quote, its order expires, then normal 103 | false | RATCHET | 0 | 103 | 80 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | false | RATCHET | c2:4 @121 | 121 | 102.12335692618807 | 0 |
| L5c control: same without the wrong quote | false | RATCHET | c2:4 @121 | 121 | 102.12335692618807 | 0 |
| L3 KR wrong quote then normal 70400 over hours | false | RATCHET | 0 | 70500 | 68000 | 0 |
| L1 US wrong quote then normal 103 over hours | false | LADDER | c3:2 @103 | 103 | 101 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | false | LADDER | c2:10 @121 | 121 | 103.5 | 0 |
| L4 US wrong quote, its order expires, then normal 103 | false | LADDER | c3:2 @103 | 103 | 101 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | false | LADDER | c2:10 @121 | 121 | 103.5 | 0 |
| L5c control: same without the wrong quote | false | LADDER | c2:10 @121 | 121 | 103.5 | 0 |
| L3 KR wrong quote then normal 70400 over hours | false | LADDER | 0 | 70500 | 68000 | 0 |
| L1 US wrong quote then normal 103 over hours | true | RATCHET | 0 | 103 | 102.12335692618807 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | true | RATCHET | c2:4 @121 | 121 | 118.58 | 1 |
| L4 US wrong quote, its order expires, then normal 103 | true | RATCHET | 0 | 103 | 102.12335692618807 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | true | RATCHET | c2:4 @121 | 121 | 118.58 | 0 |
| L5c control: same without the wrong quote | true | RATCHET | c2:4 @121 | 121 | 118.58 | 0 |
| L3 KR wrong quote then normal 70400 over hours | true | RATCHET | 0 | 70500 | 68000 | 0 |
| L1 US wrong quote then normal 103 over hours | true | LADDER | c3:2 @103 | 103 | 102.12335692618807 | 0 |
| L2 US pending take-profit, then wrong quote, then normal | true | LADDER | c2:10 @121 | 121 | 118.58 | 1 |
| L4 US wrong quote, its order expires, then normal 103 | true | LADDER | c3:2 @103 | 103 | 102.12335692618807 | 0 |
| L5 US pending take-profit, wrong quote, the take-profit expires, then normal 121 | true | LADDER | c2:10 @121 | 121 | 118.58 | 0 |
| L5c control: same without the wrong quote | true | LADDER | c2:10 @121 | 121 | 118.58 | 0 |
| L3 KR wrong quote then normal 70400 over hours | true | LADDER | 0 | 70500 | 68000 | 0 |
| U0 control: US all USD | false | RATCHET | 0 | 103 | 80 | 0 |
| U1 US one KRW-tagged 140000 | false | RATCHET | 0 | 103 | 80 | 0 |
| U1 tag-same: US 140000 tagged USD | false | RATCHET | c2:4 @140000 | 140000 | 116 | 0 |
| U2 US one KRW-tagged 140000 as the FIRST observation | false | RATCHET | 0 | 103 | 80 | 0 |
| K0 control: KR all KRW | false | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | false | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | false | RATCHET | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | false | RATCHET | 0 | 70000 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | false | RATCHET | 0 | 100 | 80 | 0 |
| U0 control: US all USD | false | LADDER | c2:2 @103 | 103 | 101 | 0 |
| U1 US one KRW-tagged 140000 | false | LADDER | c3:2 @103 | 103 | 101 | 0 |
| U1 tag-same: US 140000 tagged USD | false | LADDER | c2:10 @140000 | 140000 | 103.5 | 0 |
| U2 US one KRW-tagged 140000 as the FIRST observation | false | LADDER | c2:2 @103 | 103 | 101 | 0 |
| K0 control: KR all KRW | false | LADDER | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | false | LADDER | 0 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | false | LADDER | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | false | LADDER | 0 | 70000 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | false | LADDER | 0 | 100 | 80 | 0 |
| U0 control: US all USD | true | RATCHET | c3:10 @101 | 103 | 102.12335692618807 | 3 |
| U1 US one KRW-tagged 140000 | true | RATCHET | c4:10 @101 | 103 | 102.12335692618807 | 3 |
| U1 tag-same: US 140000 tagged USD | true | RATCHET | c2:4 @140000 | 140000 | 116 | 4 |
| U2 US one KRW-tagged 140000 as the FIRST observation | true | RATCHET | c3:10 @101 | 103 | 102.12335692618807 | 3 |
| K0 control: KR all KRW | true | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | true | RATCHET | 0 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | true | RATCHET | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | true | RATCHET | 0 | 70000 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | true | RATCHET | 0 | 100 | 80 | 0 |
| U0 control: US all USD | true | LADDER | c2:2 @103 | 103 | 101 | 3 |
| U1 US one KRW-tagged 140000 | true | LADDER | c3:2 @103 | 103 | 101 | 3 |
| U1 tag-same: US 140000 tagged USD | true | LADDER | c2:10 @140000 | 140000 | 103.5 | 4 |
| U2 US one KRW-tagged 140000 as the FIRST observation | true | LADDER | c2:2 @103 | 103 | 101 | 3 |
| K0 control: KR all KRW | true | LADDER | 0 | 70500 | 68000 | 0 |
| K1 KR one USD-tagged 50.2 | true | LADDER | 0 | 70500 | 68000 | 0 |
| K1 tag-same: KR 50.2 tagged KRW | true | LADDER | c2:10 @50.2 | 70500 | 68000 | 0 |
| K2 KR normal price with empty currency | true | LADDER | 0 | 70000 | 68000 | 0 |
| U3 US normal price with unknown currency EUR | true | LADDER | 0 | 100 | 80 | 0 |

