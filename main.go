package main

import (
	"strings"

	"golang.org/x/net/html"
)

func main() {
	html.Parse(strings.NewReader(strings.Repeat("<template>", 100000)))
}

