package crypto

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// KeySourceResult is the outcome of LoadKeyringFromEnv.
type KeySourceResult struct {
	Keyring  Keyring
	Source   string   // "env" or "vault"
	Warnings []string // logged once at startup
}

func envDuration(name string) (time.Duration, error) {
	v := os.Getenv(name)
	if v == "" {
		return 0, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration such as 5m", name)
	}
	return d, nil
}

// LoadKeyringFromEnv selects and validates the key source from the
// environment (contracts/config.md). Errors name the faulty setting and never
// carry a secret value.
func LoadKeyringFromEnv() (*KeySourceResult, error) {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("KEY_PROVIDER")))
	switch mode {
	case "", "auto":
		mode = "env"
		if os.Getenv("VAULT_ADDR") != "" {
			mode = "vault"
		}
	case "env", "vault":
	default:
		return nil, fmt.Errorf("KEY_PROVIDER must be one of auto, env, vault")
	}

	if mode == "env" {
		kr := EnvKeyring()
		if _, _, err := kr.Current(); err != nil {
			return nil, err
		}
		return &KeySourceResult{Keyring: kr, Source: "env"}, nil
	}

	cfg := VaultConfig{
		Addr:      os.Getenv("VAULT_ADDR"),
		Token:     os.Getenv("VAULT_TOKEN"),
		TokenFile: os.Getenv("VAULT_TOKEN_FILE"),
		Namespace: os.Getenv("VAULT_NAMESPACE"),
		Mount:     os.Getenv("VAULT_KV_MOUNT"),
		Path:      os.Getenv("VAULT_KV_PATH"),
	}
	var err error
	if cfg.CacheTTL, err = envDuration("VAULT_KEY_CACHE_TTL"); err != nil {
		return nil, err
	}
	if cfg.StaleMax, err = envDuration("VAULT_KEY_STALE_MAX"); err != nil {
		return nil, err
	}
	if cfg.Timeout, err = envDuration("VAULT_TIMEOUT"); err != nil {
		return nil, err
	}
	vk, err := NewVaultKeyring(cfg)
	if err != nil {
		return nil, err
	}
	res := &KeySourceResult{Keyring: vk, Source: "vault"}
	if os.Getenv("APP_SECRET_KEY") != "" {
		old := &EnvKeyProvider{}
		if _, err := old.GetEncryptionKey(); err != nil {
			return nil, err
		}
		res.Keyring = LayeredKeyring{Primary: vk, Old: old}
		res.Warnings = append(res.Warnings,
			"both Vault and APP_SECRET_KEY are configured: Vault is the current key, APP_SECRET_KEY is kept only to read older values; run `ogoune rekey` then `ogoune rekey --verify`, and remove APP_SECRET_KEY")
	}
	return res, nil
}
