package main

import (
	"fmt"
	"os"
)

// 명령(run·report·self-test)은 다음 로트에서 붙임. 지금은 빌드 가능한 진입점만 둠.
func main() {
	fmt.Fprintln(os.Stderr, "a233-lane-paper-compare: 아직 명령이 없음")
	os.Exit(2)
}
