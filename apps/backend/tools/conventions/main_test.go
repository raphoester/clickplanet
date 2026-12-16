package main

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestSetAndTransactionRules(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), conventions, "example")
}
