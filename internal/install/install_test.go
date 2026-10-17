package install

import (
	"os"
	"strings"
	"testing"
)

func TestCheckEnvironment(t *testing.T) {
	env := CheckEnvironment()
	if env["os"] == "" {
		t.Fatalf("expected non-empty os, got %v", env["os"])
	}
	if env["goVersion"] == "" {
		t.Fatalf("expected non-empty goVersion, got %v", env["goVersion"])
	}
	if env["writable"] != true {
		t.Fatalf("expected current directory to be writable")
	}
}

func TestIsInstalledLockDetection(t *testing.T) {
	// 确保测试环境未锁定
	_ = os.Remove("install.lock")
	_ = os.Remove(".installed")
	os.Setenv("INSTALLED", "false")

	if IsInstalled() {
		t.Errorf("expected IsInstalled() to be false when no lock file exists")
	}

	// 创建临时测试锁
	err := os.WriteFile("install.lock", []byte(`{"version":"1.0.0"}`), 0644)
	if err != nil {
		t.Fatalf("failed to create install.lock: %v", err)
	}
	defer os.Remove("install.lock")

	if !IsInstalled() {
		t.Errorf("expected IsInstalled() to be true when install.lock exists")
	}
}

func TestHashPasswordScrypt(t *testing.T) {
	plain := "TestAdminPassword123"
	hash, err := hashPasswordScrypt(plain)
	if err != nil {
		t.Fatalf("hashPasswordScrypt returned error: %v", err)
	}

	if !strings.HasPrefix(hash, "$scrypt$16384$8$1$") {
		t.Fatalf("expected hash to start with $scrypt$16384$8$1$, got %s", hash)
	}
}
