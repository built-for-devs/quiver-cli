package main

import (
	"os"

	"github.com/built-for-devs/quiver-cli/cmd"
)

func main() {
	os.Exit(cmd.Execute())
}
