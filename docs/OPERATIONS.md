# Server installation, configuration and operation
Status: PARTIAL, reviewed 2026-12-28. Protocol details: PROTOCOL.md.

## Install and start
Build with the Go version declared in go.mod:
```sh
go test ./...
go build -trimpath -o server-emus ./cmd/server
./server-emus -setup -config config.json
./server-emus -config config.json
```
The setup wizard writes local configuration. Keep it outside version control when
it contains real paths or bearer tokens. config.example.json documents library
fields. A config-based start permits managed library editing when a token exists.

For read-only directory discovery instead:
```sh
./server-emus -auto-root /path/to/roms -listen 0.0.0.0:8787 -rescan 5m
```
Auto-root builds its own config and does not load a token from config.json.
It therefore cannot enable authenticated save writes or library administration.
Use a managed config with token and saves_dir when those functions are required.

## Docker
docker-compose.yml mounts /roms read-only and /saves read-write. Set
SERVER_EMUS_ROMS_DIR, SERVER_EMUS_SAVES_DIR and SERVER_EMUS_PORT in local
environment configuration before starting a new instance. The supplied auto-root
command has no token: mounting /saves writable alone does not enable PUT.
For an already running instance inspect health and mounts before considering any
restart. No redeployment is needed for documentation changes.

## Use and configure the client
Open http://server:8787/admin/ for the admin shell. Protected API operations need
the configured bearer; the shell keeps it only in tab sessionStorage. Read health
capabilities instead of assuming administration is enabled.
Use /api/v1/systems and /api/v1/games?system=nes for catalog discovery.
The native client's sync_server_catalog.py exports the server's shelf TSV and
creates emus:// URIs. The client must use an authority reachable from its network.
Never use NAS filesystem paths as client URIs.

## Storage, saves and security
ROM libraries remain read-only. Relative descriptor sidecars are resolved under
the same library and game anchor. Save endpoints use separate storage and require
a configured token for writes; a successful health response is not a save test.
Keep save backups independent of catalog rescans. Save-state compatibility belongs
to each engine/revision, not the transport protocol.
Plain HTTP bearer traffic is suitable only on a trusted isolated LAN; do not
publish this service to the Internet. ROMs, BIOS, covers and cheat files remain
user-supplied with their own rights and provenance.

## Observed service and limits
On 2026-12-28 the existing NAS service responded successfully on its current port.
Health advertised Range, multi-range, shelf TSV and discovery. It advertised
save_sync_writes=false, catalog_rebuild=false and library_editing=false.
Those flags are configuration state, not missing endpoint implementations.
No ROM transfer, save write, restart or catalog rebuild was performed in this review.
Library totals are inventory counts and never emulator compatibility counts.
Physical PS5 random-access testing and comparable SMB/LAN benchmarks remain open.

For transport failures inspect health, authorization, HTTP status, ETag and
/api/v1/metrics. If-Match failure means reopen, not silently accept mixed bytes.
Measure cold/warm random-read latency, bytes and full-GET fallbacks under the same
content/cache/network conditions before claiming superiority to SMB.
