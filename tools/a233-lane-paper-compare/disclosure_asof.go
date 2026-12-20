package main

// disclosure_asof.go 는 공시 판정일(as-of)을 정함(design D10 46).
// US(EDGAR `filed` · `filingDate` 는 ET 날짜) = 실행 시각을 America/New_York 로 옮긴 날짜, KR(OpenDART `rcept_dt`) = Asia/Seoul 날짜.
// 판정은 「접수일 ≤ 판정일」(당일 포함) — parseEdgarFacts · edgarForm4Input 이 이 날짜를 받음.
// KR 정기보고서는 접수일이 응답에 없어 접수번호 날짜로 가름 — 값 문서는 「접수번호 날짜 < 판정일」, 제동 문서는 「≤」(assemble_lanea.go krFiledBefore · krFiledOnOrBefore, D10 151).

import (
	"fmt"
	"time"
	_ "time/tzdata" // 시스템 zoneinfo 가 없는 이미지에서도 같은 판정(서머타임 포함)이 나오게 내장함
)

// disclosureAsOf 는 그룹의 판정일(YYYY-MM-DD)임. now 는 호출자가 주입함(시계를 읽지 않음).
func disclosureAsOf(group string, now time.Time) (string, error) {
	var zone string
	switch group {
	case discGroupEDGAR:
		zone = "America/New_York"
	case discGroupDART:
		zone = "Asia/Seoul"
	default:
		return "", fmt.Errorf("a233: as-of group %q", group)
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return "", fmt.Errorf("a233: as-of zone %s: %w", zone, err)
	}
	return now.In(loc).Format("2006-01-02"), nil
}
