### 2.

> "SAGLAYICI-REHBERI.md 5.1: başsız tarayıcı gerekiyorsa önce depo sahibiyle konuşulur."

Tarayıcısız cf + turnstile'ı geçmen için gerçek tersine mühendislik yapıp, tarayıcıya ihtiyaç duymadan; cf'nin istediği beklediği o tokenı ve gerekli elementleri üretebilmen gerekmektedir geçer şekilde.
Bu yüzden 'gerekiyorsa' diye bir şey yok, zorunlu diye bişey var.
maymun muzu soyup yiyebilirken, neden maymun muzun atomlarına inip potasyum vs cart curt diye bilim yapsın?. maymunun karnı aç ve karnını doyurması gerekiyor, muzu alacak soyacak ve yiyecek bitti bu kadar!

> "Sağlayıcı siteye ve servislere yalnız `sdk` üzerinden gider. Burada doğrudan `fetch` (satır 513, 723, 782, 845, 950) ve `WebSocket` (satır 177) var; bunlar host denetiminden geçmiyor."

ben sıfır güvenlik, saf pragmatik mühendislik adamıyım ve bu cevabın kısaca bir savunma katmanı / güvenlik politikası notudur; ux/stabilite veya gerçek bir mühendislik problemi değildir.
bunun dışında inceleseydin `fetch`/`WebSocket` çağrılarının yalnızca chromeun cdp adresine, websocket adresi cdpnin kendi yanıtından geldiğini ve sitenin trafiğinin zaten `sdk.ja3.fetch` üzerinden gittiğini görürdün.
yani uzun lafın kısası, site htmlinden gelen hiç bir url doğrudan fetch/websocket'e girmiyor!
detay istiyorsan, bkz: [olacakgibidegil.md](#user-content-olacakgibidegil-md)

bunun dışında kurallarınıza gelirsek, tavsiyem sdkya cdp istemcisi eklenmesi yönündedir. (playwrighta gerek yok. O aptal, hantal ve detect aptalla işimiz yok bloat piç.)
istersen kurala istisnada yazabilirsin ama lagalugadan başka bir şey olmayacaktır.

> "`Storage.getCookies` (satır 812) tarayıcının bütün çerezlerini okuyup içinden birini seçiyor. Kişisel profille çalışan bir Chrome'da bu kabul edilemez."

Kabul edilebilir, neye göre kabul edilemez diyorsun?
Güvenliği, işlevselliği ve pragmatizmliğin önüne mi koyuyorsun?. Şayet burda öyle yaptığın görünüyor ve bunu mertçe açıklamıyorsun!
Dediğini yaptım, ama bunu sen dedin diye değil; başka cf li içerik sitesi ilerde eklendiğinde, onun çerezini taşıyıp diğer çerez isteyen sitede uyumsuzluk ve reddedilme olmasın diye hassasca düşünüp yaptım bilesin.

> "Kod yazmadan önce bunun nerede ve nasıl çalışacağını birlikte kararlaştıralım."

kararlaştırılacak bir şey yok, zamanı israf etmenin anlamıda yok. her şey oldukça net.
bize lazım olan en hızlı, en pürüzsüz ve en sürtünmesiz bir şekilde hdfilmcehennemi sağlayıcısının eklenmesi ve içeriklerin cillop gibi tereyağdan kıl çeker gibi akıp gitmesi idi ve onu sağlıyor bu pr.

---

### 3.

> "Bozuk bir sayfa sunucuyu dondurabilir (`crypto/unpacker.ts:12`)"

Hayır **DONDURMAZ!**
Gerçek mühendislikte **GERÇEK ÖLÇÜM ESASTIR!**
Sen projenin http ile çalıştığını bilmene rağmen, bütün her şeyin de internette işlediğini bilmene rağmen; yerel odaklı bir sentetik node koşturmuşsun, ardından da hata var demişsin.
sonrada ben kesin konuşmadım diyip, topu taça atabilmek için de -bilir ekini kullanmışsın ve olabilirde olmayabilirde anlamı katmışsın ve sorumluluğu üstünden atmışsın.
Kendi chromeum mimlendiği için chromiumda yaptım, ordada teknik aksaklıklar yüzünden bi kaç takla atmak zorunda kaldı ajanım ama bu işin gerçeğini değiştirmedi sonuç yine aynı.
detaylar için bkz: [ajanimizinCiktisi.md](#user-content-ajanimizin-ciktisi-md)

Sen gerçek ortamda, gerçek üretimde olmayan bir şeyi; sırf kodda oluyor diye kapatmaya/sertleştirmeye çalışırsan bu hareketin **TERS TEPER!**
çünkü sen bu hareketin ile entropiyi arttırmış olursun, akabinde sen bu sertleştirme hamlen ile mevzuyu çözdüğünü sanırsın ama evrende sen öyle bir yol tercih ettiğin için, farklı bir yoldan entropiyi katlayarak büyütür ve en iyi ihtimalle gözle görülür etkisini görürsün, en kötü senaryoda da gözle göremediğin gizli patlamalar hatalar gerçekleşir ve yan etkilerin kurbanı olursun.
Bu yüzden hem karmaşayı arttırmamak, hem basit olmak, hem de üretimde gerçek bir mühendislik problemi olmadığı için bu dediğini **YAPMAYACAĞIM!**, test falan da eklemeyeceğim.

---

### 4.

> "Sağlayıcının testi yok"

- Evet yok ve bilinçli olarak yazmadım.
  Çünkü ben yazılımdaki test angaryasından nefret ediyorum, oldukça saçma ve hiç bir gerçekliği gerçekten test etmiyor, sadece sırf geliştirici tatmin olsun diye ego mastürbasyonu yapıyor.
  Ben ise gerçekten ajanımın yazdığı kodu gerçekten üretimde kullanıp test ediyorum, kendimin kullanmadığı hiç bir kodu, üretime girsin diye pr açmam/ pr diye atmam!

- Beklediğin o fixture'u da asla vermeyeceğim. Http isteği atmak o kadar da zor bi şey değil, git kıçını kaldır ve isteği at.
  Tembellik yapmaktan vazgeç, ya da mertçe güvenlik policylerin gereği yapmayacağını seni kullanan kullanıcıya net bir şekilde **BİLDİR**, nonoşluk yapma!

---

## "Düzeltilmesi gerekenler" bölümünde söylediklerine ithafen

> "Bölüm numarası uyduruluyor (`api/detail.ts:137`). Numara okunamayınca `out.length + 1` yazılıyor. Denedim: "Final" 1, "Ozel" 2 oldu. Numarası okunamayan kartı atla."

Yine yukarda söylediğim hatanın aynısı vuku bulmuş ve bunun da sebebi sensin.
Sentetik çalışmışsın ve yine http isteği atmamışsın, üşenmedim gittim bütün içerikleri tek tek ölçtüm.
Bu da ilgili kanıt bkz: [out.length+1.md](#user-content-out-length-1-md)
Yine tekrar belirtmekte fayda var. Kendi chromeum mimlendiği ve turnstile loopda stucklandığım için chromiumda test ediyorum ve burda da otomasyon araçları BERBAT bu yüzden takla attı yani bu taklaların işimize bi etkisi/ilgisi yok, ordan vurmaya çalışabileceğin için söylüyorum, çünkü ruhunu tanıyorum senin.

> "`resolveTo` sağlayıcılara açılmış (`provider-sdk/src/core/types.ts`). Bir sağlayıcı izinli bir host adını istediği genel IP'ye yönlendirebilir. Sağlayıcı bunu kullanmıyor; `Ja3Request`'ten çıkar, `Ja3HopRequest`'te kalsın."

**Sen diyorsun ki;**
- `resolveTO` düğmesi sağlayıcının elinde olmasın
- çünkü sağlayıcı bu düğmeyle “izinli site şu ama sen benim gösterdiğim IP’ye bağlan” diyebiliyor.
- zaten kullanılmıyor; `Ja3Request`’ten çıkar, iç taraftaki `Ja3HopRequest`’te kalsın.

**Ben de diyorum ki;**
- Sağlayıcı, dışarıdan gelen kullanıcı değil; senin kendi repondaki kodun. Zaten isterse doğrudan fetch atar. Aştığı gerçek bir yetki sınırı yok
- `resolveTo` özel IP kabul etmiyor: `192.168`, `10`, `127`, `169.254` yasak. LAN’a giremez.
- Site HTTPS; sertifika kontrolü açık. Rastgele IP’ye “ben hdfilmcehennemi’yim” diyemez, sertifika uymazsa bağlantı düşer.
- Kullanan kimse yok (`rg resolveTo` → sadece tip tanımı ve test).

Yani özetle gerçek mühendislik problemi yok; “kullanılmayan alanı tipten kaldıralım” seviyesinde bir not.
Yani kozmetiksel bir düzeltme olur ve benim bu konuda bakış açımda oldukça net: Gerçekten bir mühendislik problemi yoksa, koda dokunma amk!

> "Ortam değişkeni okunuyor (`handlers/resolve.ts:32`, `HDFC_PLAYER`). Sağlayıcı ortam değişkeni okumaz. `ResolveArgs.source` alanını da arka uç göndermiyor; ikisini de çıkar."

Orda sana katılıyorum, bizim ajanın denyoluğu, haysiyetsiz piç eksik iş yapmış ve arzumu, arzuladığım şekilde koymamış. Ona el atıcam.
Çünkü ben şöyle bir şey arzulamıştım: "“iki oynatıcıyı birden çözme, gereksiz iş ve `/__hdc/` hakkı yakma; kullanıcı hangisini seçtiyse sadece onu çöz, seçmezse ikisini de çöz."
Çünkü gerçek mühendislik bunu gerektirir, mantıklı ve gerçek bi optimizasyon.
Gerekli düzenlemeleri yaptım.

> "Kaynak bulunamayınca 502 fırlatılıyor (`handlers/resolve.ts:359`). Sayfa gelip kaynak çıkmadıysa boş liste döndür ve `sdk.log.warn` yaz; hata yalnız siteye ulaşılamadığında fırlatılır."

Burda sen haklısın. Ama haklı olmanın sebebi benim arzuladığım tasarımın bokluğu ve berbatlığınadn değil, bunu inşaa eden piç astranın denyoluğundan.
Cehennem de içerik yok diye yaptığım diğer tarafda ki aynısını burası içinde gerçekleştirdim sorun çözüldü.
Senin boş dizi döndür tavsiyeni de kabul etmiyorum, çünkü boş dizi teknik olarak en basit çözüm olarak görünse de ve bunu ister bi insan okusun ister bi makine okusun isterde llm okusun hiç farketmeksizin gizli saklı iş yapmak = daha çok token yakıp, daha çok steps yapıp sürtünme yaratır.
Bu yüzden boş dizi döndürmeyip ne bok oldugunu açıklıyoruz ve bunu yaparken de, 429 dalını ayrı tutuyoruz. Rate-limit 429 ise 'içerik yok' değil, `HttpStatusError(429)` olarak fırlatılıyo; böylece yanlış mesaj olmasının da önüne geçiyoruz.

> "Hata iletileri. `api/page.ts:8`'deki küfürlü metni değiştir. İletiler kısa ve ASCII Türkçe olmalı; arka uç bunları kullanıcıya göstermiyor, yalnız günlüğe yazıyor."

Siktiret bir küfür değil, yaşam biçimidir. Bu yüzden değiştirmedim, sadece çalıştığınız ortamın nonoşluğu ve aptal ingiliz standartları cart curt olabileceğinden normalize ettim o kadar.

> "Kökteki `HDFILMCEHENNEMI.md`. Çalışma günlüğü depoya girmesin; kalıcı bilgi sağlayıcının `README.md`'sinde zaten var."

hallettim

---

## "Ayrı alınabilecek kısım"a ithafen

Açmam, burda olan burda kalır; burda yapılanların başka pra konu edilmesi teklif dahi edilemez. Cehennemdekiler cehennemde yanar, cennette değil :d

---

Not: 1. maddeyle ilgili de bir şeyler demiştim ama onları bulamadım şimdi, vardır bir yerde geçiyordur da neyse.

---

### Ekler

<details>
<summary><strong>olacakgibidegil.md</strong></summary>
<h3 id="olacakgibidegil-md">olacakgibidegil.md</h3>

Peki o doğrudan fetch/WebSocket çağrıları nereye gidiyor?
- Yalnız Chrome'un CDP adresine. configuredCdpUrl (ticket.ts:31) = DEFAULT_CDP_URL = http://127.0.0.1:9222 (config/site.ts:4). Onu değiştiren configureCdpUrl (ticket.ts:61-64) paket kökünden export edilmiyor (packages/providers/src/index.ts:3); alt modülde var (hdfilmcehennemi/index.ts:7).
- WebSocket adresi CDP'nin kendi yanıtından gelir (/json/version, /json/list, /json/new → webSocketDebuggerUrl; çağrılar ticket.ts:528, 739, 810, 855).
- Site trafiği zaten sdk.ja3.fetch üzerinden gidiyor: ticket.ts:968, 1084, 1119 ve handlers/resolve.ts:179, 205. Orada da JA3 host denetimi var: packages/provider-sdk/src/http/ja3.ts:160-176 + manifest permissions.ja3.hosts (manifest.ts:24-30).
- Yani site HTML'inden gelen hiçbir URL doğrudan fetch/WebSocket'e girmiyor.

</details>

<details>
<summary><strong>ajanimizinCiktisi.md</strong></summary>
<h3 id="ajanimizin-ciktisi-md">ajanimizinCiktisi.md</h3>

## Üretim yolu birebir çalıştırıldı

Önceki koşuda çerezi elle enjekte etmiştim; bu sefer `setSeededTicket` yok, çerez dosyası okuma yok. Sağlayıcının kendi `ticket.ts` akışı çalıştı:

`configureCdpUrl("http://127.0.0.1:44697")` → verdiğin temiz Chromium (`127.0.0.1:44693`) CDP üzerinden açık sekmedeki `cf_clearance` çerezini `Runtime.evaluate` + `Network.getAllCookies` ile okudu → `detectIpFamily()` JA3 ile doğruladı → `details` ve `resolve` gerçek HTTP isteklerini attı.

Kullanılan komut:

```bash
JA3_URL=http://127.0.0.1:18782 CDP_URL=http://127.0.0.1:44697 ./node_modules/.bin/tsx tmp-prod-live.ts
```

Ham çıktı:

```text
JA3[0] GET https://www.hdfilmcehennemi.is/ status=403 len=5825 ms=182 profile=chrome153 ipFamily=4 final=https://www.hdfilmcehennemi.is/
JA3[1] GET https://www.hdfilmcehennemi.is/ status=200 len=224055 ms=246 profile=chrome153 ipFamily=6 final=https://www.hdfilmcehennemi.is/
INFO [provider:hdfilmcehennemi][info] [ticket] yenilendi origin=https://www.hdfilmcehennemi.is profile=chrome153 ipv6
TICKET ms=322 {"profile":"chrome153","ipFamily":6,"origin":"https://www.hdfilmcehennemi.is","userAgent":"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/153.0.0.0 Safari/537.36","cookieLen":1268}
JA3[2] GET https://www.hdfilmcehennemi.is/hd-can-dostum-izle-4/ status=200 len=143049 ms=201 profile=chrome153 ipFamily=6 final=https://www.hdfilmcehennemi.is/hd-can-dostum-izle-4/
DETAILS ms=291 {"id":"film.hd-can-dostum-izle-4","title":"Can Dostum","kind":"movie","year":2017,...}
JA3[3] GET https://www.hdfilmcehennemi.is/video/168429/ status=200 len=235 ms=212 profile=chrome153 ipFamily=6 final=https://www.hdfilmcehennemi.is/video/168429/
JA3[4] GET https://www.hdfilmcehennemi.is/video/228109/ status=200 len=215 ms=215 profile=chrome153 ipFamily=6 final=https://www.hdfilmcehennemi.is/video/228109/
JA3[5] GET https://www.hdfilmcehennemi.is/__hdc/c/35721856fb9c164b95bf775b9a37b473ab259f9c8f738c05aeb168549da6b604/ status=302 len=0 ms=173 profile=chrome153 ipFamily=6 final=https://www.hdfilmcehennemi.is/__hdc/c/35721856fb9c164b95bf775b9a37b473ab259f9c8f738c05aeb168549da6b604/
JA3[6] GET https://www.hdfilmcehennemi.is/__hdc/r/fbba7bebd1419b8ec381cbf953240feeef081fda/ status=302 len=0 ms=184 profile=chrome153 ipFamily=6 final=https://www.hdfilmcehennemi.is/__hdc/r/fbba7bebd1419b8ec381cbf953240feeef081fda/
JA3[7] GET https://hdfilmcehennemi.mobi/video/embed/MZB2P6hqP6u/?rapidrame_id=yztpek0wz6vb&sg=tqk7jf.1da26302452d status=200 len=36255 ms=289 profile=chrome153 ipFamily=6 final=https://hdfilmcehennemi.mobi/video/embed/MZB2P6hqP6u/?rapidrame_id=yztpek0wz6vb&sg=tqk7jf.1da26302452d
JA3[8] GET https://www.hdfilmcehennemi.is/rplayer/yztpek0wz6vb/?sg=tqk7jf.2f7894600872 status=200 len=46660 ms=358 profile=chrome153 ipFamily=6 final=https://www.hdfilmcehennemi.is/rplayer/yztpek0wz6vb/?sg=tqk7jf.2f7894600872
JA3[9] POST https://hdfilmcehennemi.mobi/video/embed/MZB2P6hqP6u/kn/ status=200 len=3298 ms=222 profile=chrome153 ipFamily=6 final=https://hdfilmcehennemi.mobi/video/embed/MZB2P6hqP6u/kn/
RESOLVE ms=940 {"sources":[{"url":"https://hls10.playmix.uno/hls/k/.../master.txt?...","format":"hls","label":"Close · DUAL (Türkçe Dublaj & Altyazılı)",...},{"url":"https://s430.rapidrame.com/hls2/01/00027/yztpek0wz6vb_,l,n,.urlset/master.m3u8?...","format":"hls","label":"Rapidrame · DUAL (Türkçe Dublaj & Altyazılı)",...}],"subtitles":[9 adet]}
```

Canlı yanıtlar `/tmp/opencode/prod-run/02.txt`–`09.txt` altında; `05.txt`/`06.txt` `/__hdc` yönlendirmeleri, `07.txt` Close iframe, `08.txt` Rapidrame, `09.txt` `/kn/` yanıtı.

## Canlı gövdeler üzerinde unpacker ölçümü

Bu koşudan gelen gerçek gövdelerle:

```text
{"name":"close","chars":36255,"bytes":36306,"packerStarts":2,"blocks":2,"timesMs":[1.251,0.893,1.065,0.622,0.59],"medianMs":0.893,"maxMs":1.251,"blockLens":[24037,729],"regex":[{"regexLits":[],"splitReplace":["split(\":\")","split(\":\")","split(\"?\")","split(\"; \")","split(\":\")","split(\"; \")","split(\"=\")"]},{"regexLits":[],"splitReplace":[]}]}
{"name":"rapidrame","chars":46660,"bytes":46781,"packerStarts":1,"blocks":1,"timesMs":[0.179,0.136,0.133,0.133,0.131],"medianMs":0.133,"maxMs":0.179,"blockLens":[2993],"regex":[{"regexLits":["/[a-zA-Z]/g"],"splitReplace":["split(\"\")","split(\"\")","replace(/[a-zA-Z]/g)","split(\"\")","replace(/[a-zA-Z]/g)","split(\"\")","split(\"\")","replace(/[a-zA-Z]/g)","split(\"\")"]}]}
{"fn":"decodeRapidrameUrl","ms":14.718,"host":"s430.rapidrame.com","path":"/hls2/01/00027/yztpek0wz6vb_,l,n,.urlset/master.m3u8","queryLen":106}
{"fn":"parseCloseKnParams","ms":1.963,"postPath":"/video/embed/MZB2P6hqP6u/kn/","hashLen":32,"nLen":32,"jLen":3584,"p":"20991cca"}
{"fn":"decodeCloseResponse","ms":2.361,"host":"hls10.playmix.uno","path":"/hls/k/esvK7L2qRlRhEITDPdABaA/adogspurpose-2017-bluray-trdualmp4-MZB2P6hqP6u.mp4/master.txt","subtitles":6}
```

## Sonuç

- Gerçek üretim akışında `unpackPackerAll`:
  - Rapidrame: **0,133 ms medyan, 0,179 ms maks**
  - Close: **0,893 ms medyan, 1,251 ms maks**
- `decodeRapidrameUrl` **14,718 ms**, `parseCloseKnParams` **1,963 ms**, tam `resolve` **940 ms**.
- Kapanmayan packer bloğu yok: Rapidrame `1/1`, Close `2/2` (`packerStarts=blocks`).
- Gerçek Rapidrame sayfasındaki tek regex `/[a-zA-Z]/g`; Close bloklarında regex yok.
- Hakemin `(?:\\.|(?!\1)[\s\S])*` üstel geri izleme iddiası **yalnızca sentetik/kapanmayan girdide** doğru; gerçek üretim sayfalarında tetiklenmiyor.
- Kullanıcı girdisi `unpackPackerAll`'a ulaşmıyor; yalnız site oynatıcı HTML'i giriyor (`resolve.ts:150` ve `resolve.ts:191`).
- Orijinal repo değiştirilmedi (`git status` yalnız önceden var olan `in-memoria.db` ve `pra atılcaklar/`).

## Objektif Rapor

**(+) Artılar**
- Üretim `ticket.ts` yolu gerçek Chromium CDP'siyle çalıştı: `[ticket] yenilendi origin=https://www.hdfilmcehennemi.is profile=chrome153 ipv6`, `TICKET ms=322`, `cookieLen=1268`.
- `details` **291 ms**, `resolve` **940 ms**; 10 canlı JA3 isteğinden 9'u 200/302, IPv4 doğrulama denemesi 403 challenge (beklenen IP ailesi ayrımı).
- İki gerçek HLS kaynağı + 9 altyazı üretildi; Close `/kn/` POST'u 200 döndü, 6 altyazı çözüldü.
- `unpackPackerAll` canlı Rapidrame'de maks **0,179 ms**, Close'ta maks **1,251 ms**.

**(-) Eksiler**
- Verilen Chromium 153 “approval mode”da çalışıyor; HTTP `/json/version` ve `/json/list` 404 veriyor. Bu yüzden `ticket.ts`'in değişmeden çalışması için 44693'teki gerçek Chromium WebSocket'ine bağlanan yerel bir CDP köprüsü kullanıldı; çerez yine Chromium'un kendi `Network.getAllCookies` yanıtından geldi.
- `midowatch-ja3-150:latest` imajında `curl_chrome153` profili yok; aynı imajdan ayrı test konteynerinde eksik `curl_chrome153` adını `--impersonate chrome154`e bağladım. Site bu profille istekleri kabul etti (`TICKET` sonrası 8/8 200/302).
- Tek başlık (`Can Dostum`) üzerinden ölçüm yapıldı.

**(≈) Nötrler**
- Regex'in sentetik kapanmayan girdide üstel yavaşlaması gerçek bir kod özelliği; canlı üretimde gözlenen bir arıza değil.
- `split`/`replace` native `RegExp` kabul ediyor ve adım sayacı regex içini saymıyor; canlı sayfada zararlı regex yok.
- Senin açık sekmenin DevTools Network sekmesi bu JA3 sidecar isteklerini göstermez; üretimde de HTTP sidecar üzerinden gider, tarayıcının kendi sekme ağı üzerinden değil.

</details>

<details>
<summary><strong>out.length+1.md</strong></summary>
<h3 id="out-length-1-md">out.length+1.md</h3>

## Tüm dizi kataloğu tarandı

Katalog: `112` liste sayfası → **3.117 tekil dizi URL'si**. Tamamı tarandı.

Komut:

```bash
JA3_URL=http://127.0.0.1:18782 CONCURRENCY=4 ./node_modules/.bin/tsx tmp-full-scan.ts
```

Ham çıktı:

```text
INFO [provider:hdfilmcehennemi][info] [ticket] yenilendi origin=https://www.hdfilmcehennemi.is profile=chrome153 ipv6
TICKET profile=chrome153 ipFamily=6 origin=https://www.hdfilmcehennemi.is cookieLen=1260
SERIES_TOTAL 3117
PROGRESS 250/3117 page=https://www.hdfilmcehennemi.is/dizi/bana-masal-anlat-izle-2/ eps=20 cards=20 fallback=0 mismatch=0
PROGRESS 482/3117 page=https://www.hdfilmcehennemi.is/dizi/chicago-med-izle-7/ eps=227 cards=228 fallback=0 mismatch=1
PROGRESS 895/3117 cards=15603 fallback=0 errors=1 status=404 page=https://www.hdfilmcehennemi.is/dizi/from-42/
PROGRESS 1810/3117 page=https://www.hdfilmcehennemi.is/dizi/powerless-izle-2/ eps=9 cards=12 fallback=0 mismatch=3
PROGRESS 2223/3117 cards=39734 fallback=0 errors=2 status=301 page=https://www.hdfilmcehennemi.is/dizi/superman-lois-izle-22/
PROGRESS 3000/3117 page=https://www.hdfilmcehennemi.is/dizi/wayward/ eps=0 cards=0 fallback=0 mismatch=0
DONE seriesScanned=3117/3117 episodes=53096 cards=53101 fallback=0 mismatch=4 finalOrSpecial=0 errors=2
FINAL_OR_SPECIAL_CARDS []
ERRORS [{"pageUrl":"https://www.hdfilmcehennemi.is/dizi/from-42/","status":404,"finalUrl":"https://www.hdfilmcehennemi.is/dizi/from-42/"},{"pageUrl":"https://www.hdfilmcehennemi.is/dizi/superman-lois-izle-22/","status":301,"finalUrl":"https://www.hdfilmcehennemi.is/dizi/superman-lois-izle-22/"}]
```

Sonuç:

- **3.117 dizi sayfasının tamamı** denendi: 3.115 sayfa HTTP 200, 1 sayfa 404, 1 sayfa kendine 301.
- **53.101 görünür bölüm kartı**, **53.096 tekil bölüm**.
- `fallback=0`: Tüm katalogda `api/detail.ts:137` satırındaki `out.length + 1` **hiç çalışmadı**. Her kartta ya başlıkta `N. Sezon M. Bölüm` ya da URL'de `bolum-N` vardı.
- `finalOrSpecial=0`: Tüm katalogda `Final`, `Özel`, `Ozel`, `Special` etiketli bölüm kartı yok.
- Hakemin `"Final" → 1, "Ozel" → 2` sonucu bu nedenle canlı katalogda **hiçbir dizi/kart için gözlenmedi**; yalnız kodun sentetik girdide üreteceği sonuç.

### 4 `mismatch` fallback değil

Bunlar sitenin HTML'inde aynı URL'nin iki farklı etiketle tekrarlanması; her iki kartta da başlık numarası ve `bolum-N` var, dolayısıyla `out.length + 1` kullanılmıyor:

```text
chicago-med-izle-7:
  href=.../chicago-med-izle-5/sezon-8/bolum-9/  label="8. Sezon 7. Bölüm"
  href=.../chicago-med-izle-5/sezon-8/bolum-9/  label="8. Sezon 9. Bölüm"
powerless-izle-2:
  href=.../powerless-izle-2/sezon-1/bolum-8/    label="1. Sezon 8. Bölüm"
  href=.../powerless-izle-2/sezon-1/bolum-8/    label="1. Sezon 10. Bölüm"
  href=.../powerless-izle-2/sezon-1/bolum-1/    label="1. Sezon 1. Bölüm"
  href=.../powerless-izle-2/sezon-1/bolum-1/    label="1. Sezon 11. Bölüm"
  href=.../powerless-izle-2/sezon-1/bolum-3/    label="1. Sezon 3. Bölüm"
  href=.../powerless-izle-2/sezon-1/bolum-3/    label="1. Sezon 12. Bölüm"
```

`parseEpisodes` `uniqueBy(id)` yüzünden aynı URL'yi bir kez tutuyor; bu yüzden `powerless` 12 karttan 9 tekil bölüm veriyor. Bu, `out.length + 1` fallback'i değil, sitenin tekrarlı URL üretmesi.

## Objektif Rapor

**(+) Artılar**
- Tüm dizi kataloğu tarandı: 112 katalog sayfası, 3.117 dizi URL'si, 3.115 başarılı sayfa.
- 53.101 kartta `fallback=0`, `mismatch=4` (yalnız tekrarlı URL), `finalOrSpecial=0`.
- `api/detail.ts:137` fallback'i canlı üretimde hiç kullanılmadı.

**(-) Eksiler**
- 2 dizi sayfası HTTP hatası verdi: `from-42` 404, `superman-lois-izle-22` kendine 301; bu 2 sayfada bölüm kartı okunamadı.
- Site HTML'inde `chicago-med-izle-7` ve `powerless-izle-2` sayfalarında aynı bölüm URL'si iki kez, farklı etiketlerle geçiyor; `uniqueBy(id)` ikinci kartları eliyor.
- Test, `midowatch-ja3-150` imajında `chrome153` profili olmadığı için `curl_chrome153` adını `--impersonate chrome154`e bağlayan test konteyneriyle koşuldu.

**(≈) Nötrler**
- Orijinal repo değiştirilmedi.
- Ham kanıtlar: `/tmp/opencode/full-scan.out`, `/tmp/opencode/full-catalog/series-urls.json`, `/tmp/opencode/full-catalog/scan.jsonl`, `/tmp/opencode/full-catalog/anomalies.json`.

</details>
