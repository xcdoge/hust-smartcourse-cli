package main

import (
	"os"
	"testing"
)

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

func TestSaveLogin2FAChallenge(t *testing.T) {
	old := stateDir
	stateDir = t.TempDir()
	t.Cleanup(func() { stateDir = old })

	j := NewJar()
	j.Restore(map[string]map[string]string{"smartcourse.hust.edu.cn": {"_uid": "1"}})
	saveLogin2FAChallenge(newClient(j), "lt-value", "execution-value", "1234")
	for _, name := range []string{"login-2fa.json", "login-2fa-cookies.json"} {
		if _, err := os.Stat(statePath(name)); err != nil {
			t.Errorf("%s 未按 stateLayout 写入：%v", name, err)
		}
	}
	j2 := NewJar()
	if err := j2.LoadAs("login-2fa-cookies.json"); err != nil {
		t.Fatal(err)
	}
	if j2.UID() != "1" {
		t.Errorf("2FA 挑战 cookie 未保存，UID=%q", j2.UID())
	}
}
