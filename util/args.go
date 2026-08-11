package util

import (
	"flag"
	"os"
)

func ParseArgs() int {
	var http_version int
	flag.IntVar(&http_version, "http-version", 1, "http version (1 or 2)")
	flag.Parse()

	if http_version != 1 && http_version != 2 {
		flag.Usage()
		os.Exit(1)
	}

	return http_version
}
