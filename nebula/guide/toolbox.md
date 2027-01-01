# Toolbox

Four one-off network checks, run **from the Ogoune server**, under **Toolbox** in the sidebar. They help you find out why a monitor fails. They save no result and raise no alert.

| Tool | What it returns | Limit per user |
|---|---|---|
| DNS lookup | `A`, `AAAA`, `MX`, `NS`, `TXT` and `CNAME` records, through Cloudflare, Google, Quad9 or a resolver of your choice | 20 per minute |
| Port scan | For each port: `open`, `closed` or `filtered`, with the service banner when there is one | 5 per minute |
| SSL check | Issuer, validity dates, alternative names, chain, cipher, and a few passive TLS warnings. Port 443 by default | 20 per minute |
| WHOIS | Registrar, creation and expiry dates, status, name servers, DNSSEC | 20 per minute |

## Limits to know

- **The port scan only accepts the host of an existing monitor.** Any other target is refused. It takes up to 100 ports, with a timeout of 100 to 2000 ms per port.
- **Private addresses are refused** by the SSL check, and reported as `filtered` by the port scan.
- **The SSL check does not validate the certificate.** It describes the one it receives, including when it is expired or self-signed.
- WHOIS data depends on the registry; some publish no expiry date.

To be warned before a certificate or a domain expires, create an HTTP monitor instead: see [Monitor types](/guide/monitor-types).

The same checks exist over the API, under `/api/v1/toolbox/`, with a read-write key. See the [API reference](/api/reference).
