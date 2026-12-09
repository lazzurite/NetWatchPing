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
  
## How to Read the Numbers

* **`Duration(TCP)`:** Measures raw TCP connection time. Without a VPN, this is close to your normal ping. With a TUN-mode VPN, your local VPN client often accepts TCP immediately (`1–7 ms`), so this number only confirms the local tunnel is active.
* **`Duration(TLS)`:** Measures the full encrypted handshake with the real server. Over a VPN, this includes the tunnel setup and remote handshake, so it is typically **~1.5× higher than raw proxy ping** — think of it as **real connection delay** rather than single-trip ping.
  * **Under 150 ms:** Fast, clean route.
  * **150–300 ms:** Normal, usable VPN latency.
  * **300–500+ ms:** Distant server (e.g., US-hosted services from a European node) or congested/throttled route.
  * **`Timeout` (with `1–7 ms` TCP):** Your VPN accepted the request locally, but the remote server never replied (dead node, blocked domain, or broken routing rule).

  

---

*Built using Go package documentation from https://pkg.go.dev, Fyne guides from https://docs.fyne.io, and research assistance from Google AI.*


<img width="2560" height="1600" alt="NWPWork" src="https://github.com/user-attachments/assets/69213f97-068a-4318-8cd9-ad2e1c164f67" />

