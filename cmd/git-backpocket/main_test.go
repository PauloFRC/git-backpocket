package main

import (
	"testing"

	"github.com/rogpeppe/go-internal/testscript"

	"github.com/PauloFRC/git-backpocket/internal/bpktest"
)

func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){
		"git-backpocket": main,
		"gh":             bpktest.FailGH,
	})
}

func TestScript(t *testing.T) {
	testscript.Run(t, bpktest.Params("testdata/script"))
}
