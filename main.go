package main

import (
	"os"
)

func main() {
	os.Args = append([]string{"cloudquantbot"}, os.Args...)
	os.Exec("cmd/main.go", os.Args, os.Environ())
}
