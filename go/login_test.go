package main

import "testing"

func TestHasUsableCreds(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })

	if hasUsableCreds() {
		t.Fatal("空 state 下不应有可用凭据")
	}
	if err := saveCreds("202600000", "secret"); err != nil {
		t.Fatal(err)
	}
	if !hasUsableCreds() {
		t.Fatal("保存凭据后应识别为可用")
	}
}
