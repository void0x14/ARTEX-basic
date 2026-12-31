# matomo — Kok Hata Oruntu Analizi (Modelsiz)

Ana ozete donus: bkz(ozet)

<h3 id="dagilim">CWE ve Kok Hata Ailesi Dagilimi</h3>

#### Aile Bazli Kumeleme

- **Girdi/Cikti Temizleme (XSS / Enjeksiyon):** `8` aciklik
- **Yetki / Kimlik / Erisim Kontrolu:** `4` aciklik
- **Diger / Karma Kok Hata:** `3` aciklik
- **Bilgi Ifsasi / Kripto / Yapilandirma:** `2` aciklik
- **Dosya / Yol / SSRF / Yonlendirme:** `2` aciklik
- **Durum / CSRF / Serilestirme / Is Mantigi:** `1` aciklik

#### Tekil CWE Siralamasi

- **CWE-79** (`8` adet · `40.0%`) — Improper Neutralization of Input During Web Page Generation · bkz(cweler#cwe-79) · Ornekler: bkz(cveler#cve-2023-6923) bkz(cveler#cve-2013-0195) bkz(cveler#cve-2013-0194) bkz(cveler#cve-2013-0193)
- **CWE-264** (`3` adet · `15.0%`) — Permissions, Privileges, and Access Controls · bkz(cweler#cwe-264) · Ornekler: bkz(cveler#cve-2011-0398) bkz(cveler#cve-2011-0401) bkz(cveler#cve-2009-1085)
- **CWE-20** (`2` adet · `10.0%`) — Improper Input Validation · bkz(cweler#cwe-20) · Ornekler: bkz(cveler#cve-2013-2633) bkz(cveler#cve-2009-4137)
- **CWE-22** (`2` adet · `10.0%`) — Improper Limitation of a Pathname to a Restricted Directory · bkz(cweler#cwe-22) · Ornekler: bkz(cveler#cve-2015-7815) bkz(cveler#cve-2010-2786)
- **CWE-16** (`1` adet · `5.0%`) — Configuration · bkz(cweler#cwe-16) · Ornekler: bkz(cveler#cve-2011-0400)
- **CWE-200** (`1` adet · `5.0%`) — Exposure of Sensitive Information to an Unauthorized Actor · bkz(cweler#cwe-200) · Ornekler: bkz(cveler#cve-2011-3791)
- **CWE-209** (`1` adet · `5.0%`) — Generation of Error Message Containing Sensitive Information · bkz(cweler#cwe-209) · Ornekler: bkz(cveler#cve-2019-12215)
- **CWE-269** (`1` adet · `5.0%`) — Improper Privilege Management · bkz(cweler#cwe-269) · Ornekler: bkz(cveler#cve-2011-4941)
- **CWE-352** (`1` adet · `5.0%`) — Cross-Site Request Forgery · bkz(cweler#cwe-352) · Ornekler: bkz(cveler#cve-2024-38766)

<h3 id="egilim">Yillara Gore Tekrar Egilimi</h3>

| Yil | CVE Adedi | O Yilin Baskin CWE'leri |
|---|---:|---|
| `2025` | 1 | bkz(cweler#cwe-352) (1) |
| `2024` | 1 | bkz(cweler#cwe-79) (1) |
| `2019` | 4 | bkz(cweler#cwe-79) (3) · bkz(cweler#cwe-209) (1) |
| `2015` | 2 | bkz(cweler#cwe-22) (1) |
| `2013` | 2 | bkz(cweler#cwe-20) (1) · bkz(cweler#cwe-79) (1) |
| `2012` | 2 | bkz(cweler#cwe-269) (1) · bkz(cweler#cwe-79) (1) |
| `2011` | 6 | bkz(cweler#cwe-264) (2) · bkz(cweler#cwe-16) (1) · bkz(cweler#cwe-200) (1) · bkz(cweler#cwe-79) (1) |
| `2010` | 2 | bkz(cweler#cwe-22) (1) · bkz(cweler#cwe-79) (1) |
| `2009` | 3 | bkz(cweler#cwe-20) (1) · bkz(cweler#cwe-264) (1) |

<h3 id="bilesenler">Tekrarlayan Bilesen ve Yuzey Yogunlugu</h3>

- **Eklenti / Plugin / Moduller:** `6` aciklik — bkz(cveler#cve-2024-38766) bkz(cveler#cve-2023-6923) bkz(cveler#cve-2019-12215) bkz(cveler#cve-2015-7816) bkz(cveler#cve-2011-3791)
- **Parametre / Sorgu / Filtre:** `6` aciklik — bkz(cveler#cve-2023-6923) bkz(cveler#cve-2015-7815) bkz(cveler#cve-2013-2633) bkz(cveler#cve-2010-1453) bkz(cveler#cve-2009-4140)
- **API / HTTP Uclari / Webhook:** `4` aciklik — bkz(cveler#cve-2023-6923) bkz(cveler#cve-2011-0398) bkz(cveler#cve-2009-4140) bkz(cveler#cve-2009-1085)
- **Yetki / Oturum / Admin Paneli:** `8` aciklik — bkz(cveler#cve-2023-6923) bkz(cveler#cve-2019-12215) bkz(cveler#cve-2011-4941) bkz(cveler#cve-2011-0401) bkz(cveler#cve-2011-0400)
- **Dosya / Yukleme / Sablon / Dizin:** `7` aciklik — bkz(cveler#cve-2019-12215) bkz(cveler#cve-2015-7815) bkz(cveler#cve-2011-3791) bkz(cveler#cve-2011-0401) bkz(cveler#cve-2010-2786)
- **Yonlendirme / URL / Baglanti:** `3` aciklik — bkz(cveler#cve-2015-7816) bkz(cveler#cve-2011-0398) bkz(cveler#cve-2010-1453)

<h3 id="kaynaklar">Kullanilan Onayli Kaynaklar (NVD 2.0 API YOK)</h3>

| Kaynak | Ham Kayit | Durum |
|---|---:|---|
| CIRCL / cvelistV5 | 23 | Veri alindi |
| CIRCL / fkie_nvd | 22 | Veri alindi |
| OSV.dev API | 3 | Veri alindi |
| GitHub Advisory DB | 3 | Veri alindi |
| CVE.org API (5.1) | 3 | Veri alindi |

