# Cloud integrations (import monitors from your cloud account)

Connect a cloud account with a **read-only** API token and Ogoune lists the hostnames it finds there. You review them, choose the ones you want, and Ogoune creates the monitors. Nothing is created before you confirm.

The first supported provider is **Cloudflare**. Ogoune never writes to your cloud account.

## What you need

- Outbound HTTPS from your Ogoune instance to `api.cloudflare.com`. Nothing else is contacted, and no call is made until you connect an account.
- A Cloudflare API token with only these permissions, on the zones you want to cover:
  - **Zone → Zone → Read**
  - **Zone → DNS → Read**
- Optional: **User → API Tokens → Read**. With it, Ogoune can read the token's own permissions and refuse a token that can write. Without it the connection works but is shown as **read-only not confirmed**. The extra permission lets the token list the metadata (names and policies, never secrets) of your other tokens, which is why it is optional.

## Create the Cloudflare token

Use a dedicated token for Ogoune so it can be revoked on its own.

1. Sign in to the Cloudflare dashboard and open `dash.cloudflare.com/profile/api-tokens` (top-right profile menu → *My Profile* → *API Tokens*).
2. Under *API Tokens*, choose **Create Token**. Next to *Create Custom Token*, choose **Get started**. Do not pick a template: they grant more than Ogoune needs.
3. Give the token a name, for example `ogoune`.
4. The page shows a **Policies** section with a zone policy. Keep **Include** and **All zones** (or pick **Specific zone** and the zones to cover). Ogoune only sees the zones you select here.
5. Under the policy, use *Search for permission groups* (or expand **DNS & Zones**) and tick only the read permissions: **Zone Read** and **DNS Read**. Do not tick any Edit or Write permission.
   - Optionally, add **API Tokens Read** (see above). It applies to your user account rather than to a zone, so the dashboard may ask for it in a separate policy (*Add policy*), often under **Other**.
6. Leave *Client IP Address Filtering* empty unless your Ogoune instance has a fixed outbound IP you want to restrict the token to. Optionally set a **TTL** (end date). An expired token shows as **needs attention** in Ogoune and must be rotated.
7. Choose **Continue to summary**, check that only read permissions are listed, then **Create Token**.
8. **Copy the token now.** Cloudflare shows it once. You can use the *Test this token* `curl` command on that page to check it works.

If you lose the token, roll or recreate it in the same Cloudflare page, then use **Rotate** in Ogoune.

The dashboard layout changes from time to time and the exact labels may differ. The requirement stays the same: a token that can read zones and DNS records, and nothing else.

## Connect and import

1. Open **Settings → Cloud**, choose *Add connection*, give it a name and paste the token. Ogoune checks the token, checks it can list your zones, and refuses a token that has write access (it tells you which permission to remove).
2. Choose **Discover**. You see each hostname as **new**, **imported** or **no longer found**. A cut-off notice appears if the account is larger than one run covers (200 requests or 2,000 hostnames).
3. Tick the hostnames, pick a monitor type for each (**web check**, which also tracks certificate expiry, or **DNS check**), set the interval and timeout (60 s and 10 s by default) and, importantly, **pick the notification channels**. Monitors created without a channel do not alert anyone, and the screen says so.
4. Confirm. Each monitor is created independently; the result lists what was created, what already existed and what failed.

Running discovery again never proposes a hostname that already has a monitor. If you delete a monitor, its hostname is proposed again.

Wildcard records (`*.example.com`) are skipped.

## Keep it healthy

- **Test** re-checks the token. **Rotate** replaces it (the connection and its monitors stay). **Rename** changes the label.
- If Cloudflare rejects the token (revoked, expired, missing permission) the connection shows **needs attention** with what to do. If Cloudflare asks to slow down or cannot be reached, you see that message and the connection keeps its status.
- **Remove** deletes the connection and its stored token. **The monitors it created are kept** and keep running.

## Security

- The token is encrypted at rest with the same key as your other secrets and is never returned by the API, written to logs, or included in a personal-data export. `ogoune rekey` re-encrypts it with the others (see [Encryption keys](./encryption-keys)).
- Ogoune only calls the fixed Cloudflare API address, does not follow redirects, and limits the size of responses.
- API keys with read scope can list connections but cannot create, test, rotate, discover, import or remove.
- Personal data: a connection created by an account is listed in that account's data export (without the token) and is deleted when the account is erased. Monitors it created stay.

## Not included yet

OAuth sign-in to providers, deployment-event alerts, write access to your cloud account, and providers other than Cloudflare (Vercel, Coolify and Azure are planned on the same framework).
