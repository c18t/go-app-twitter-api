package main

import "github.com/c18t/go-app-twitter-api/gatapi/cmd"

// version is set via ldflags at build time.
var version string

func main() {
	cmd.Execute(version)
}
