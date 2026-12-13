package main

import (
	"fmt"
	"log"
	"time"
)

func main() {
	g := Generator{
		ConfigPath: "config.json",
		OutputPath: fmt.Sprintf("out_%s.pdf", time.Now().Format("20060102")),
	}
	if err := g.Generate(); err != nil {
		log.Fatalf("generating PDF: %v", err)
	}
}
