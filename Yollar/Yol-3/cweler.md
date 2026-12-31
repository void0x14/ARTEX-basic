# matomo — CWE Kok Hata Katalogu

Ana ozet: bkz(ozet) · Oruntu dagilimi: bkz(oruntu#dagilim)

<h3 id="cwe-79">CWE-79 — Improper Neutralization of Input During Web Page Generation</h3>

- **Adet / Pay:** `8` aciklik (`40.0%`) | **Kok Hata Ailesi:** Girdi/Cikti Temizleme (XSS / Enjeksiyon)
- **MITRE CWE Tanimi:** The product does not neutralize or incorrectly neutralizes user-controllable input before it is placed in output that is used as a web page that is served to other users.
- **Bagli CVE'ler:**
  - bkz(cveler#cve-2023-6923) (`2024` · MEDIUM) — Matomo <= 4.15.3 - Reflected Cross-Site Scripting via idsite
  - bkz(cveler#cve-2013-0195) (`2019` · MEDIUM) — Cross-site Scripting (XSS) in Piwik before 1.10.1 allows remote attackers to inject arbitrary web script or HT...
  - bkz(cveler#cve-2013-0194) (`2019` · MEDIUM) — Cross-site Scripting (XSS) in Piwik before 1.10.1 allows remote attackers to inject arbitrary web script or HT...
  - bkz(cveler#cve-2013-0193) (`2019` · MEDIUM) — Cross-site Scripting (XSS) in Piwik before 1.10.1 allows remote attackers to inject arbitrary web script or HT...
  - bkz(cveler#cve-2013-1844) (`2013` · MEDIUM) — Piwik (now Matomo) Vulnerable to Cross-Site Scripting (XSS)
  - bkz(cveler#cve-2012-4541) (`2012` · MEDIUM) — Cross-site scripting (XSS) vulnerability in Piwik before 1.9 allows remote attackers to inject arbitrary web s...
  - bkz(cveler#cve-2011-0004) (`2011` · MEDIUM) — Multiple cross-site scripting (XSS) vulnerabilities in Piwik before 1.1 allow remote attackers to inject arbit...
  - bkz(cveler#cve-2010-1453) (`2010` · MEDIUM) — Cross-site scripting (XSS) vulnerability in the Login form in Piwik 0.1.6 through 0.5.5 allows remote attacker...

<h3 id="cwe-264">CWE-264 — Permissions, Privileges, and Access Controls</h3>

- **Adet / Pay:** `3` aciklik (`15.0%`) | **Kok Hata Ailesi:** Yetki / Kimlik / Erisim Kontrolu
- **Bagli CVE'ler:**
  - bkz(cveler#cve-2011-0398) (`2011` · MEDIUM) — The Piwik_Common::getIP function in Piwik before 1.1 does not properly determine the client IP address, which ...
  - bkz(cveler#cve-2011-0401) (`2011` · MEDIUM) — Piwik before 1.1 does not properly limit the number of files stored under tmp/sessions/, which might allow rem...
  - bkz(cveler#cve-2009-1085) (`2009` · MEDIUM) — Piwik 0.2.32 and earlier stores sensitive information under the web root with insufficient access control, whi...

<h3 id="cwe-20">CWE-20 — Improper Input Validation</h3>

- **Adet / Pay:** `2` aciklik (`10.0%`) | **Kok Hata Ailesi:** Diger / Karma Kok Hata
- **MITRE CWE Tanimi:** The product receives input or data, but it does not validate or incorrectly validates that the input has the properties that are required to process the data safely and correctly.
- **Bagli CVE'ler:**
  - bkz(cveler#cve-2013-2633) (`2013` · MEDIUM) — Piwik (now Matomo) Reveals Sensitive Information by Accepting Input from `POST` Requests
  - bkz(cveler#cve-2009-4137) (`2009` · HIGH) — The loadContentFromCookie function in core/Cookie.php in Piwik before 0.5 does not validate strings obtained f...

<h3 id="cwe-22">CWE-22 — Improper Limitation of a Pathname to a Restricted Directory</h3>

- **Adet / Pay:** `2` aciklik (`10.0%`) | **Kok Hata Ailesi:** Dosya / Yol / SSRF / Yonlendirme
- **MITRE CWE Tanimi:** The product uses external input to construct a pathname that is intended to identify a file or directory that is located underneath a restricted parent directory, but the product does not properly neutralize special elements within the pathname that can cause the pathname to resolve to a location that is outside of the...
- **Bagli CVE'ler:**
  - bkz(cveler#cve-2015-7815) (`2015` · HIGH) — Directory traversal vulnerability in core/ViewDataTable/Factory.php in Piwik before 2.15.0 allows remote attac...
  - bkz(cveler#cve-2010-2786) (`2010` · MEDIUM) — Directory traversal vulnerability in Piwik 0.6 through 0.6.3 allows remote attackers to include arbitrary loca...

<h3 id="cwe-16">CWE-16 — Configuration</h3>

- **Adet / Pay:** `1` aciklik (`5.0%`) | **Kok Hata Ailesi:** Diger / Karma Kok Hata
- **Bagli CVE'ler:**
  - bkz(cveler#cve-2011-0400) (`2011` · MEDIUM) — Cookie.php in Piwik before 1.1 does not set the secure flag for the session cookie in an https session, which ...

<h3 id="cwe-200">CWE-200 — Exposure of Sensitive Information to an Unauthorized Actor</h3>

- **Adet / Pay:** `1` aciklik (`5.0%`) | **Kok Hata Ailesi:** Bilgi Ifsasi / Kripto / Yapilandirma
- **MITRE CWE Tanimi:** The product exposes sensitive information to an actor that is not explicitly authorized to have access to that information.
- **Bagli CVE'ler:**
  - bkz(cveler#cve-2011-3791) (`2011` · MEDIUM) — Piwik 1.1 allows remote attackers to obtain sensitive information via a direct request to a .php file, which r...

<h3 id="cwe-209">CWE-209 — Generation of Error Message Containing Sensitive Information</h3>

- **Adet / Pay:** `1` aciklik (`5.0%`) | **Kok Hata Ailesi:** Bilgi Ifsasi / Kripto / Yapilandirma
- **MITRE CWE Tanimi:** The product generates an error message that includes sensitive information about its environment, users, or associated data.
- **Bagli CVE'ler:**
  - bkz(cveler#cve-2019-12215) (`2019` · MEDIUM) — A full path disclosure vulnerability was discovered in Matomo v3.9.1 where a user can trigger a particular err...

<h3 id="cwe-269">CWE-269 — Improper Privilege Management</h3>

- **Adet / Pay:** `1` aciklik (`5.0%`) | **Kok Hata Ailesi:** Yetki / Kimlik / Erisim Kontrolu
- **MITRE CWE Tanimi:** The product does not properly assign, modify, track, or check privileges for an actor, creating an unintended sphere of control for that actor.
- **Bagli CVE'ler:**
  - bkz(cveler#cve-2011-4941) (`2012` · MEDIUM) — Piwik (now Matomo) Vulnerable to Arbitrary Code Execution

<h3 id="cwe-352">CWE-352 — Cross-Site Request Forgery</h3>

- **Adet / Pay:** `1` aciklik (`5.0%`) | **Kok Hata Ailesi:** Durum / CSRF / Serilestirme / Is Mantigi
- **MITRE CWE Tanimi:** The web application does not, or cannot, sufficiently verify whether a request was intentionally provided by the user who sent the request, which could have originated from an unauthorized actor.
- **Bagli CVE'ler:**
  - bkz(cveler#cve-2024-38766) (`2025` · MEDIUM) — WordPress Matomo Analytics plugin <= 5.1.1 - Cross Site Request Forgery (CSRF) leading to Notice Dismissal vul...

