# https://matomo.org — HTTP Basliklari, Cerezler ve Teknoloji

Ana ozet: bkz(ozet) · Ana sayfa: bkz(sayfalar#sayfa-1)

<h3 id="guvenlik-basliklari">Guvenlik Basliklari</h3>

**Mevcut:**
- `Content-Security-Policy`: `default-src 'none'; form-action 'self' https://login.microsoftonline.com https://madmimi.c...`
- `Strict-Transport-Security`: `max-age=63072000;`
- `X-Content-Type-Options`: `nosniff`
- `Permissions-Policy`: `accelerometer=(), ambient-light-sensor=(), autoplay=(self), battery=(), camera=(), display...`

**Eksik:**
- `X-Frame-Options`
- `Referrer-Policy`

<h3 id="cerezler">Set-Cookie Bayraklari</h3>

- Pasif GET yanitinda `Set-Cookie` gorulmedi.

<h3 id="teknoloji">Sunucu ve Katman Izleri</h3>

- `Server`: `Apache`
- `Via`: `1.1 alproxy, 1.1 a1d4ad519b82636fb566601a467b0194.cloudfront.net (CloudFront)`
