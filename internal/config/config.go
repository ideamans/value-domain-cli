// Package config resolves Value Domain API credentials.
//
// Order: --api-key > a profile named explicitly (--profile / VD_PROFILE) >
// the environment (VALUE_DOMAIN_API_KEY) > default_profile. With nothing named
// explicitly the environment beats every profile, so CI and one-off runs never
// need a config file.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

const dirName = "value-domain"

// DefaultAPIBase is the Value Domain API v1 root.
const DefaultAPIBase = "https://api.value-domain.com/v1"

// KeyEnvNames lists the environment variables searched for an API key,
// canonical name first. Error messages always name the canonical one.
var KeyEnvNames = []string{"VALUE_DOMAIN_API_KEY", "VALUEDOMAIN_API_KEY", "VD_API_KEY"}

// ProfileEnvName selects a profile for a shell session.
const ProfileEnvName = "VD_PROFILE"

// APIBaseEnvName overrides the API root (tests point it at a fake server).
const APIBaseEnvName = "VALUE_DOMAIN_API_BASE"

// Profile is a named Value Domain account. The key lives in credentials.json,
// not here, so config.toml can be shared without leaking anything.
type Profile struct {
	Description string `toml:"description,omitempty"`
	APIBase     string `toml:"api_base,omitempty"`
}

type Config struct {
	DefaultProfile string             `toml:"default_profile,omitempty"`
	Profiles       map[string]Profile `toml:"profiles,omitempty"`
}

// Credentials is a fully resolved identity ready for an API call.
type Credentials struct {
	// Source is "flag", "env:<VAR>" or "profile:<name>" — commands print it so
	// the user can see which account a write is about to hit.
	Source  string
	APIKey  string
	APIBase string
}

// Dir returns ~/.config/value-domain, honouring XDG_CONFIG_HOME.
func Dir() (string, error) {
	if base := os.Getenv("XDG_CONFIG_HOME"); base != "" {
		return filepath.Join(base, dirName), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", dirName), nil
}

// FilePath is the non-secret config file.
func FilePath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

// CredentialsPath is the secret file, kept apart from config.toml on purpose.
func CredentialsPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "credentials.json"), nil
}

// Load reads config.toml. A missing file yields an empty config, not an error.
func Load() (*Config, error) {
	path, err := FilePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Config{Profiles: map[string]Profile{}}, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string]Profile{}
	}
	return &cfg, nil
}

func (c *Config) Save() error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := toml.Marshal(c)
	if err != nil {
		return err
	}
	path, err := FilePath()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// ProfileNames returns the profile names sorted, so output is deterministic.
func (c *Config) ProfileNames() []string {
	names := make([]string, 0, len(c.Profiles))
	for name := range c.Profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

type secrets struct {
	Profiles map[string]secretProfile `json:"profiles"`
}

type secretProfile struct {
	APIKey string `json:"api_key"`
}

func loadSecrets() (*secrets, error) {
	path, err := CredentialsPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &secrets{Profiles: map[string]secretProfile{}}, nil
	}
	if err != nil {
		return nil, err
	}
	var s secrets
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if s.Profiles == nil {
		s.Profiles = map[string]secretProfile{}
	}
	return &s, nil
}

func (s *secrets) save() error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	path, err := CredentialsPath()
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

// SetKey stores the API key for a profile in credentials.json.
func SetKey(profile, key string) error {
	s, err := loadSecrets()
	if err != nil {
		return err
	}
	s.Profiles[profile] = secretProfile{APIKey: key}
	return s.save()
}

// RemoveKey deletes the key for a profile.
func RemoveKey(profile string) error {
	s, err := loadSecrets()
	if err != nil {
		return err
	}
	delete(s.Profiles, profile)
	return s.save()
}

// HasKey reports whether a profile has a stored key, without returning it.
func HasKey(profile string) bool {
	s, err := loadSecrets()
	if err != nil {
		return false
	}
	return s.Profiles[profile].APIKey != ""
}

// KeyFromEnv returns the key found in the environment and the variable it came
// from. Both are empty when nothing is set.
func KeyFromEnv() (key, name string) {
	for _, n := range KeyEnvNames {
		if v := strings.TrimSpace(os.Getenv(n)); v != "" {
			return v, n
		}
	}
	return "", ""
}

// ExplicitProfile returns the profile the caller actually asked for — the
// --profile flag or VD_PROFILE — and "" when neither was given. default_profile
// is deliberately not part of this: only a profile named on this invocation
// outranks an ambient key in the environment.
func ExplicitProfile(profileFlag string) string {
	if profileFlag != "" {
		return profileFlag
	}
	return strings.TrimSpace(os.Getenv(ProfileEnvName))
}

func apiBase(override string) string {
	if v := strings.TrimSpace(os.Getenv(APIBaseEnvName)); v != "" {
		return strings.TrimRight(v, "/")
	}
	if override != "" {
		return strings.TrimRight(override, "/")
	}
	return DefaultAPIBase
}

// MissingKeyMessage is the error shown when nothing is configured. It names
// every way to fix it at once.
const MissingKeyMessage = `Value Domain の APIキーがありません。次のいずれかを設定してください:
  - 環境変数 VALUE_DOMAIN_API_KEY=<APIキー>
  - pbpaste | vd configure --key-stdin
APIキー（Bearer トークン）は Value Domain のコントロールパネルの API 設定で発行します`

// Resolve turns flags, environment and config into one identity:
//
//  1. --api-key.
//  2. A profile named explicitly — --profile or VD_PROFILE.
//  3. VALUE_DOMAIN_API_KEY (or an alias) from the environment.
//  4. default_profile from config.toml.
//
// Step 2 above step 3 is a deliberate deviation from the house order: a key
// exported in a shell profile would otherwise make --profile silently do
// nothing, which is how a change lands on the wrong account.
func Resolve(keyFlag, profileFlag string) (*Credentials, error) {
	if keyFlag != "" {
		return &Credentials{Source: "flag", APIKey: keyFlag, APIBase: apiBase("")}, nil
	}
	cfg, err := Load()
	if err != nil {
		return nil, err
	}
	if explicit := ExplicitProfile(profileFlag); explicit != "" {
		return resolveProfile(cfg, explicit)
	}
	if key, name := KeyFromEnv(); key != "" {
		return &Credentials{Source: "env:" + name, APIKey: key, APIBase: apiBase("")}, nil
	}
	if cfg.DefaultProfile == "" {
		return nil, errors.New(MissingKeyMessage)
	}
	return resolveProfile(cfg, cfg.DefaultProfile)
}

func resolveProfile(cfg *Config, name string) (*Credentials, error) {
	profile, ok := cfg.Profiles[name]
	if !ok {
		path, _ := FilePath()
		return nil, fmt.Errorf("プロファイル %q が %s にありません（vd profiles list で確認）", name, path)
	}
	s, err := loadSecrets()
	if err != nil {
		return nil, err
	}
	key := s.Profiles[name].APIKey
	if key == "" {
		credPath, _ := CredentialsPath()
		return nil, fmt.Errorf("プロファイル %q のAPIキーが %s にありません（vd configure --name %s --key-stdin）", name, credPath, name)
	}
	return &Credentials{Source: "profile:" + name, APIKey: key, APIBase: apiBase(profile.APIBase)}, nil
}
