package install

import (
	"os"
	"testing"
)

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

func TestTestDatabaseWhenLocked(t *testing.T) {
	_ = os.WriteFile("install.lock", []byte(`{"version":"1.0.0"}`), 0644)
	defer os.Remove("install.lock")

	_, err := TestDatabase("127.0.0.1", "3306", "root", "wrongpass", "varxs")
	if err == nil {
		t.Fatalf("expected error when testing DB on locked installation")
	}
}
