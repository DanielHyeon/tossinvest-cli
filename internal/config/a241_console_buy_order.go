package config

// a241_console_buy_order.go — 콘솔 지정가 매수(change a241 L3)의 운영 설정 읽기.
//
// 설정은 둘뿐이고 둘 다 닫힌 쪽이 기본값임(design D6-1 · D6-2):
//
//	console.buy_order.enabled        bool      기본 false — 켜는 것은 사람(안전 불변식 7), 운영 설정 파일로만
//	console.buy_order.allowed_peers  []string  기본 빈 목록 = 루프백만 — 정확한 IP(CIDR 아님)
//
// 쓰기 함수는 두지 않음: 콘솔 화면에 이 설정을 바꾸는 control 이 없어야 하므로(spec console-pre-buy-order) 저장 경로 자체가 없음.
// 파일 전체 load() 와 따로 읽는 이유: rawFile 은 모르는 키를 버리므로 기존 load() 를 고치지 않고 이 블록만 읽음
// (기존 함수 본문 편집 0 — LoadRawNotifications 관례).

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// ConsoleBuyOrder 는 console.buy_order 블록임.
type ConsoleBuyOrder struct {
	Enabled      bool
	AllowedPeers []string
}

// LoadConsoleBuyOrder 는 console.buy_order 블록을 적힌 그대로 읽음.
// 파일 없음 = 영값(꺼짐 · 빈 목록) · 오류 없음. 형식이 틀리면 오류 — 호출자는 오류를 꺼짐으로 다뤄야 함(모르고 켜지 않음).
func (s *Service) LoadConsoleBuyOrder() (ConsoleBuyOrder, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return ConsoleBuyOrder{}, nil
	}
	if err != nil {
		return ConsoleBuyOrder{}, err
	}
	var doc struct {
		Console struct {
			BuyOrder struct {
				Enabled      *bool    `json:"enabled"`
				AllowedPeers []string `json:"allowed_peers"`
			} `json:"buy_order"`
		} `json:"console"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return ConsoleBuyOrder{}, fmt.Errorf("config: parsing %s: %w", s.path, err)
	}
	raw := doc.Console.BuyOrder
	out := ConsoleBuyOrder{AllowedPeers: append([]string(nil), raw.AllowedPeers...)}
	if raw.Enabled != nil {
		out.Enabled = *raw.Enabled
	}
	return out, nil
}
