package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/kopecmaciej/vi-mongo/internal/build"
	"github.com/kopecmaciej/vi-mongo/internal/util"
	"github.com/rs/zerolog/log"
	"gopkg.in/yaml.v3"
)

const (
	ConfigFile = "config.yaml"
	FileMode   = 0600
)

var LogPath = filepath.Join(os.TempDir(), "vi-mongo.log")

var (
	EncryptionKey = ""
)

type MongoOptions struct {
	AlwaysConfirmActions  *bool  `yaml:"alwaysConfirmActions,omitempty"`
	ReadOnly              *bool  `yaml:"readOnly,omitempty"`
	AuthorizedDatabases   *bool  `yaml:"authorizedDatabases,omitempty"`
	AuthorizedCollections *bool  `yaml:"authorizedCollections,omitempty"`
	Limit                 *int64 `yaml:"limit,omitempty"`
}

type MongoConfig struct {
	Uri      string `yaml:"url"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Database string `yaml:"database"`
	// AuthSource overrides the auth DB, which otherwise defaults to Database
	AuthSource string       `yaml:"authSource,omitempty"`
	Username   string       `yaml:"username"`
	Password   string       `yaml:"password"`
	Name       string       `yaml:"name"`
	Timeout    int          `yaml:"timeout"`
	Options    MongoOptions `yaml:"options"`
}

type LogConfig struct {
	Path        string `yaml:"path"`
	Level       string `yaml:"level"`
	PrettyPrint bool   `yaml:"prettyPrint"`
}

type EditorConfig struct {
	Command string `yaml:"command"`
	Env     string `yaml:"env"`
}

type StylesConfig struct {
	BetterSymbols bool   `yaml:"betterSymbols"`
	CurrentStyle  string `yaml:"currentStyle"`
}

type UIConfig struct {
	DatabasePanelWidth int `yaml:"databasePanelWidth,omitempty"`
}

type Config struct {
	Version            string        `yaml:"version"`
	Log                LogConfig     `yaml:"log"`
	Editor             EditorConfig  `yaml:"editor"`
	UI                 UIConfig      `yaml:"ui"`
	ShowConnectionPage bool          `yaml:"showConnectionPage"`
	ShowWelcomePage    bool          `yaml:"showWelcomePage"`
	CurrentConnection  string        `yaml:"currentConnection"`
	Connections        []MongoConfig `yaml:"connections"`
	Styles             StylesConfig  `yaml:"styles"`
	EncryptionKeyPath  *string       `yaml:"encryptionKeyPath,omitempty"`
	JumpInto           string        `yaml:"-"`
	ConfigPath         string        `yaml:"-"`
	HistoryLimit       int           `yaml:"historyLimit,omitempty"`
}

// LoadConfig loads the config file or create if not exists
func LoadConfig() (*Config, error) {
	return LoadConfigWithVersion(build.Version, "")
}

func LoadConfigWithVersion(version string, customPath string) (*Config, error) {
	defaultConfig := &Config{}
	defaultConfig.loadDefaults(version)

	var configPath string
	var err error

	if customPath != "" {
		configPath = customPath
	} else {
		configPath, err = GetConfigPath()
		if err != nil {
			return nil, err
		}
	}

	defaultConfig.ConfigPath = configPath

	cfg, err := util.LoadConfigFile(defaultConfig, configPath)
	if err != nil {
		return nil, err
	}

	cfg.ConfigPath = configPath

	return cfg, nil
}

func (c *Config) loadDefaults(version string) {
	c.Version = version
	c.Log = LogConfig{
		Path:        LogPath,
		Level:       "info",
		PrettyPrint: true,
	}
	c.Editor = EditorConfig{
		Command: "",
		Env:     "EDITOR",
	}
	c.UI = UIConfig{
		DatabasePanelWidth: 30,
	}
	c.Styles = StylesConfig{
		BetterSymbols: true,
		CurrentStyle:  "default.yaml",
	}
	c.ShowConnectionPage = true
	c.ShowWelcomePage = true
	c.HistoryLimit = 10
}

func GetConfigPath() (string, error) {
	configPath, err := util.GetConfigDir()
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s/%s", configPath, ConfigFile), nil
}

// GetCurrentConfigPath returns the config path changed or if not set - default
func (c *Config) GetCurrentConfigPath() (string, error) {
	if c.ConfigPath != "" {
		return c.ConfigPath, nil
	}
	return GetConfigPath()
}

// UpdateConfig updates the config file with the new settings
func (c *Config) UpdateConfig() error {
	updatedConfig, err := yaml.Marshal(c)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal config")
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	configPath, err := c.GetCurrentConfigPath()
	if err != nil {
		return err
	}

	if err := os.WriteFile(configPath, updatedConfig, FileMode); err != nil {
		log.Error().Err(err).Msg("Failed to write config file")
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// GetEditorCmd returns the editor command from the config file
func (c *Config) GetEditorCmd() (string, error) {
	if c.Editor.Env == "" && c.Editor.Command == "" {
		return "", fmt.Errorf("editor not set")
	}
	if c.Editor.Command != "" {
		return c.Editor.Command, nil
	}

	return os.Getenv(c.Editor.Env), nil
}

// SetCurrentConnection sets the current connection in the config file
func (c *Config) SetCurrentConnection(name string) error {
	c.CurrentConnection = name

	updatedConfig, err := yaml.Marshal(c)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal config")
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	configPath, err := c.GetCurrentConfigPath()
	if err != nil {
		return err
	}

	if err := os.WriteFile(configPath, updatedConfig, FileMode); err != nil {
		log.Error().Err(err).Msg("Failed to write config file")
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// GetCurrentConnection gets the current connection from the config file
func (c *Config) GetCurrentConnection() *MongoConfig {
	for _, connection := range c.Connections {
		if connection.Name == c.CurrentConnection {
			return &connection
		}
	}

	return nil
}

// AddConnection adds a MongoDB connection to the config file
func (c *Config) AddConnection(mongoConfig *MongoConfig) error {
	log.Info().Msgf("Adding connection: %s", mongoConfig.Name)
	if c.Connections == nil {
		c.Connections = []MongoConfig{}
	}
	for _, connection := range c.Connections {
		if connection.Name == mongoConfig.Name {
			return fmt.Errorf("connection with name %s already exists", mongoConfig.Name)
		}
	}

	if EncryptionKey != "" && mongoConfig.Password != "" && !IsEnvVar(mongoConfig.Password) {
		log.Info().Msgf("Encrypting connection: %s", mongoConfig.Name)
		encryptedPass, err := util.EncryptPassword(mongoConfig.Password, EncryptionKey)
		if err != nil {
			return fmt.Errorf("failed to encrypt password: %w", err)
		}
		mongoConfig.Password = encryptedPass
	}

	c.Connections = append(c.Connections, *mongoConfig)

	updatedConfig, err := yaml.Marshal(c)
	if err != nil {
		return err
	}

	configPath, err := c.GetCurrentConfigPath()
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, updatedConfig, FileMode)
}

// AddConnectionFromUri adds a MongoDB connection to the config file
// using a URI
func (c *Config) AddConnectionFromUri(mongoConfig *MongoConfig) error {
	log.Info().Msgf("Adding connection from URI: %s", mongoConfig.GetSafeUri())

	parsedConf, err := util.ParseMongoUri(mongoConfig.Uri)
	if err != nil {
		return err
	}
	mongoConfig.Host = parsedConf.Host
	intPort, err := strconv.Atoi(parsedConf.Port)
	if err != nil {
		return err
	}
	mongoConfig.Port = intPort
	mongoConfig.Database = parsedConf.DB
	if parsedConf.Password != "" && EncryptionKey != "" && !IsEnvVar(parsedConf.Password) {
		mongoConfig.Password = parsedConf.Password
		mongoConfig.Uri = mongoConfig.GetSafeUri()
	}
	return c.AddConnection(mongoConfig)
}

// DeleteConnection deletes a config from the config file by name
func (c *Config) DeleteConnection(name string) error {
	log.Info().Msgf("Deleting connection: %s", name)
	for i, connection := range c.Connections {
		if connection.Name == name {
			c.Connections = slices.Delete(c.Connections, i, i+1)
		}
	}

	updatedConfig, err := yaml.Marshal(c)
	if err != nil {
		return err
	}

	configPath, err := c.GetCurrentConfigPath()
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, updatedConfig, FileMode)
}

// UpdateConnection updates an existing MongoDB connection in the config file
func (c *Config) UpdateConnection(originalName string, mongoConfig *MongoConfig) error {

	// Find the connection to update
	found := false
	for i, connection := range c.Connections {
		if connection.Name == originalName {
			if mongoConfig.Password != "" && EncryptionKey != "" && !IsEnvVar(mongoConfig.Password) {
				encryptedPass, err := util.EncryptPassword(mongoConfig.Password, EncryptionKey)
				if err != nil {
					return fmt.Errorf("failed to encrypt password: %w", err)
				}
				mongoConfig.Password = encryptedPass
			}

			c.Connections[i] = *mongoConfig
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("connection '%s' not found", originalName)
	}

	if c.CurrentConnection == originalName {
		c.CurrentConnection = mongoConfig.Name
	}

	updatedConfig, err := yaml.Marshal(c)
	if err != nil {
		return err
	}

	configPath, err := c.GetCurrentConfigPath()
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, updatedConfig, FileMode)
}

// UpdateConnectionFromUri updates an existing MongoDB connection using a URI
func (c *Config) UpdateConnectionFromUri(originalName string, mongoConfig *MongoConfig) error {
	log.Info().Msgf("Updating connection from URI: %s", mongoConfig.GetSafeUri())

	parsedConf, err := util.ParseMongoUri(mongoConfig.Uri)
	if err != nil {
		return err
	}
	mongoConfig.Host = parsedConf.Host
	intPort, err := strconv.Atoi(parsedConf.Port)
	if err != nil {
		return err
	}
	mongoConfig.Port = intPort
	mongoConfig.Database = parsedConf.DB
	if parsedConf.Password != "" && EncryptionKey != "" && !IsEnvVar(parsedConf.Password) {
		mongoConfig.Password = parsedConf.Password
		mongoConfig.Uri = mongoConfig.GetSafeUri()
	}
	return c.UpdateConnection(originalName, mongoConfig)
}

// GetConnectionByName returns a connection by name
func (c *Config) GetConnectionByName(name string) (*MongoConfig, error) {
	for _, connection := range c.Connections {
		if connection.Name == name {
			// Return a copy with decrypted password if needed
			conn := connection
			if conn.Password != "" && EncryptionKey != "" && !IsEnvVar(conn.Password) {
				decryptedPass, err := util.DecryptPassword(conn.Password, EncryptionKey)
				if err != nil {
					log.Warn().Err(err).Msg("Failed to decrypt password")
				} else {
					conn.Password = decryptedPass
				}
			}
			return &conn, nil
		}
	}
	return nil, fmt.Errorf("connection '%s' not found", name)
}

func (c *Config) LoadEncryptionKey() error {
	if c.EncryptionKeyPath != nil {
		key, err := os.ReadFile(*c.EncryptionKeyPath)
		if err != nil {
			return fmt.Errorf("failed to load encryption key: %s", err)
		}
		stringKey := string(key)
		EncryptionKey = strings.TrimSpace(stringKey)
	} else {
		key := util.GetEncryptionKey()
		if key != "" {
			EncryptionKey = key
		}
	}
	return nil
}

// GetUri returns the URI from config. If the URI value is an environment
// variable reference ($URI or ${URI}), it is expanded before returning.
// Otherwise only a ${VAR} password is expanded (mongodb://u:${PASS}@host).
func (m *MongoConfig) GetUri() string {
	uri := m.rawUri()
	if isUriEnvVar(uri) {
		return os.ExpandEnv(uri)
	}
	if before, pass, after, ok := splitUriPassword(uri); ok {
		if name := passwordEnvVar(pass); name != "" {
			return before + os.Getenv(name) + after
		}
	}
	return uri
}

// CheckEnvVars returns an error if the URI or password references env vars
// that aren't set.
func (m *MongoConfig) CheckEnvVars() error {
	uri := m.rawUri()
	var missing []string
	check := func(name string) string {
		if _, ok := os.LookupEnv(name); !ok {
			missing = append(missing, name)
		}
		return ""
	}
	if isUriEnvVar(uri) {
		os.Expand(uri, check)
	} else if _, pass, _, ok := splitUriPassword(uri); ok {
		if name := passwordEnvVar(pass); name != "" {
			check(name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("environment variable %s is not set", strings.Join(missing, ", "))
	}
	return nil
}

// rawUri returns the URI as written in config, with env vars unexpanded.
func (m *MongoConfig) rawUri() string {
	if m.Uri != "" {
		return m.Uri
	}

	uri := fmt.Sprintf("mongodb://%s:%d/%s", m.Host, m.Port, m.Database)
	if m.Username != "" && m.Password != "" {
		uri = fmt.Sprintf("mongodb://%s:%s@%s:%d/%s", m.Username, m.Password, m.Host, m.Port, m.Database)
	}

	return uri + m.authSourceQuery()
}

// Braces are required so literal passwords like "$ecret" keep working.
var passwordEnvRegex = regexp.MustCompile(`^\$\{(\w+)\}$`)

// IsEnvVar checks if a password is a ${VAR} reference. It's purely syntactic
// (never depends on the environment), so such passwords are never encrypted.
func IsEnvVar(s string) bool {
	return passwordEnvVar(s) != ""
}

func passwordEnvVar(s string) string {
	if match := passwordEnvRegex.FindStringSubmatch(s); match != nil {
		return match[1]
	}
	return ""
}

// isUriEnvVar checks if the whole URI is an env var reference ($MONGODB_URI).
// A real URI can't start with '$', so no literal fallback is needed.
func isUriEnvVar(uri string) bool {
	return strings.HasPrefix(strings.TrimSpace(uri), "$")
}

// splitUriPassword splits "scheme://user:pass@rest" into "scheme://user:", "pass", "@rest".
func splitUriPassword(uri string) (before, pass, after string, ok bool) {
	scheme, rest, ok := strings.Cut(uri, "://")
	if !ok {
		return "", "", "", false
	}
	authority, _, _ := strings.Cut(rest, "/")
	at := strings.LastIndex(authority, "@")
	if at == -1 {
		return "", "", "", false
	}
	user, pass, ok := strings.Cut(authority[:at], ":")
	if !ok {
		return "", "", "", false
	}
	return scheme + "://" + user + ":", pass, rest[at:], true
}

func (m *MongoConfig) authSourceQuery() string {
	if m.AuthSource == "" {
		return ""
	}
	return "?authSource=" + url.QueryEscape(m.AuthSource)
}

// GetDecryptedUri returns the URI with decrypted password if encryption is enabled
func (m *MongoConfig) GetDecryptedUri() string {
	uri := m.GetUri()
	if m.Uri != "" || m.Username == "" || m.Password == "" || EncryptionKey == "" || IsEnvVar(m.Password) {
		return uri
	}

	decryptedPass, err := util.DecryptPassword(m.Password, EncryptionKey)
	if err != nil {
		log.Error().Err(err).Msg("Failed to decrypt password")
		return uri
	}

	return fmt.Sprintf("mongodb://%s:%s@%s:%d/%s", m.Username, decryptedPass, m.Host, m.Port, m.Database) + m.authSourceQuery()
}

// GetSafeUri returns the URI with the password replaced by asterisks.
// Env var references (${VAR}) aren't secrets, so they're shown as written.
func (m *MongoConfig) GetSafeUri() string {
	uri := m.rawUri()
	if isUriEnvVar(uri) {
		return uri
	}
	if _, pass, _, ok := splitUriPassword(uri); ok && IsEnvVar(pass) {
		return uri
	}
	return util.HidePasswordInUri(uri)
}

// GetOptions returns the options from the config file
// if they are not set, it returns the default values
func (c *MongoConfig) GetOptions() MongoOptions {
	boolPtr := true
	falsePtr := false
	defaults := MongoOptions{
		AuthorizedDatabases:   &boolPtr,
		AuthorizedCollections: &boolPtr,
		AlwaysConfirmActions:  &boolPtr,
		ReadOnly:              &falsePtr,
	}
	if c.Options.AuthorizedDatabases == nil {
		c.Options.AuthorizedDatabases = defaults.AuthorizedDatabases
	}
	if c.Options.AuthorizedCollections == nil {
		c.Options.AuthorizedCollections = defaults.AuthorizedCollections
	}
	if c.Options.AlwaysConfirmActions == nil {
		c.Options.AlwaysConfirmActions = defaults.AlwaysConfirmActions
	}
	if c.Options.ReadOnly == nil {
		c.Options.ReadOnly = defaults.ReadOnly
	}
	return c.Options
}
