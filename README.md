# NetWatchPing

**NetWatchPing** is a cross-platform TCP, TLS, and warm HTTP/2 server availability and latency monitor built in Go and Fyne.


<img width="1280" height="689" alt="5251214521936850390" src="https://github.com/user-attachments/assets/4ad5d6d1-ea35-4451-ab60-658f3d45c5e0" />

## Features

* **Live Monitoring:** Checks servers from `targets.json` every few seconds and displays live status, region, TCP latency, TLS handshake latency, and warm HTTP/2 ping.
* **True 1-RTT VPN Ping (Warm HTTP/2 `PING`):** Keeps a persistent HTTP/2 connection open to each server and sends lightweight 8-byte protocol-level `PING` frames — measuring real end-to-end 1-RTT latency over VPNs without requesting webpages or triggering anti-bot blocks.
* **Cold Connection Delay (TCP + TLS):** Shows both raw TCP dial time and full TLS handshake time alongside warm HTTP/2 ping so you can spot FakeIP adapters, slow handshakes, and silent DPI/routing timeouts.
* **Built-in Server Manager:** Add or delete servers directly from the GUI (just enter the domain name, e.g., `store.steampowered.com` — port `443` is handled automatically).
* **Optional GeoIP Support:** Place a `GeoIP.mmdb` database file next to the executable to display server country codes in the **Region** column. If the file is missing, the app runs seamlessly without it and displays `-`.
* **Zero Setup:** Automatically creates `targets.json` next to the executable on first launch.

## How to Download & Run

* **Windows:** Download `NetWatchPing.exe` from the [Releases](../../releases) page and run it.
* **Linux:** Download `NetWatchPing-linux` from the [Releases](../../releases) page, make it executable (`chmod +x NetWatchPing-linux`), and launch it (`./NetWatchPing-linux`).
* **Optional GeoIP:** If you want server country codes, download `GeoIP.mmdb` from the Releases page and place it in the same folder as the executable. *(Note: When using a VPN with FakeIP enabled, the Region column will show `-` because FakeIP addresses do not map to a physical country.)*

## Why TCP + TLS + Warm HTTP/2 Instead of ICMP or HTTP GET?

* **Bypasses ICMP Blocking & Proxy Limits:** Many cloud and gaming servers drop ICMP echo requests, and proxy VPN protocols (VLESS, Trojan, Hysteria2) do not forward raw ICMP end-to-end.
* **Beats FakeIP Local Handshakes:** Local TUN-mode VPN clients often accept TCP connections immediately in `1–7 ms` before forwarding traffic. Measuring the **TLS Handshake** and **HTTP/2 `PING`** forces traffic all the way through the tunnel to the real server.
* **No HTTP `GET` Overhead:** Unlike HTTP `GET`/`HEAD` requests, HTTP/2 `PING` frames never fetch a webpage — avoiding redirects, HTML payloads, server processing time, and Cloudflare/WAF 403 blocks.

## How to Read the Numbers

* **`Duration(TCP)`:** Measures raw TCP connection time. Without a VPN, this is close to your normal ping. With a TUN-mode VPN, your local client often accepts TCP immediately (`1–7 ms`), confirming the local tunnel is active.
* **`Duration(TLS)`:** Measures a fresh (cold) encrypted handshake with the real server. Over a VPN, this includes tunnel setup and remote handshake, so it is typically **~1.5× higher than raw proxy ping** — think of it as **real connection delay** when opening a new site.
  * **Under 150 ms:** Fast, clean route.
  * **150–300 ms:** Normal, usable VPN latency.
  * **300–500+ ms:** Distant server (e.g., US-hosted services from a European node) or congested/throttled route.
  * **`Timeout` (with `1–7 ms` TCP):** Your VPN accepted the request locally, but the remote server never replied (dead node, blocked domain, or broken routing rule).
* **`Duration(HTTP)`:** Measures true **1-RTT round-trip ping** over a warm HTTP/2 connection — the closest match to real network latency through a VPN.
  * **`No HTTP2 support`:** Normal for HTTP/1.1-only endpoints (such as `amazon.com`); use `Duration(TLS)` for those hosts.

---

*Built using Go package documentation from https://pkg.go.dev, Fyne guides from https://docs.fyne.io, and research assistance from Google AI.*

<img width="2560" height="1600" alt="122" src="https://github.com/user-attachments/assets/3edb0d3c-654b-497e-8eb9-4072c9470303" />

