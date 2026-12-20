package main

import "os"

// main 은 명령 분기(cli.go)로 넘김.
func main() {
	os.Exit(cli(os.Args[1:], os.Stdout, os.Stderr))
}
