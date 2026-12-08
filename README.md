# NetWatchPing

**NetWatchPing** is a cross-platform TCP and TLS server availability and latency monitor built in Go and Fyne.

<img width="1658" height="1064" alt="5242363758275931099" src="https://github.com/user-attachments/assets/afa50e5e-d675-4689-abec-f465c0c2ea26" />

## Features

* **Live Monitoring:** Checks servers from `targets.json` every 5 seconds and displays live status, region, TCP latency, and TLS handshake latency.
* **True VPN Latency (TLS Ping):** Measures both raw TCP connection time and full TLS handshake time so you can see real end-to-end latency even behind TUN-mode VPNs.
* **Built-in Server Manager:** Add or delete servers directly from the GUI (just enter the domain name, e.g., `store.steampowered.com` — port `443` is handled automatically).
* **Optional GeoIP Support:** Place a `GeoIP.mmdb` database file next to the executable to display server country codes in the **Region** column. If the file is missing, the app runs seamlessly without it and displays `-`.
* **Zero Setup:** Automatically creates `targets.json` next to the executable on first launch.

## How to Download & Run

* **Windows:** Download `NetWatchPing.exe` from the [Releases](../../releases) page and run it.
* **Linux:** Download `NetWatchPing-linux` from the [Releases](../../releases) page, make it executable (`chmod +x NetWatchPing-linux`), and launch it (`./NetWatchPing-linux`).
* **Optional GeoIP:** If you want server country codes, download `GeoIP.mmdb` from the Releases page and place it in the same folder as the executable. *(Note: When using a VPN with FakeIP enabled, the Region column will show `-` because FakeIP addresses do not map to a physical country.)*

## Why TCP + TLS Instead of ICMP?

* **Bypasses ICMP Blocking:** Many gaming and cloud servers (such as Epic Games) drop ICMP echo requests to mitigate DDoS attacks, whereas TCP/TLS checks test the actual service port (`443`).
* **Exposes Real VPN Latency:** Local TUN-mode VPN clients often accept TCP connections locally in `1–3ms` before forwarding traffic through the tunnel. Because a local VPN client cannot forge a remote server's TLS `ServerHello`, measuring the **TLS Handshake** reveals the true end-to-end round-trip latency and catches routing/DPI timeouts.

---

*Built using Go package documentation from https://pkg.go.dev, Fyne guides from https://docs.fyne.io, and research assistance from Google AI.*

<img width="1658" height="1064" alt="5242363758275931099" src="https://github.com/user-attachments/assets/cb3d7e14-9d60-42a6-80f5-5e97ecd6bb7b" />
<img width="1658" height="1064" alt="5242363758275931099" src="https://github.com/user-attachments/assets/832d7d58-cd69-4e49-9502-071f29053a96" />
<img width="2560" height="1600" alt="NWPWork" src="https://github.com/user-attachments/assets/69213f97-068a-4318-8cd9-ad2e1c164f67" />

