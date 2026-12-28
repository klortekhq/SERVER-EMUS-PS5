# External ROM Server & PS5 Network Streaming References

Engineering review of open-source self-hosted game servers, console streaming
daemons, and PS5 network-mounting tools. Each project retains its own license
and copyright; **no code is copied from copyleft or unlicensed repositories**.
Only public protocol patterns and architectural insights inform our independent
Go standard-library implementation.

| Repository | License | Role / Strength | Decision for `SERVER-EMUS-PS5` |
|---|---|---|---|
| [rommapp/romm](https://github.com/rommapp/romm) | `AGPL-3.0` | Leading self-hosted ROM manager with REST/OpenAPI, saves, metadata, and browser play | **Inspired** (API discovery, metadata/cover separation, save-sync contract; keep server zero-dependency Go) |
| [s0liton/RommPS](https://github.com/s0liton/RommPS) | `GPL-3.0` | Jailbroken PS5 RomM client with bidirectional save sync and pluggable emulator profiles | **Inspired** (save sync with conflict protection via `If-Match` ETag and multi-system shelf export) |
| [JMBeresford/retrom](https://github.com/JMBeresford/retrom) | `GPL-3.0` | Centralized emulation library service syncing collections across multiple clients | **Inspired** (single catalog authority serving multiple device profiles) |
| [retronas/retronas](https://github.com/retronas/retronas) | `MIT` | Retro NAS appliance managing SMB/NFS/FTP/`ps3netsrv`/UDPBD | **Adapted concepts** (canonical system folder aliases & read-only ROM root separation) |
| [xakep666/ps3netsrv-go](https://github.com/xakep666/ps3netsrv-go) | `MIT` | Go rewrite of `ps3netsrv` with read-only default, idle timeouts, and `libchdr` support | **Reference** (Go single static binary, read-only default, future CHD hunk streaming) |
| [aldostools/ps3netsrv](https://github.com/aldostools/ps3netsrv) | `NOASSERTION` | Original `ps3netsrv` streaming daemon for PS3/PSX/PSP ISOs | **Research only** (protocol history; no code copied) |
| [a1ex4/ownfoil](https://github.com/a1ex4/ownfoil) | `AGPL-3.0` | Self-hosted Switch library shop server with multi-user auth and LAN discovery | **Inspired** (UDP LAN discovery beacon concept) |
| [sweenyxsky-oss/PS5-Network-Mounting](https://github.com/sweenyxsky-oss/PS5-Network-Mounting) | Unlicensed | Native PS5 in-process NFS/SMB (`libsmb2`) via linker `--wrap` under `/hostapp` | **Research only** (confirms in-process I/O hooks beat kernel mounts on PS5) |
| [XXD3V3L0P3RXX/BlackwireSMB](https://github.com/XXD3V3L0P3RXX/BlackwireSMB) | `GPL-3.0` | PS5 SMB backup streaming with sparse placeholders + ShadowMountPlus | **Research only** (sparse streaming concept for future large disc targets) |
| [Marice/ps5-smbd](https://github.com/Marice/ps5-smbd) | `GPL-3.0` | SMB2/3 server payload exposing PS5 `/data` and `/mnt` | **Complementary** (console-side file management, distinct from ROM streaming) |
| [ps5-payload-dev/websrv](https://github.com/ps5-payload-dev/websrv) | `GPL-3.0` | Lightweight PS5 HTTP/mDNS payload server on port `8080` | **Complementary** (mDNS/HTTP UX inspiration) |
| [NathanNeurotic/PS2-Servers](https://github.com/NathanNeurotic/PS2-Servers) | `AFL-3.0` | Multi-protocol PS2 server suite (SMB, UDPBD, UDPFS, NFS, HTTP) | **Reference** (protocol benchmarking baseline) |
| [arianrhodsandlot/retroassembly](https://github.com/arianrhodsandlot/retroassembly) | `MIT` | Self-hosted browser retro game cabinet with covers and sync | **Reference** (sibling artwork UX patterns) |
| [gaseous-project/gaseous-server](https://github.com/gaseous-project/gaseous-server) | `AGPL-3.0` | ROM manager with multi-source identification and web player | **Research only** |
| [Phalcode/gamevault-backend](https://github.com/Phalcode/gamevault-backend) | `NOASSERTION` | Self-hosted DRM-free library backend | **Research only** |
| [Garulf/emusync](https://github.com/Garulf/emusync) | Unlicensed | Self-hosted save sync design for EmuDeck | **Research only** |
| [sahlberg/libsmb2](https://github.com/sahlberg/libsmb2) | `NOASSERTION` | Userspace SMB2/3 client used by PS5 homebrew | **Complementary** (used in SMB baseline comparisons, not bundled in server) |
| [rtissera/libchdr](https://github.com/rtissera/libchdr) | `BSD-3-Clause` | Standalone reader for MAME CHDv1-v5 disc images | **Future adoption candidate** (hunk-level remote CHD inspection) |
