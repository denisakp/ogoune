package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/denisakp/ogoune/internal/port"

	"github.com/denisakp/ogoune/pkg/crypto"
)

// InitKeySource selects the encryption key source (APP_SECRET_KEY by default,
// HashiCorp Vault when configured), validates it, and installs it as the
// process-wide keyring. Errors name the faulty setting and never carry a
// secret. Shared by the server start-up and the `rekey` subcommand.
func InitKeySource() error {
	res, err := crypto.LoadKeyringFromEnv()
	if err != nil {
		return err
	}
	crypto.SetGlobalKeyring(res.Keyring)
	if err := crypto.ValidateKey(); err != nil {
		return err
	}
	for _, w := range res.Warnings {
		slog.Warn(w)
	}
	slog.Info("encryption key validated", "source", res.Source)
	return nil
}

// CheckFingerprintKey refuses to start when erasure records exist but no
// fingerprint key can be resolved: the stored fingerprints would silently stop
// matching (spec 097, FR-010). With no record yet it only warns.
func CheckFingerprintKey(ctx context.Context, repo port.ErasureRepository) error {
	_, err := crypto.FingerprintKey()
	if err == nil {
		return nil
	}
	if !errors.Is(err, crypto.ErrNoFingerprintKey) {
		return err
	}
	any, qerr := repo.AnyRecords(ctx)
	if qerr != nil {
		return fmt.Errorf("erasure fingerprint key check: %w", qerr)
	}
	if any {
		return fmt.Errorf("%w (erasure records exist and would stop matching)", err)
	}
	slog.Warn("no erasure fingerprint key configured; privacy erasure previews will fail until one is set", "setting", "ERASURE_FINGERPRINT_KEY")
	return nil
}
