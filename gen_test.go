package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerate(t *testing.T) {
	g := Generator{
		ConfigPath: "config.json.example",
		OutputPath: "example.pdf",
	}
	err := g.Generate()

	assert.NoError(t, err)
	assert.FileExists(t, g.OutputPath)
}
