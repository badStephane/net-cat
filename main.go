package main

import (
	"netcat/pkg"
	"os"
)

func main() {
	pkg.RunServer(os.Args)
}
