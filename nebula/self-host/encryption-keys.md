# Encryption keys and HashiCorp Vault

Ogoune encrypts the secrets it stores (notification channel settings such as webhook URLs and
integration keys, and monitor credential passwords and options) with AES-256-GCM. By default the
key is the `APP_SECRET_KEY` environment variable. Optionally, you can keep the key in
[HashiCorp Vault](https://www.vaultproject.io/) so it is never in Ogoune's environment.

Nothing changes unless you opt in: a default install keeps working with `APP_SECRET_KEY` only.

::: warning One-way upgrade
Starting with this release, new values are written in a versioned form (`ogv1:<key id>:…`). Older
releases cannot read it. Back up your database before upgrading, upgrade **every** instance (API
and workers) together, and do not roll back to an older release afterwards. Values written by
older releases are still read.
:::

## What is encrypted, and what is not

Encrypted with this key: notification channel settings, monitor credential password and options,
and the two-factor (TOTP) secret of each user. API keys and sessions are not stored with this key.

### Two-factor secrets

Secrets stored by earlier releases are in clear text until you convert them. After the upgrade:

- Everyone with two-factor authentication keeps signing in with their authenticator app or a
  backup code, with no action. Old secrets keep working until converted.
- New enrolments, and secrets still being enrolled, are stored protected right away.
- `ogoune rekey` converts the old ones (its report has a `users.two_factor_secret` line), and
  `ogoune rekey --verify` exits 0 only when none is left in clear text or under an old key.
- Upgrade the API and every worker together. Rolling back to a release older than this one after
  secrets were stored protected is not supported: the older release cannot read them and those
  users would not be able to sign in with a code.
- If the key is unavailable, or a stored secret cannot be read, sign-in with an authenticator code
  is refused (never accepted) and the log shows `two-factor secret unreadable` with the user id and
  the cause `key_unavailable` or `value_unreadable`. Backup codes do not depend on the key, so they
  still work and give the user a way back in. Users without two-factor authentication are not
  affected.

## Using Vault

Ogoune reads a key from a **KV version 2** secret. It does not use Vault's Transit engine and
does not log in with AppRole or Kubernetes yet: give it a token (a token file is recommended, it is
re-read so you can rotate it).

1. Create the secret with a 32-byte key in hex (64 characters):

   ```bash
   vault kv put secret/ogoune data_key="$(openssl rand -hex 32)"
   ```

2. Give Ogoune's token read access to that path only:

   ```hcl
   path "secret/data/ogoune" { capabilities = ["read"] }
   ```

   Rotation by version needs no more: old versions are read with `?version=N` on the same path.

3. Configure Ogoune:

   | Variable | Default | Meaning |
   |---|---|---|
   | `VAULT_ADDR` | | Vault address. `https://` required (plain `http://` only for localhost). Setting it selects Vault. |
   | `VAULT_TOKEN` / `VAULT_TOKEN_FILE` | | Token, or a file holding it (the file wins and is re-read). |
   | `VAULT_KV_MOUNT` | `secret` | KV v2 mount. |
   | `VAULT_KV_PATH` | | Secret path, for example `ogoune`. |
   | `VAULT_NAMESPACE` | | Vault Enterprise namespace, optional. |
   | `VAULT_KEY_CACHE_TTL` | `5m` | How often the key is refreshed. |
   | `VAULT_KEY_STALE_MAX` | `1h` | How long the cached key keeps serving if Vault is down. |
   | `VAULT_TIMEOUT` | `10s` | Per request. |
   | `KEY_PROVIDER` | `auto` | `env`, `vault`, or `auto` (Vault when `VAULT_ADDR` is set). |
   | `ERASURE_FINGERPRINT_KEY` | | 64-hex key for the privacy erasure fingerprint (see below). |

Ogoune checks the configuration at startup and refuses to start, naming the faulty setting
(`VAULT_ADDR`, `VAULT_TOKEN`, `VAULT_KV_PATH`, `data_key`), within 10 seconds. Secrets are never
printed.

## If Vault becomes unreachable

The key is cached, so normal operation does not call Vault. If a refresh fails, Ogoune keeps using
the cached key for up to `VAULT_KEY_STALE_MAX`, logs a warning at each failed refresh, and logs an
error and refuses encryption operations once that window is over. It never writes under an empty
or wrong key. It recovers by itself when Vault comes back (an info line is logged).

## Moving an existing install to Vault

1. Upgrade all instances and back up the database.
2. **Pin the privacy fingerprint key** before you remove `APP_SECRET_KEY` (see the next section):
   set `ERASURE_FINGERPRINT_KEY` to the current `APP_SECRET_KEY` value.
3. Store a **new** key in Vault (step 1 above) and set the `VAULT_*` variables. **Keep
   `APP_SECRET_KEY`**: with both set, Vault is the current key and `APP_SECRET_KEY` is used only
   to read older values. Ogoune warns about this at startup.
4. Restart, then convert existing values (safe while Ogoune is running; monitors and alerts keep
   working):

   ```bash
   ogoune rekey --dry-run   # count what would be converted
   ogoune rekey             # convert; re-run it if it was interrupted or reports changes
   ogoune rekey --verify    # exit code 0 proves nothing remains under an old key
   ```

   The report counts each kind of value on its own line. Values that cannot be read (already
   corrupt) are listed by table and id and left untouched.
5. Once `--verify` succeeds, remove `APP_SECRET_KEY` and restart. Ogoune now runs on Vault alone.

`ogoune rekey` is never run automatically. It also works without Vault: on a default install it
only rewrites old-format values into the versioned form.

It covers every stored secret: notification channel settings, monitor credentials, two-factor
secrets and the API tokens of [cloud connections](./cloud-integrations) (the
`cloud_connections.token_enc` line of its report).

## The privacy erasure fingerprint

The privacy erasure feature recognises people already erased through a fingerprint derived from a
secret. That key is separate from the data key. Resolution order: `ERASURE_FINGERPRINT_KEY`; else
`APP_SECRET_KEY` (so installs that predate this feature keep matching); else a `fingerprint_key`
field in the Vault secret. If erasure records exist and none of these resolves, Ogoune refuses to
start instead of silently failing to recognise erased people.

## Rotating the key

Write a new version of the Vault secret (`vault kv put secret/ogoune data_key=…`). Within
`VAULT_KEY_CACHE_TTL` Ogoune writes with the new version and still reads values written under the
older ones, which Vault keeps. Run `ogoune rekey` to bring the old values to the new version.
