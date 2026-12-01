package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kopecmaciej/vi-mongo/internal/util"
	"gopkg.in/yaml.v3"
)

func setupTestConfig(t *testing.T) (string, func()) {
	t.Helper()

	tmpDir, err := os.MkdirTemp("", "vi-mongo-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}

	configPath := filepath.Join(tmpDir, "test-config.yaml")

	cleanup := func() {
		_ = os.RemoveAll(tmpDir)
	}

	return configPath, cleanup
}

func TestLoadConfigWithVersion_CustomPath(t *testing.T) {
	configPath, cleanup := setupTestConfig(t)
	defer cleanup()

	cfg, err := LoadConfigWithVersion("1.0.0", configPath)
	if err != nil {
		t.Fatalf("LoadConfigWithVersion failed: %v", err)
	}

	if cfg == nil {
		t.Fatal("Expected non-nil config")
	}

	if cfg.ConfigPath != configPath {
		t.Errorf("Expected ConfigPath %s, got %s", configPath, cfg.ConfigPath)
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Error("Expected config file to be created")
	}
}

func TestLoadConfigWithVersion_CustomPath_ExistingFile(t *testing.T) {
	configPath, cleanup := setupTestConfig(t)
	defer cleanup()

	customConfig := &Config{
		Version: "0.9.0",
		Log: LogConfig{
			Path:        "/custom/log/path.log",
			Level:       "debug",
			PrettyPrint: false,
		},
		ShowConnectionPage: false,
		ShowWelcomePage:    false,
	}

	data, err := yaml.Marshal(customConfig)
	if err != nil {
		t.Fatalf("Failed to marshal config: %v", err)
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		t.Fatalf("Failed to write config file: %v", err)
	}

	cfg, err := LoadConfigWithVersion("1.0.0", configPath)
	if err != nil {
		t.Fatalf("LoadConfigWithVersion failed: %v", err)
	}

	if cfg.Log.Path != "/custom/log/path.log" {
		t.Errorf("Expected log path /custom/log/path.log, got %s", cfg.Log.Path)
	}

	if cfg.Log.Level != "debug" {
		t.Errorf("Expected log level debug, got %s", cfg.Log.Level)
	}

	if cfg.ShowConnectionPage != false {
		t.Error("Expected ShowConnectionPage to be false")
	}

	if cfg.ConfigPath != configPath {
		t.Errorf("Expected ConfigPath %s, got %s", configPath, cfg.ConfigPath)
	}
}

func TestUpdateConfig_CustomPath(t *testing.T) {
	configPath, cleanup := setupTestConfig(t)
	defer cleanup()

	cfg, err := LoadConfigWithVersion("1.0.0", configPath)
	if err != nil {
		t.Fatalf("LoadConfigWithVersion failed: %v", err)
	}

	cfg.ShowWelcomePage = false
	cfg.ShowConnectionPage = false
	cfg.Log.Level = "warn"
	cfg.HistoryLimit = 20

	if err := cfg.UpdateConfig(); err != nil {
		t.Fatalf("UpdateConfig failed: %v", err)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	var savedConfig Config
	if err := yaml.Unmarshal(data, &savedConfig); err != nil {
		t.Fatalf("Failed to unmarshal config: %v", err)
	}

	if savedConfig.ShowWelcomePage != false {
		t.Error("Expected ShowWelcomePage to be false in saved config")
	}

	if savedConfig.ShowConnectionPage != false {
		t.Error("Expected ShowConnectionPage to be false in saved config")
	}

	if savedConfig.HistoryLimit != 20 {
		t.Errorf("Expected HistoryLimit to be 20 in saved config, got %d", savedConfig.HistoryLimit)
	}

	if savedConfig.Log.Level != "warn" {
		t.Errorf("Expected log level warn in saved config, got %s", savedConfig.Log.Level)
	}
}

func TestAddConnection_CustomPath(t *testing.T) {
	configPath, cleanup := setupTestConfig(t)
	defer cleanup()

	cfg, err := LoadConfigWithVersion("1.0.0", configPath)
	if err != nil {
		t.Fatalf("LoadConfigWithVersion failed: %v", err)
	}

	mongoConfig := &MongoConfig{
		Name:     "test-connection",
		Host:     "localhost",
		Port:     27017,
		Database: "testdb",
		Username: "testuser",
		Password: "testpass",
	}

	if err := cfg.AddConnection(mongoConfig); err != nil {
		t.Fatalf("AddConnection failed: %v", err)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	var savedConfig Config
	if err := yaml.Unmarshal(data, &savedConfig); err != nil {
		t.Fatalf("Failed to unmarshal config: %v", err)
	}

	if len(savedConfig.Connections) != 1 {
		t.Fatalf("Expected 1 connection, got %d", len(savedConfig.Connections))
	}

	if savedConfig.Connections[0].Name != "test-connection" {
		t.Errorf("Expected connection name test-connection, got %s", savedConfig.Connections[0].Name)
	}

	if savedConfig.Connections[0].Host != "localhost" {
		t.Errorf("Expected host localhost, got %s", savedConfig.Connections[0].Host)
	}
}

func TestSetCurrentConnection_CustomPath(t *testing.T) {
	configPath, cleanup := setupTestConfig(t)
	defer cleanup()

	cfg, err := LoadConfigWithVersion("1.0.0", configPath)
	if err != nil {
		t.Fatalf("LoadConfigWithVersion failed: %v", err)
	}

	mongoConfig := &MongoConfig{
		Name: "test-connection",
		Host: "localhost",
		Port: 27017,
	}

	if err := cfg.AddConnection(mongoConfig); err != nil {
		t.Fatalf("AddConnection failed: %v", err)
	}

	if err := cfg.SetCurrentConnection("test-connection"); err != nil {
		t.Fatalf("SetCurrentConnection failed: %v", err)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	var savedConfig Config
	if err := yaml.Unmarshal(data, &savedConfig); err != nil {
		t.Fatalf("Failed to unmarshal config: %v", err)
	}

	if savedConfig.CurrentConnection != "test-connection" {
		t.Errorf("Expected current connection test-connection, got %s", savedConfig.CurrentConnection)
	}
}

func TestUpdateConnection_CustomPath(t *testing.T) {
	configPath, cleanup := setupTestConfig(t)
	defer cleanup()

	cfg, err := LoadConfigWithVersion("1.0.0", configPath)
	if err != nil {
		t.Fatalf("LoadConfigWithVersion failed: %v", err)
	}

	mongoConfig := &MongoConfig{
		Name: "test-connection",
		Host: "localhost",
		Port: 27017,
	}

	if err := cfg.AddConnection(mongoConfig); err != nil {
		t.Fatalf("AddConnection failed: %v", err)
	}

	updatedConfig := &MongoConfig{
		Name: "test-connection",
		Host: "remote-host",
		Port: 27018,
	}

	if err := cfg.UpdateConnection("test-connection", updatedConfig); err != nil {
		t.Fatalf("UpdateConnection failed: %v", err)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	var savedConfig Config
	if err := yaml.Unmarshal(data, &savedConfig); err != nil {
		t.Fatalf("Failed to unmarshal config: %v", err)
	}

	if len(savedConfig.Connections) != 1 {
		t.Fatalf("Expected 1 connection, got %d", len(savedConfig.Connections))
	}

	if savedConfig.Connections[0].Host != "remote-host" {
		t.Errorf("Expected host remote-host, got %s", savedConfig.Connections[0].Host)
	}

	if savedConfig.Connections[0].Port != 27018 {
		t.Errorf("Expected port 27018, got %d", savedConfig.Connections[0].Port)
	}
}

func TestReadOnlyOptionRoundTrip(t *testing.T) {
	readOnly := true
	cfg := &Config{}
	cfg.loadDefaults("1.0.0")

	err := cfg.AddConnection(&MongoConfig{
		Name:    "prod",
		Host:    "localhost",
		Port:    27017,
		Options: MongoOptions{ReadOnly: &readOnly},
	})
	if err != nil {
		t.Fatalf("AddConnection failed: %v", err)
	}

	conn, err := cfg.GetConnectionByName("prod")
	if err != nil {
		t.Fatalf("GetConnectionByName failed: %v", err)
	}
	if !*conn.GetOptions().ReadOnly {
		t.Error("Expected read-only connection to stay read-only")
	}

	plain := &MongoConfig{Name: "dev"}
	if *plain.GetOptions().ReadOnly {
		t.Error("Expected connections without the option to be writable")
	}
}

func TestGetUri_PasswordFromEnv(t *testing.T) {
	t.Setenv("VI_MONGO_TEST_PASS", "s3cret")
	m := &MongoConfig{Host: "h", Port: 27017, Username: "u", Password: "${VI_MONGO_TEST_PASS}"}
	if got, want := m.GetUri(), "mongodb://u:s3cret@h:27017/"; got != want {
		t.Errorf("GetUri() = %s, want %s", got, want)
	}
}

func TestGetUri_PasswordFromEnvIsEscaped(t *testing.T) {
	t.Setenv("VI_MONGO_TEST_PASS", "p@ss/w:rd +?#")
	m := &MongoConfig{Host: "h", Port: 1, Username: "u", Password: "${VI_MONGO_TEST_PASS}"}
	if got, want := m.GetUri(), "mongodb://u:p%40ss%2Fw%3Ard%20%2B%3F%23@h:1/"; got != want {
		t.Errorf("GetUri() = %s, want %s", got, want)
	}
}

func TestGetUri_UriPasswordFromEnv(t *testing.T) {
	t.Setenv("VI_MONGO_TEST_PASS", "s3cret")
	cases := map[string]string{
		"mongodb://root:${VI_MONGO_TEST_PASS}@h:27018/db?authSource=admin": "mongodb://root:s3cret@h:27018/db?authSource=admin",
		"mongodb://root:${VI_MONGO_TEST_PASS}@h1:1,h2:2/db":                "mongodb://root:s3cret@h1:1,h2:2/db",
		"mongodb://root:$VI_MONGO_TEST_PASS@h:27018/db":                    "mongodb://root:$VI_MONGO_TEST_PASS@h:27018/db",
		"mongodb://root:pa${VI_MONGO_TEST_PASS}@h:27018/db":                "mongodb://root:pa${VI_MONGO_TEST_PASS}@h:27018/db",
		"mongodb://h:27018/db?x=${VI_MONGO_TEST_PASS}@y":                   "mongodb://h:27018/db?x=${VI_MONGO_TEST_PASS}@y",
	}
	for in, want := range cases {
		if got := (&MongoConfig{Uri: in}).GetUri(); got != want {
			t.Errorf("GetUri(%s) = %s, want %s", in, got, want)
		}
	}
}

func TestGetSafeUri_EnvVarShownPasswordMasked(t *testing.T) {
	cases := map[*MongoConfig]string{
		{Uri: "mongodb://root:${VI_MONGO_TEST_PASS}@h:27018/db"}:               "mongodb://root:${VI_MONGO_TEST_PASS}@h:27018/db",
		{Uri: "mongodb://root:s3cret@h:27018/db"}:                              "mongodb://root:********@h:27018/db",
		{Host: "h", Port: 1, Username: "u", Password: "${VI_MONGO_TEST_PASS}"}: "mongodb://u:${VI_MONGO_TEST_PASS}@h:1/",
		{Host: "h", Port: 1, Username: "u", Password: "$ecr3t!"}:               "mongodb://u:********@h:1/",
	}
	for m, want := range cases {
		if got := m.GetSafeUri(); got != want {
			t.Errorf("GetSafeUri() = %s, want %s", got, want)
		}
	}
}

func TestCheckEnvVars(t *testing.T) {
	t.Setenv("VI_MONGO_TEST_URI", "mongodb://h")
	ok := []*MongoConfig{
		{Uri: "$VI_MONGO_TEST_URI"},
		{Host: "h", Username: "u", Password: "$UNSET_VI_MONGO_VAR"}, // literal password
	}
	for _, m := range ok {
		if err := m.CheckEnvVars(); err != nil {
			t.Errorf("CheckEnvVars(%+v) = %v, want nil", m, err)
		}
	}
	missing := []*MongoConfig{
		{Uri: "${UNSET_VI_MONGO_VAR}"},
		{Host: "h", Username: "u", Password: "${UNSET_VI_MONGO_VAR}"},
		{Uri: "mongodb://u:${UNSET_VI_MONGO_VAR}@h/db"},
	}
	for _, m := range missing {
		err := m.CheckEnvVars()
		if err == nil || !strings.Contains(err.Error(), "UNSET_VI_MONGO_VAR is not set") {
			t.Errorf("CheckEnvVars(%+v) = %v, want missing var error", m, err)
		}
	}
}

func TestPasswordEnvVarSkipsEncryption(t *testing.T) {
	key, err := util.GenerateEncryptionKey()
	if err != nil {
		t.Fatal(err)
	}
	old := EncryptionKey
	EncryptionKey = key
	t.Cleanup(func() { EncryptionKey = old })

	cfg := &Config{Connections: []MongoConfig{{Name: "c", Password: "${UNSET_VI_MONGO_VAR}"}}}
	conn, err := cfg.GetConnectionByName("c")
	if err != nil {
		t.Fatal(err)
	}
	if conn.Password != "${UNSET_VI_MONGO_VAR}" {
		t.Errorf("Password = %q, want it untouched", conn.Password)
	}
	if PasswordEnvVar("$ecr3t") != "" || PasswordEnvVar("$UNSET_VI_MONGO_VAR") != "" || PasswordEnvVar("${UNSET_VI_MONGO_VAR}") != "UNSET_VI_MONGO_VAR" {
		t.Error("PasswordEnvVar must only match ${VAR}")
	}
}

func TestGetUri_AuthSource(t *testing.T) {
	m := &MongoConfig{Host: "h", Port: 27017, Database: "testdb", Username: "u", Password: "p", AuthSource: "admin"}
	if got, want := m.GetUri(), "mongodb://u:p@h:27017/testdb?authSource=admin"; got != want {
		t.Errorf("GetUri() = %s, want %s", got, want)
	}
}
