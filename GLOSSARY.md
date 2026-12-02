# cloudflare-dyndns

A dynamic DNS updater that keeps Cloudflare `A` records aligned with the host's current public IPv4 address.

## Language

**Zone**:
A root DNS domain hosted on Cloudflare (for example, `example.com`) that contains one or more managed subdomains.
_Avoid_: Domain

**Subdomain**:
A single DNS label beneath a Zone (for example, `www` for `www.example.com`) whose `A` record is managed by this tool.
_Avoid_: Host, host label

**WAN IP**:
The host's current public IPv4 address, discovered externally at runtime.
_Avoid_: Public IP, external IP

**Sync**:
The single-shot reconciliation pass that ensures every configured Subdomain's `A` record in its Zone points to the current WAN IP, creating missing records and updating drifted ones.
_Avoid_: Update run, refresh
