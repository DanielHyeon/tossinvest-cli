//go:build ignore

package main

// Manager 일회용: 저장소 밖 수집 파일의 감사의견 행을 도구 판정에 넣어 회사별 판정 · 기수 묶음 수 · 「기수 미상 단일 묶음 구제」 여부를 저장소 밖 파일에 씀(호출 0).
import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestZZW3ca8Real(t *testing.T) {
	in, out := os.Getenv("W3CA8_IN"), os.Getenv("W3CA8_OUT")
	if in == "" || out == "" {
		t.Skip("no input")
	}
	f, err := os.Open(in)
	if err != nil {
		t.Fatal("open")
	}
	defer f.Close()
	type line struct {
		Corp   string     `json:"corp"`
		Result string     `json:"result"`
		Audit  *DartAudit `json:"audit"`
	}
	last, order := map[string]line{}, []string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var l line
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			t.Fatal("json")
		}
		if _, ok := last[l.Corp]; !ok {
			order = append(order, l.Corp)
		}
		last[l.Corp] = l
	}
	w, err := os.OpenFile(out, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal("out")
	}
	defer w.Close()
	cnt, grp := map[string]int{}, map[int]int{}
	rescued, unreadableMulti, biggerNonCurrent := 0, 0, 0
	for _, c := range order {
		l := last[c]
		if l.Result != "ok" || l.Audit == nil {
			continue
		}
		v := dartAuditCurrentVerdict(*l.Audit)
		_, groups, ok := dartAuditLatest(l.Audit.Rows)
		if !ok {
			groups = -1
			unreadableMulti++
		}
		// 계수(D10 101 결정 1): 당기 라벨이 한 종류인데 그 라벨의 기수를 못 읽는 회사
		labels, anyUnread := map[string]bool{}, false
		curMax, haveCur := 0, false
		for _, r := range l.Audit.Rows {
			if dartAuditIsCurrent(r.Period) {
				labels[dartAuditSquash(r.Period)] = true
				k, kok := dartAuditPeriodKey(r.Period)
				if !kok {
					anyUnread = true
				} else if !k.year && (!haveCur || k.n > curMax) {
					curMax, haveCur = k.n, true
				}
			}
		}
		resc := len(labels) == 1 && anyUnread
		if resc {
			rescued++
		}
		// 당기 표지가 없는 행의 기 번호가 당기 행의 가장 큰 기 번호보다 큰 회사(구현자 리뷰 ⑩-3)
		bigger := false
		for _, r := range l.Audit.Rows {
			if !dartAuditIsCurrent(r.Period) && haveCur {
				if k, kok := dartAuditPeriodKey(r.Period); kok && !k.year && k.n > curMax {
					bigger = true
				}
			}
		}
		if bigger {
			biggerNonCurrent++
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%v\t%v\n", c, v.Outcome, v.Unconfirmed, groups, resc, bigger)
		cnt[string(v.Outcome)+"|"+v.Unconfirmed]++
		grp[groups]++
	}
	t.Logf("W3CA8 counts: %v", cnt)
	t.Logf("W3CA8 groups: %v", grp)
	t.Logf("W3CA8 rescued(single label kind, term unreadable): %d · unreadable(multi): %d · non-current row with bigger term: %d", rescued, unreadableMulti, biggerNonCurrent)
}
