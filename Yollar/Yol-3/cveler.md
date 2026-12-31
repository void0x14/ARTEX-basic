# matomo — CVE ve Guvenlik Bulteni Kayitlari

Ana ozet: bkz(ozet) · Oruntu: bkz(oruntu#dagilim) · CWE Katalogu: bkz(cweler)

<h3 id="cve-2024-38766">CVE-2024-38766</h3>

- **Siddet:** `MEDIUM (CVSS 4.3)` | **Yayin:** `2025-01-02T12:01:08.282Z` | **Kaynaklar:** `CIRCL / cvelistV5`
- **Kok Hata (CWE):** bkz(cweler#cwe-352)
- **Etkilenen Urun/Paket:** `matomoteam / Matomo Analytics`
- **Baslik:** WordPress Matomo Analytics plugin <= 5.1.1 - Cross Site Request Forgery (CSRF) leading to Notice Dismissal vulnerability
- **Aciklama:** Cross-Site Request Forgery (CSRF) vulnerability in matomoteam Matomo Analytics matomo allows Cross Site Request Forgery.This issue affects Matomo Analytics: from n/a through <= 5.1.1.
- **Referanslar:**
  - https://patchstack.com/database/Wordpress/Plugin/matomo/vulnerability/wordpress-matomo-analytics-plugin-5-1-0-cross-site-request-forgery-csrf-leading-to-notice-dismissal-vulnerability?_s_id=cve

<h3 id="cve-2023-6923">CVE-2023-6923</h3>

- **Siddet:** `MEDIUM (CVSS 6.1)` | **Yayin:** `2024-02-20T18:56:24.446Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-79)
- **Etkilenen Urun/Paket:** `matomoteam / Matomo Analytics – Powerful, Privacy-First Insights for WordPress`, `matomo/matomo`
- **Baslik:** Matomo <= 4.15.3 - Reflected Cross-Site Scripting via idsite
- **Aciklama:** The Matomo Analytics – Ethical Stats. Powerful Insights. plugin for WordPress is vulnerable to Reflected Cross-Site Scripting via the idsite parameter in all versions up to, and including, 4.15.3 due to insufficient input sanitization and output escaping. This makes it possible for unauthenticated attackers to inject arbitrary web scripts in pages that execute if they can successfully trick a user into performing an action such as clicking on a link.
- **Referanslar:**
  - https://www.wordfence.com/threat-intel/vulnerabilities/id/2e2d54eb-c176-49c4-a4fc-833e17189cad?source=cve
  - https://plugins.trac.wordpress.org/changeset?sfp_email=&sfph_mail=&reponame=&old=3031495%40matomo&new=3031495%40matomo&sfp_email=&sfph_mail=

<h3 id="cve-2013-0195">CVE-2013-0195</h3>

- **Siddet:** `MEDIUM (CVSS 6.1)` | **Yayin:** `2019-11-20T14:31:59.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-79)
- **Etkilenen Urun/Paket:** `piwik`, `matomo/matomo`
- **Aciklama:** Cross-site Scripting (XSS) in Piwik before 1.10.1 allows remote attackers to inject arbitrary web script or HTML via unspecified vectors. NOTE: This is a different vulnerability than CVE-2013-0193 and CVE-2013-0194.
- **Referanslar:**
  - http://www.openwall.com/lists/oss-security/2013/01/17/15
  - https://security-tracker.debian.org/tracker/CVE-2013-0195
  - https://matomo.org/changelog/piwik-1-10/

<h3 id="cve-2013-0194">CVE-2013-0194</h3>

- **Siddet:** `MEDIUM (CVSS 6.1)` | **Yayin:** `2019-11-20T14:30:12.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-79)
- **Etkilenen Urun/Paket:** `piwik`, `matomo/matomo`
- **Aciklama:** Cross-site Scripting (XSS) in Piwik before 1.10.1 allows remote attackers to inject arbitrary web script or HTML via unspecified vectors. NOTE: This is a different vulnerability than CVE-2013-0193 and CVE-2013-0195.
- **Referanslar:**
  - http://www.openwall.com/lists/oss-security/2013/01/17/15
  - https://security-tracker.debian.org/tracker/CVE-2013-0194
  - https://matomo.org/changelog/piwik-1-10/

<h3 id="cve-2013-0193">CVE-2013-0193</h3>

- **Siddet:** `MEDIUM (CVSS 6.1)` | **Yayin:** `2019-11-20T14:26:54.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-79)
- **Etkilenen Urun/Paket:** `piwik`, `matomo/matomo`
- **Aciklama:** Cross-site Scripting (XSS) in Piwik before 1.10.1 allows remote attackers to inject arbitrary web script or HTML via unspecified vectors. NOTE: This is a different vulnerability than CVE-2013-0194 and CVE-2013-0195.
- **Referanslar:**
  - https://security-tracker.debian.org/tracker/CVE-2013-0193
  - http://www.openwall.com/lists/oss-security/2013/01/17/15
  - https://matomo.org/changelog/piwik-1-10/

<h3 id="cve-2019-12215">CVE-2019-12215</h3>

- **Siddet:** `MEDIUM (CVSS 4.3)` | **Yayin:** `2019-05-20T15:47:34.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-209)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** A full path disclosure vulnerability was discovered in Matomo v3.9.1 where a user can trigger a particular error to discover the full path of Matomo on the disk, because lastError.file is used in plugins/CorePluginsAdmin/templates/safemode.twig. NOTE: the vendor disputes the significance of this issue, stating "avoid reporting path disclosures, as we don't consider them as security vulnerabilities.
- **Referanslar:**
  - https://github.com/matomo-org/matomo/issues/14464

<h3 id="cve-2015-7816">CVE-2015-7816</h3>

- **Siddet:** `HIGH (CVSS 7.5)` | **Yayin:** `2015-11-16T19:00:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd, CVE.org API (5.1)`
- **Kok Hata (CWE):** Etiketlenmemis
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** The DisplayTopKeywords function in plugins/Referrers/Controller.php in Piwik before 2.15.0 allows remote attackers to conduct PHP object injection attacks, conduct Server-Side Request Forgery (SSRF) attacks, and execute arbitrary PHP code via a crafted HTTP header.
- **Referanslar:**
  - http://karmainsecurity.com/KIS-2015-10
  - http://seclists.org/fulldisclosure/2015/Nov/15
  - http://packetstormsecurity.com/files/134220/Piwik-2.14.3-PHP-Object-Injection.html
  - https://piwik.org/changelog/piwik-2-15-0/
  - http://www.securityfocus.com/archive/1/536839/100/0/threaded

<h3 id="cve-2015-7815">CVE-2015-7815</h3>

- **Siddet:** `HIGH (CVSS 7.5)` | **Yayin:** `2015-11-16T19:00:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-22)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** Directory traversal vulnerability in core/ViewDataTable/Factory.php in Piwik before 2.15.0 allows remote attackers to include and execute arbitrary local files via the viewDataTable parameter.
- **Referanslar:**
  - http://packetstormsecurity.com/files/134219/Piwik-2.14.3-Local-File-Inclusion.html
  - https://piwik.org/changelog/piwik-2-15-0/
  - http://www.securityfocus.com/archive/1/536838/100/0/threaded
  - http://karmainsecurity.com/KIS-2015-09
  - http://seclists.org/fulldisclosure/2015/Nov/14

<h3 id="cve-2013-2633">CVE-2013-2633</h3>

- **Siddet:** `MEDIUM (CVSS 5.0)` | **Yayin:** `2013-03-21T21:00:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd, OSV.dev API, GitHub Advisory DB`
- **Diger Kimlikler:** `GHSA-V8H8-93MX-82H5`
- **Kok Hata (CWE):** bkz(cweler#cwe-20)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`, `Packagist:matomo/matomo`
- **Baslik:** Piwik (now Matomo) Reveals Sensitive Information by Accepting Input from `POST` Requests
- **Aciklama:** Piwik before 1.11 accepts input from a POST request instead of a GET request in unspecified circumstances, which might allow attackers to obtain sensitive information by leveraging the logging of parameters.
- **Referanslar:**
  - http://piwik.org/blog/2013/03/piwik-1-11/
  - https://nvd.nist.gov/vuln/detail/CVE-2013-2633
  - https://github.com/matomo-org/matomo
  - https://web.archive.org/web/20130313093839/http://piwik.org/blog/2013/03/piwik-1-11
  - https://github.com/advisories/GHSA-v8h8-93mx-82h5

<h3 id="cve-2013-1844">CVE-2013-1844</h3>

- **Siddet:** `MEDIUM (CVSS 4.3)` | **Yayin:** `2013-03-21T21:00:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd, OSV.dev API, GitHub Advisory DB`
- **Diger Kimlikler:** `GHSA-5FPJ-6VQ6-FMWH`
- **Kok Hata (CWE):** bkz(cweler#cwe-79)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`, `Packagist:matomo/matomo`
- **Baslik:** Piwik (now Matomo) Vulnerable to Cross-Site Scripting (XSS)
- **Aciklama:** Cross-site scripting (XSS) vulnerability in Piwik before 1.11 allows remote attackers to inject arbitrary web script or HTML via unspecified vectors.
- **Referanslar:**
  - http://www.openwall.com/lists/oss-security/2013/03/12/4
  - http://piwik.org/blog/2013/03/piwik-1-11/
  - https://nvd.nist.gov/vuln/detail/CVE-2013-1844
  - https://github.com/matomo-org/matomo
  - https://web.archive.org/web/20130313093839/http://piwik.org/blog/2013/03/piwik-1-11
  - https://github.com/advisories/GHSA-5fpj-6vq6-fmwh

<h3 id="cve-2011-4941">CVE-2011-4941</h3>

- **Siddet:** `MEDIUM (CVSS 6.8)` | **Yayin:** `2012-09-18T18:00:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd, OSV.dev API, GitHub Advisory DB`
- **Diger Kimlikler:** `GHSA-2QR8-H6PQ-M27V`
- **Kok Hata (CWE):** bkz(cweler#cwe-269)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`, `Packagist:matomo/matomo`
- **Baslik:** Piwik (now Matomo) Vulnerable to Arbitrary Code Execution
- **Aciklama:** Unspecified vulnerability in Piwik 1.2 through 1.4 allows remote attackers with the view permission to execute arbitrary code via unknown attack vectors.
- **Referanslar:**
  - http://piwik.org/blog/2011/06/piwik-1-5-security-advisory/
  - http://www.openwall.com/lists/oss-security/2012/03/19/8
  - http://www.openwall.com/lists/oss-security/2012/03/18/1
  - https://nvd.nist.gov/vuln/detail/CVE-2011-4941
  - https://github.com/matomo-org/matomo
  - https://web.archive.org/web/20110626223028/http://piwik.org/blog/2011/06/piwik-1-5-security-advisory

<h3 id="cve-2012-4541">CVE-2012-4541</h3>

- **Siddet:** `MEDIUM (CVSS 4.3)` | **Yayin:** `2012-11-19T11:00:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-79)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** Cross-site scripting (XSS) vulnerability in Piwik before 1.9 allows remote attackers to inject arbitrary web script or HTML via unspecified vectors.
- **Referanslar:**
  - http://piwik.org/blog/2012/10/piwik-1-9/
  - http://www.openwall.com/lists/oss-security/2012/10/22/1
  - http://www.openwall.com/lists/oss-security/2012/10/23/2

<h3 id="cve-2011-0398">CVE-2011-0398</h3>

- **Siddet:** `MEDIUM (CVSS 6.4)` | **Yayin:** `2011-01-10T19:18:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-264)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** The Piwik_Common::getIP function in Piwik before 1.1 does not properly determine the client IP address, which allows remote attackers to bypass intended geolocation and logging functionality via (1) use of a private (aka RFC 1918) address behind a proxy server or (2) spoofing of the X-Forwarded-For HTTP header.
- **Referanslar:**
  - http://www.securityfocus.com/bid/45787
  - http://osvdb.org/70384
  - http://dev.piwik.org/trac/ticket/567
  - https://exchange.xforce.ibmcloud.com/vulnerabilities/64641
  - http://piwik.org/blog/2011/01/piwik-1-1-2/

<h3 id="cve-2011-3791">CVE-2011-3791</h3>

- **Siddet:** `MEDIUM (CVSS 5.0)` | **Yayin:** `2011-09-24T00:00:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-200)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** Piwik 1.1 allows remote attackers to obtain sensitive information via a direct request to a .php file, which reveals the installation path in an error message, as demonstrated by plugins/Widgetize/Widgetize.php and certain other files.
- **Referanslar:**
  - http://www.openwall.com/lists/oss-security/2011/06/27/6
  - http://code.google.com/p/inspathx/source/browse/trunk/paths_vuln/piwik-1.1
  - http://code.google.com/p/inspathx/source/browse/trunk/paths_vuln/%21_README

<h3 id="cve-2011-0401">CVE-2011-0401</h3>

- **Siddet:** `MEDIUM (CVSS 5.0)` | **Yayin:** `2011-01-10T19:18:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-264)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** Piwik before 1.1 does not properly limit the number of files stored under tmp/sessions/, which might allow remote attackers to cause a denial of service (inode consumption) by establishing many sessions.
- **Referanslar:**
  - http://www.securityfocus.com/bid/45787
  - http://dev.piwik.org/trac/ticket/1910
  - http://dev.piwik.org/trac/ticket/1279#comment:13
  - http://piwik.org/blog/2011/01/piwik-1-1-2/
  - https://exchange.xforce.ibmcloud.com/vulnerabilities/64638
  - http://osvdb.org/70381

<h3 id="cve-2011-0400">CVE-2011-0400</h3>

- **Siddet:** `MEDIUM (CVSS 5.0)` | **Yayin:** `2011-01-10T19:18:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-16)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** Cookie.php in Piwik before 1.1 does not set the secure flag for the session cookie in an https session, which makes it easier for remote attackers to capture this cookie by intercepting its transmission within an http session.
- **Referanslar:**
  - http://www.securityfocus.com/bid/45787
  - http://osvdb.org/70382
  - http://dev.piwik.org/trac/ticket/1795
  - http://piwik.org/blog/2011/01/piwik-1-1-2/
  - https://exchange.xforce.ibmcloud.com/vulnerabilities/64639

<h3 id="cve-2011-0399">CVE-2011-0399</h3>

- **Siddet:** `MEDIUM (CVSS 4.3)` | **Yayin:** `2011-01-10T19:18:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd, CVE.org API (5.1)`
- **Kok Hata (CWE):** Etiketlenmemis
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** Piwik before 1.1 does not prevent the rendering of the login form inside a frame in a third-party HTML document, which makes it easier for remote attackers to conduct clickjacking attacks via a crafted web site.
- **Referanslar:**
  - http://www.securityfocus.com/bid/45787
  - http://dev.piwik.org/trac/ticket/1679
  - http://piwik.org/blog/2011/01/piwik-1-1-2/
  - https://exchange.xforce.ibmcloud.com/vulnerabilities/64640
  - http://osvdb.org/70383

<h3 id="cve-2011-0004">CVE-2011-0004</h3>

- **Siddet:** `MEDIUM (CVSS 4.3)` | **Yayin:** `2011-01-10T19:18:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-79)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** Multiple cross-site scripting (XSS) vulnerabilities in Piwik before 1.1 allow remote attackers to inject arbitrary web script or HTML via unspecified vectors.
- **Referanslar:**
  - http://openwall.com/lists/oss-security/2011/01/06/1
  - http://openwall.com/lists/oss-security/2011/01/06/15
  - http://www.securityfocus.com/bid/45659
  - http://www.vupen.com/english/advisories/2011/0013
  - http://piwik.org/blog/2011/01/professional-security-audit-in-piwik/
  - http://osvdb.org/70310

<h3 id="cve-2010-2786">CVE-2010-2786</h3>

- **Siddet:** `MEDIUM (CVSS 6.8)` | **Yayin:** `2010-08-02T21:00:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-22)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** Directory traversal vulnerability in Piwik 0.6 through 0.6.3 allows remote attackers to include arbitrary local files and possibly have unspecified other impact via directory traversal sequences in a crafted data-renderer request.
- **Referanslar:**
  - http://piwik.org/blog/2010/07/piwik-0-6-4-security-advisory/
  - http://piwik.org/changelog/
  - http://marc.info/?l=oss-security&m=128041221832498&w=2
  - http://www.osvdb.org/66759
  - http://www.vupen.com/english/advisories/2010/1971
  - http://marc.info/?l=oss-security&m=128032989120346&w=2

<h3 id="cve-2010-1453">CVE-2010-1453</h3>

- **Siddet:** `MEDIUM (CVSS 4.3)` | **Yayin:** `2010-05-07T17:43:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-79)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** Cross-site scripting (XSS) vulnerability in the Login form in Piwik 0.1.6 through 0.5.5 allows remote attackers to inject arbitrary web script or HTML via the form_url parameter.
- **Referanslar:**
  - http://piwik.org/blog/2010/04/piwik-0-6-security-advisory/
  - http://www.openwall.com/lists/oss-security/2010/05/05/3
  - http://www.vupen.com/english/advisories/2010/1079
  - http://www.openwall.com/lists/oss-security/2010/05/05/4
  - http://secunia.com/advisories/39666

<h3 id="cve-2009-4140">CVE-2009-4140</h3>

- **Siddet:** `HIGH (CVSS 7.5)` | **Yayin:** `2009-12-22T22:00:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd, CVE.org API (5.1)`
- **Kok Hata (CWE):** Etiketlenmemis
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** Unrestricted file upload vulnerability in ofc_upload_image.php in Open Flash Chart v2 Beta 1 through v2 Lug Wyrm Charmer, as used in Piwik 0.2.35 through 0.4.3, Woopra Analytics Plugin before 1.4.3.2, and possibly other products, when register_globals is enabled, allows remote authenticated users to execute arbitrary code by uploading a file with an executable extension through the name parameter with the code in the HTTP_RAW_POST_DATA parameter, then acce...
- **Referanslar:**
  - http://www.securityfocus.com/bid/37314
  - http://www.osvdb.org/59051
  - http://packetstormsecurity.com/files/123494/wpslimstatex-exec.txt
  - http://www.openwall.com/lists/oss-security/2009/12/14/3
  - http://www.openwall.com/lists/oss-security/2009/12/14/1
  - http://packetstormsecurity.com/files/123493/wpseowatcher-exec.txt

<h3 id="cve-2009-4137">CVE-2009-4137</h3>

- **Siddet:** `HIGH (CVSS 7.5)` | **Yayin:** `2009-12-24T16:00:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-20)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** The loadContentFromCookie function in core/Cookie.php in Piwik before 0.5 does not validate strings obtained from cookies before calling the unserialize function, which allows remote attackers to execute arbitrary code or upload arbitrary files via vectors related to the __destruct function in the Piwik_Config class; php://filter URIs; the __destruct functions in Zend Framework, as demonstrated by the Zend_Log destructor; the shutdown functions in Zend Fra...
- **Referanslar:**
  - http://www.openwall.com/lists/oss-security/2009/12/14/2
  - http://piwik.org/blog/2009/12/piwik-response-to-shocking-news-in-php-exploitation/
  - http://www.suspekt.org/downloads/POC2009-ShockingNewsInPHPExploitation.pdf
  - http://www.openwall.com/lists/oss-security/2009/12/10/1
  - http://www.openwall.com/lists/oss-security/2009/12/09/2
  - http://dev.piwik.org/trac/changeset/1637

<h3 id="cve-2009-1085">CVE-2009-1085</h3>

- **Siddet:** `MEDIUM (CVSS 5.0)` | **Yayin:** `2009-03-25T18:00:00.000Z` | **Kaynaklar:** `CIRCL / cvelistV5, CIRCL / fkie_nvd`
- **Kok Hata (CWE):** bkz(cweler#cwe-264)
- **Etkilenen Urun/Paket:** `n/a`, `matomo/matomo`
- **Aciklama:** Piwik 0.2.32 and earlier stores sensitive information under the web root with insufficient access control, which allows remote attackers to obtain the API key and other sensitive information via a direct request for misc/cron/archive.sh.
- **Referanslar:**
  - http://www.openwall.com/lists/oss-security/2009/03/23/2
  - http://dev.piwik.org/trac/ticket/599
  - http://marco-ziesing.de/archives/35-Schluesselloch-in-Piwik.html

