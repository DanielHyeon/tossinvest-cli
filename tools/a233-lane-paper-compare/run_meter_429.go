package main

// run_meter_429.go 는 공식 API 의 첫 429 응답이 무엇이었는지를 전송 계측 줄에 남김(design D10 188).
// 왜: 2026-12-29 · 2026-12-30 의 429 두 번은 Remaining 이 남은 채로 왔고, 어느 한도였는지 가를 값(오류 코드 · Retry-After)을 도구가 버렸음.
// 판정 입력이 아님 — 멈춤 동작은 그대로이고 run 출력의 계측 줄에만 실림. 본문 · 헤더의 원문은 싣지 않음(숫자와 모양이 맞는 코드 이름만).

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

// meter429BodyMax 는 오류 코드를 찾으려고 엿보는 본문의 상한임(명세의 오류 봉투는 수백 바이트).
const meter429BodyMax = 4 << 10

// meter429Code 는 그대로 실어도 되는 오류 코드의 모양임(명세의 코드는 rate-limit-exceeded 처럼 소문자 · 숫자 · 붙임표).
var meter429Code = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// note429 는 첫 429 응답을 적음. 엿본 본문은 되돌려 놓아 공식 클라이언트가 처음부터 다시 읽음 — 읽다 끊긴 실패도 그쪽에 그대로 전해짐.
func (m *callMeter) note429(resp *http.Response, at time.Time) {
	if m.first429 != "" {
		return // 실행을 멈추게 한 응답은 첫 번째임
	}
	head, err := io.ReadAll(io.LimitReader(resp.Body, meter429BodyMax))
	rest := io.Reader(resp.Body)
	if err != nil {
		rest = meter429Err{err} // 표준 HTTP/1 전송은 취소 · 시간 초과 오류를 첫 읽기에만 줌 — 다시 읽지 않고 받은 오류를 넘김
	}
	resp.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(head), rest), resp.Body}
	num := func(name string) string {
		v := resp.Header.Values(name)
		if len(v) == 0 {
			return "없음"
		}
		if n, err := strconv.Atoi(v[0]); err == nil && n >= 0 && len(v) == 1 {
			return strconv.Itoa(n)
		}
		return "못 읽음"
	}
	m.first429 = fmt.Sprintf("%s KST · code %s · Retry-After %s · limit %s · remaining %s · reset %s",
		at.In(kst).Format(time.DateTime), meter429CodeOf(head), num("Retry-After"),
		num("X-RateLimit-Limit"), num("X-RateLimit-Remaining"), num("X-RateLimit-Reset"))
}

// meter429Err 는 본문을 엿보다 받은 오류를 그대로 내는 Reader 임.
type meter429Err struct{ err error }

func (e meter429Err) Read([]byte) (int, error) { return 0, e.err }

// meter429CodeOf 는 오류 봉투({"error":{"code":…}})의 코드 이름임. 봉투인데 코드가 비었으면 「없음」, 봉투가 아니거나 모양이 다르면 「못 읽음」 — 앞단이 HTML 로 답한 경우도 여기로 옴.
func meter429CodeOf(body []byte) string {
	var env struct {
		Error *struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	switch err := json.Unmarshal(body, &env); {
	case err != nil || env.Error == nil:
		return "못 읽음"
	case env.Error.Code == "":
		return "없음"
	case !meter429Code.MatchString(env.Error.Code):
		return "못 읽음"
	}
	return env.Error.Code
}
