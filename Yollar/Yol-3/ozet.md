# Yol-3 Ozet — matomo (Modelsiz CVE + CWE + Oruntu)

- **Hedef:** `matomo` | **Tarih:** `2026-12-31 04:10:16` | **Sure:** `2038 ms` | **LLM Token:** `0`
- **Toplam Aciklik:** `23` | **CWE Etiketli:** `20` | **Tekil CWE:** `9`
- **Siddet Dagilimi:** `CRITICAL: 0` · `HIGH: 4` · `MEDIUM: 19` · `LOW: 0` · `BELIRSIZ: 0`
- **Onayli Kaynaklar:** CIRCL / cvelistV5 (23) · CIRCL / fkie_nvd (22) · OSV.dev API (3) · GitHub Advisory DB (3) · CVE.org API (5.1) (3) — bkz(oruntu#kaynaklar)

## Kok Hata Oruntusu (Hizli Bakis)

- **Oruntu Teshisi:** Tekrarlayan baskin kok hata (CWE-79 tek basina %40.0 pay aliyor) — tam analiz: bkz(oruntu#dagilim) · yil egilimi: bkz(oruntu#egilim) · bilesen yogunlugu: bkz(oruntu#bilesenler)

| Sira | CWE | Kok Hata Adi | Adet | Pay | Baglanti |
|---:|---|---|---:|---:|---|
| 1 | `CWE-79` | Improper Neutralization of Input During Web Page Generatio... | 8 | 40.0% | bkz(cweler#cwe-79) |
| 2 | `CWE-264` | Permissions, Privileges, and Access Controls | 3 | 15.0% | bkz(cweler#cwe-264) |
| 3 | `CWE-20` | Improper Input Validation | 2 | 10.0% | bkz(cweler#cwe-20) |
| 4 | `CWE-22` | Improper Limitation of a Pathname to a Restricted Director... | 2 | 10.0% | bkz(cweler#cwe-22) |
| 5 | `CWE-16` | Configuration | 1 | 5.0% | bkz(cweler#cwe-16) |
| 6 | `CWE-200` | Exposure of Sensitive Information to an Unauthorized Actor | 1 | 5.0% | bkz(cweler#cwe-200) |
| 7 | `CWE-209` | Generation of Error Message Containing Sensitive Informati... | 1 | 5.0% | bkz(cweler#cwe-209) |
| 8 | `CWE-269` | Improper Privilege Management | 1 | 5.0% | bkz(cweler#cwe-269) |

## One Cikan CVE Kayitlari (En Guncel / En Yuksek CVSS)

| CVE | Yil | Siddet / CVSS | CWE | Kisa Ozet | Detay |
|---|---|---|---|---|---|
| `CVE-2024-38766` | 2025 | MEDIUM (4.3) | bkz(cweler#cwe-352) | WordPress Matomo Analytics plugin <= 5.1.1 - Cross Site Request Forgery (C... | bkz(cveler#cve-2024-38766) |
| `CVE-2023-6923` | 2024 | MEDIUM (6.1) | bkz(cweler#cwe-79) | Matomo <= 4.15.3 - Reflected Cross-Site Scripting via idsite | bkz(cveler#cve-2023-6923) |
| `CVE-2013-0195` | 2019 | MEDIUM (6.1) | bkz(cweler#cwe-79) | Cross-site Scripting (XSS) in Piwik before 1.10.1 allows remote attackers ... | bkz(cveler#cve-2013-0195) |
| `CVE-2013-0194` | 2019 | MEDIUM (6.1) | bkz(cweler#cwe-79) | Cross-site Scripting (XSS) in Piwik before 1.10.1 allows remote attackers ... | bkz(cveler#cve-2013-0194) |
| `CVE-2013-0193` | 2019 | MEDIUM (6.1) | bkz(cweler#cwe-79) | Cross-site Scripting (XSS) in Piwik before 1.10.1 allows remote attackers ... | bkz(cveler#cve-2013-0193) |
| `CVE-2019-12215` | 2019 | MEDIUM (4.3) | bkz(cweler#cwe-209) | A full path disclosure vulnerability was discovered in Matomo v3.9.1 where... | bkz(cveler#cve-2019-12215) |
| `CVE-2015-7816` | 2015 | HIGH (7.5) | - | The DisplayTopKeywords function in plugins/Referrers/Controller.php in Piw... | bkz(cveler#cve-2015-7816) |
| `CVE-2015-7815` | 2015 | HIGH (7.5) | bkz(cweler#cwe-22) | Directory traversal vulnerability in core/ViewDataTable/Factory.php in Piw... | bkz(cveler#cve-2015-7815) |
| `CVE-2013-2633` | 2013 | MEDIUM (5.0) | bkz(cweler#cwe-20) | Piwik (now Matomo) Reveals Sensitive Information by Accepting Input from `... | bkz(cveler#cve-2013-2633) |
| `CVE-2013-1844` | 2013 | MEDIUM (4.3) | bkz(cweler#cwe-79) | Piwik (now Matomo) Vulnerable to Cross-Site Scripting (XSS) | bkz(cveler#cve-2013-1844) |
| `CVE-2011-4941` | 2012 | MEDIUM (6.8) | bkz(cweler#cwe-269) | Piwik (now Matomo) Vulnerable to Arbitrary Code Execution | bkz(cveler#cve-2011-4941) |
| `CVE-2012-4541` | 2012 | MEDIUM (4.3) | bkz(cweler#cwe-79) | Cross-site scripting (XSS) vulnerability in Piwik before 1.9 allows remote... | bkz(cveler#cve-2012-4541) |

## Bagli Dosyalar

- Kok hata oruntu analizi: bkz(oruntu)
- Tum CWE siniflari: bkz(cweler)
- Tum CVE kayitlari: bkz(cveler)
