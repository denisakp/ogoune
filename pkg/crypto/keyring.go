package crypto

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"sync"
)

// EnvKeyID is the key id of the key held in APP_SECRET_KEY.
const EnvKeyID = "env"

// Keyring supplies keys. Writes use Current; reads of a versioned value use
// ByID; reads of a legacy value (no version) use Legacy.
type Keyring interface {
	Current() (id string, key []byte, err error)
	ByID(id string) ([]byte, error)
	// Legacy returns the key legacy (unversioned) values were written with.
	Legacy() ([]byte, error)
}

// KeyProvider is the original single-key contract, kept for compatibility.
type KeyProvider interface {
	GetEncryptionKey() ([]byte, error)
}

// EnvKeyProvider reads APP_SECRET_KEY (64 hex chars) on every call.
type EnvKeyProvider struct{}

func (p *EnvKeyProvider) GetEncryptionKey() ([]byte, error) {
	return parseHexKey("APP_SECRET_KEY", os.Getenv("APP_SECRET_KEY"))
}

func parseHexKey(name, hexKey string) ([]byte, error) {
	if hexKey == "" {
		return nil, fmt.Errorf("%s is required", name)
	}
	if len(hexKey) != 64 {
		return nil, fmt.Errorf("%s must be a 64-character hex string", name)
	}
	key, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, fmt.Errorf("%s must be valid hex: %w", name, err)
	}
	return key, nil
}

// providerKeyring adapts a single-key KeyProvider: one key, id "env", also
// the legacy key.
type providerKeyring struct{ p KeyProvider }

func (k providerKeyring) Current() (string, []byte, error) {
	key, err := k.p.GetEncryptionKey()
	return EnvKeyID, key, err
}

func (k providerKeyring) ByID(id string) ([]byte, error) {
	if id != EnvKeyID {
		return nil, ErrKeyNotAvailable
	}
	return k.p.GetEncryptionKey()
}

func (k providerKeyring) Legacy() ([]byte, error) { return k.p.GetEncryptionKey() }

// EnvKeyring is the default keyring (APP_SECRET_KEY only).
func EnvKeyring() Keyring { return providerKeyring{&EnvKeyProvider{}} }

// LayeredKeyring writes with Current and reads with Current first, then the
// legacy source for old values and the key id "env". Used when Vault is the
// current key and APP_SECRET_KEY is kept as the read-only old key.
type LayeredKeyring struct {
	Primary Keyring
	Old     KeyProvider // may be nil
}

func (l LayeredKeyring) Current() (string, []byte, error) { return l.Primary.Current() }

func (l LayeredKeyring) ByID(id string) ([]byte, error) {
	if k, err := l.Primary.ByID(id); err == nil {
		return k, nil
	} else if id != EnvKeyID || l.Old == nil {
		return nil, err
	}
	return l.Old.GetEncryptionKey()
}

func (l LayeredKeyring) Legacy() ([]byte, error) {
	if l.Old == nil {
		return nil, errors.New("legacy key (APP_SECRET_KEY) not configured")
	}
	return l.Old.GetEncryptionKey()
}

var (
	mu            sync.RWMutex
	globalKeyring Keyring = EnvKeyring()
)

// SetGlobalKeyring installs the process-wide keyring.
func SetGlobalKeyring(k Keyring) {
	mu.Lock()
	defer mu.Unlock()
	globalKeyring = k
}

// GlobalKeyring returns the process-wide keyring.
func GlobalKeyring() Keyring {
	mu.RLock()
	defer mu.RUnlock()
	return globalKeyring
}

// SetGlobalProvider installs a single-key provider (compatibility entry).
func SetGlobalProvider(p KeyProvider) { SetGlobalKeyring(providerKeyring{p}) }

// GlobalProvider returns a single-key view of the current key.
func GlobalProvider() KeyProvider {
	if pk, ok := GlobalKeyring().(providerKeyring); ok {
		return pk.p
	}
	return currentKeyProvider{}
}

type currentKeyProvider struct{}

func (currentKeyProvider) GetEncryptionKey() ([]byte, error) {
	_, k, err := GlobalKeyring().Current()
	return k, err
}

// ValidateKey checks that the current key can be obtained.
func ValidateKey() error {
	_, _, err := GlobalKeyring().Current()
	return err
}

// FingerprintKey forwards to the primary source when it carries one.
func (l LayeredKeyring) FingerprintKey() ([]byte, error) {
	if fk, ok := l.Primary.(FingerprintKeyer); ok {
		return fk.FingerprintKey()
	}
	return nil, nil
}
