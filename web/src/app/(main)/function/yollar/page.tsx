"use client";

import * as React from "react";

import {
  AlertTriangleIcon,
  ArrowLeftIcon,
  ArrowUpRightIcon,
  DownloadIcon,
  FileTextIcon,
  GlobeIcon,
  HashIcon,
  LayersIcon,
  Link2Icon,
  PlayIcon,
  RefreshCwIcon,
  SearchIcon,
  ShieldAlertIcon,
} from "lucide-react";
import { toast } from "sonner";

import { Markdown } from "@/components/markdown";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Separator } from "@/components/ui/separator";
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { Spinner } from "@/components/ui/spinner";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { api } from "@/lib/api";
import type { YolFileDetail, YolName, YolOverviewItem, YolResolveResult } from "@/lib/types";
import { cn } from "@/lib/utils";

const YOL_ORDER: YolName[] = ["Yol-1", "Yol-2", "Yol-3", "Yol-4"];

const SEV_BADGE_TONE: Record<string, string> = {
  CRITICAL: "border-red-500/40 bg-red-500/10 text-red-600 dark:text-red-400",
  HIGH: "border-orange-500/40 bg-orange-500/10 text-orange-600 dark:text-orange-400",
  MEDIUM: "border-amber-500/40 bg-amber-500/10 text-amber-600 dark:text-amber-400",
  LOW: "border-sky-500/40 bg-sky-500/10 text-sky-600 dark:text-sky-400",
  BELIRSIZ: "border-border bg-muted text-muted-foreground",
};

export default function YollarPage() {
  const [rootDir, setRootDir] = React.useState("");
  const [yollar, setYollar] = React.useState<YolOverviewItem[]>([]);
  const [loading, setLoading] = React.useState(true);
  const [loadError, setLoadError] = React.useState("");

  const [activeYol, setActiveYol] = React.useState<YolName>("Yol-3");
  const [activeStem, setActiveStem] = React.useState<string>("ozet");
  const [fileDetail, setFileDetail] = React.useState<YolFileDetail | null>(null);
  const [fileLoading, setFileLoading] = React.useState(false);

  const [targetInput, setTargetInput] = React.useState("");
  const [runningYol1, setRunningYol1] = React.useState(false);
  const [runningYol3, setRunningYol3] = React.useState(false);
  const [runningYol4, setRunningYol4] = React.useState(false);
  const [exporting, setExporting] = React.useState(false);

  const [sheetOpen, setSheetOpen] = React.useState(false);
  const [sheetLoading, setSheetLoading] = React.useState(false);
  const [sheetError, setSheetError] = React.useState("");
  const [sheetStack, setSheetStack] = React.useState<YolResolveResult[]>([]);

  const currentYol = React.useMemo(
    () => yollar.find((y) => y.name === activeYol) ?? null,
    [yollar, activeYol],
  );

  const loadOverview = React.useCallback(async (preferredYol?: YolName) => {
    setLoading(true);
    setLoadError("");
    try {
      const resp = await api.yollarOverview();
      setRootDir(resp.root);
      setYollar(resp.yollar);
      if (preferredYol) {
        setActiveYol(preferredYol);
      } else {
        setActiveYol((prev) => {
          const cur = resp.yollar.find((y) => y.name === prev);
          if (cur && cur.files.length > 0) return prev;
          const firstNonEmpty = resp.yollar.find((y) => y.files.length > 0);
          return firstNonEmpty ? firstNonEmpty.name : prev;
        });
      }
      setTargetInput((prev) => {
        if (prev.trim()) return prev;
        const firstTarget = resp.yollar.find((y) => y.analytics.target)?.analytics.target;
        return firstTarget ?? "";
      });
    } catch (e) {
      setLoadError((e as Error).message);
    } finally {
      setLoading(false);
    }
  }, []);

  React.useEffect(() => {
    void loadOverview();
  }, [loadOverview]);

  const loadFile = React.useCallback(async (yol: YolName, stem: string) => {
    setFileLoading(true);
    try {
      const detail = await api.yollarFile(yol, stem);
      setFileDetail(detail);
      setActiveStem(detail.stem);
    } catch {
      setFileDetail(null);
    } finally {
      setFileLoading(false);
    }
  }, []);

  React.useEffect(() => {
    if (!currentYol || currentYol.files.length === 0) {
      setFileDetail(null);
      return;
    }
    const exists = currentYol.files.some((f) => f.stem === activeStem);
    const nextStem = exists ? activeStem : currentYol.files[0].stem;
    void loadFile(currentYol.name, nextStem);
  }, [currentYol, activeStem, loadFile]);

  const openBkz = React.useCallback(
    async (rawRef: string, push = true) => {
      setSheetOpen(true);
      setSheetLoading(true);
      setSheetError("");
      try {
        const res = await api.yollarOpen(activeYol, rawRef);
        setSheetStack((prev) => (push ? [...prev, res] : [res]));
      } catch (e) {
        setSheetError((e as Error).message);
      } finally {
        setSheetLoading(false);
      }
    },
    [activeYol],
  );

  const runYol1 = async () => {
    const target = targetInput.trim();
    if (!target) {
      toast.error("Hedef URL veya domain girin (ör. https://matomo.org)");
      return;
    }
    setRunningYol1(true);
    try {
      const rep = await api.yollarRunYol1(target);
      toast.success(
        `Yol-1 tamamlandı (${rep.elapsed_ms} ms) · ${rep.pages_count} sayfa · ${rep.js_count} JS · ${rep.forms_count} form · ${rep.api_count} API`,
      );
      setActiveStem("ozet");
      await loadOverview("Yol-1");
    } catch (e) {
      toast.error(`Yol-1 başarısız: ${(e as Error).message}`);
    } finally {
      setRunningYol1(false);
    }
  };

  const runYol3 = async () => {
    const target = targetInput.trim();
    if (!target) {
      toast.error("Hedef ürün veya URL girin (ör. matomo)");
      return;
    }
    setRunningYol3(true);
    try {
      const rep = await api.yollarRunYol3(target);
      toast.success(
        `Yol-3 tamamlandı (${rep.elapsed_ms} ms) · ${rep.total_cves} CVE · ${rep.unique_cwes} CWE${rep.top_cwe ? ` · lider ${rep.top_cwe}` : ""}`,
      );
      setActiveStem("ozet");
      await loadOverview("Yol-3");
    } catch (e) {
      toast.error(`Yol-3 başarısız: ${(e as Error).message}`);
    } finally {
      setRunningYol3(false);
    }
  };

  const runYol4 = async () => {
    const target = targetInput.trim();
    if (!target) {
      toast.error("Hedef ürün veya domain girin (ör. bbpos veya matomo.org)");
      return;
    }
    setRunningYol4(true);
    try {
      const rep = await api.yollarRunYol4(target);
      toast.success(
        `Yol-4 tamamlandı (${rep.elapsed_ms} ms) · AI Bakışı ${rep.ai_overview_found ? `${rep.ai_overview_chars} kar.` : "yok"} · ${rep.users_links_count} bağlı iz · Bounty: ${rep.bounty_found ? "var" : "yok (atlandı)"}`,
      );
      setActiveStem("ozet");
      await loadOverview("Yol-4");
    } catch (e) {
      toast.error(`Yol-4 başarısız: ${(e as Error).message}`);
    } finally {
      setRunningYol4(false);
    }
  };

  const exportReferans = async () => {
    setExporting(true);
    try {
      const md = await api.yollarExport(activeYol);
      const blob = new Blob([md], { type: "text/markdown;charset=utf-8" });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `${activeYol.toLowerCase()}-referans.md`;
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
      toast.success(`${activeYol.toLowerCase()}-referans.md indirildi`);
    } catch (e) {
      toast.error(`Dışa aktarma başarısız: ${(e as Error).message}`);
    } finally {
      setExporting(false);
    }
  };

  const currentSheetItem = sheetStack.length > 0 ? sheetStack[sheetStack.length - 1] : null;
  const maxCweCount = Math.max(1, ...(currentYol?.analytics.cwe_bars ?? []).map((b) => b.count));
  const maxYearCount = Math.max(1, ...(currentYol?.analytics.year_bars ?? []).map((b) => b.count));

  return (
    <div className="flex flex-1 flex-col gap-4 md:gap-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="flex items-center gap-2 text-xl font-semibold tracking-tight">
            <LayersIcon className="size-5" />
            Yollar
          </h1>
          <p className="text-muted-foreground text-sm">
            4 yalıtık yol (Yol-1..Yol-4), katı <code className="rounded bg-muted px-1 py-0.5 text-xs">bkz(x)</code> /{" "}
            <code className="rounded bg-muted px-1 py-0.5 text-xs">bkz(x#id)</code> tembel blok okuma ve N:M ters
            bağlantılar
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {rootDir ? (
            <Badge variant="outline" className="hidden font-mono text-xs md:inline-flex">
              {rootDir}
            </Badge>
          ) : null}
          <Button variant="outline" size="sm" onClick={() => void loadOverview()} disabled={loading}>
            <RefreshCwIcon className={cn("size-3.5", loading && "animate-spin")} />
            Yenile
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() => void exportReferans()}
            disabled={exporting || !currentYol || currentYol.files.length === 0}
          >
            <DownloadIcon className="size-3.5" />
            {exporting ? "Hazırlanıyor…" : "referans.md"}
          </Button>
        </div>
      </div>

      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="text-base">Canlı Yol Çalıştırma (Yalıtık)</CardTitle>
          <CardDescription>
            Yol-1 (modelsiz yüzey, Yol-2&apos;den bağımsız), Yol-3 (7 onaylı CVE/CWE kaynağı, NVD 2.0 yok) ve Yol-4
            (VoidChrome <code className="rounded bg-muted px-1 py-0.5 text-xs">--agent</code> Google AI Bakışı &amp;
            dinamik) doğrudan düz metin + <code className="rounded bg-muted px-1 py-0.5 text-xs">bkz()</code> üretir.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="flex flex-col gap-2 sm:flex-row">
            <Input
              value={targetInput}
              onChange={(e) => setTargetInput(e.target.value)}
              placeholder="Hedef URL, domain veya ürün adı (ör. https://matomo.org veya bbpos)"
              className="flex-1 font-mono text-sm"
              disabled={runningYol1 || runningYol3 || runningYol4}
            />
            <Button
              type="button"
              variant="outline"
              onClick={() => void runYol1()}
              disabled={runningYol1 || runningYol3 || runningYol4 || !targetInput.trim()}
            >
              {runningYol1 ? <Spinner /> : <GlobeIcon className="size-4" />}
              {runningYol1 ? "Yol-1 çalışıyor…" : "Yol-1 Çalıştır"}
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={() => void runYol3()}
              disabled={runningYol1 || runningYol3 || runningYol4 || !targetInput.trim()}
            >
              {runningYol3 ? <Spinner /> : <PlayIcon className="size-4" />}
              {runningYol3 ? "Yol-3 çalışıyor…" : "Yol-3 Çalıştır"}
            </Button>
            <Button
              type="button"
              onClick={() => void runYol4()}
              disabled={runningYol1 || runningYol3 || runningYol4 || !targetInput.trim()}
            >
              {runningYol4 ? <Spinner /> : <SearchIcon className="size-4" />}
              {runningYol4 ? "Yol-4 (VoidChrome)…" : "Yol-4 Çalıştır"}
            </Button>
          </div>
        </CardContent>
      </Card>

      {loadError ? (
        <Alert variant="destructive">
          <AlertTriangleIcon className="size-4" />
          <AlertTitle>Yollar yüklenemedi</AlertTitle>
          <AlertDescription>{loadError}</AlertDescription>
        </Alert>
      ) : null}

      <Tabs
        value={activeYol}
        onValueChange={(v) => {
          setActiveYol(v as YolName);
          setActiveStem("ozet");
          setSheetStack([]);
          setSheetOpen(false);
        }}
        className="flex flex-1 flex-col gap-4"
      >
        <TabsList className="w-fit">
          {YOL_ORDER.map((name) => {
            const item = yollar.find((y) => y.name === name);
            const docCount = item?.files.length ?? 0;
            const badCount = (item?.broken_refs ?? 0) + (item?.invalid_refs ?? 0) + (item?.collisions.length ?? 0);
            return (
              <TabsTrigger key={name} value={name} className="gap-1.5">
                <span>{name}</span>
                <Badge variant={docCount > 0 ? "secondary" : "outline"} className="px-1.5 py-0 text-[10px]">
                  {docCount}
                </Badge>
                {badCount > 0 ? (
                  <Badge variant="destructive" className="px-1.5 py-0 text-[10px]">
                    !{badCount}
                  </Badge>
                ) : null}
              </TabsTrigger>
            );
          })}
        </TabsList>

        {YOL_ORDER.map((name) => {
          const item = yollar.find((y) => y.name === name);
          return (
            <TabsContent key={name} value={name} className="flex flex-1 flex-col gap-4">
              {!item ? (
                <Card>
                  <CardContent className="flex items-center gap-2 py-8 text-sm text-muted-foreground">
                    <Spinner />
                    Yükleniyor…
                  </CardContent>
                </Card>
              ) : (
                <>
                  <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
                    <Card className="py-3">
                      <CardContent className="flex flex-col gap-1 px-4">
                        <span className="text-xs text-muted-foreground">Yol / Hedef</span>
                        <span className="truncate text-sm font-semibold">{item.analytics.target || item.title}</span>
                      </CardContent>
                    </Card>
                    <Card className="py-3">
                      <CardContent className="flex flex-col gap-1 px-4">
                        <span className="text-xs text-muted-foreground">Dosya / Satır</span>
                        <span className="font-mono text-sm font-semibold">
                          {item.files.length} dosya · {item.analytics.total_lines} satır
                        </span>
                      </CardContent>
                    </Card>
                    <Card className="py-3">
                      <CardContent className="flex flex-col gap-1 px-4">
                        <span className="text-xs text-muted-foreground">Geçerli bkz()</span>
                        <span className="font-mono text-sm font-semibold text-emerald-600 dark:text-emerald-400">
                          {item.ok_refs}
                        </span>
                      </CardContent>
                    </Card>
                    <Card className="py-3">
                      <CardContent className="flex flex-col gap-1 px-4">
                        <span className="text-xs text-muted-foreground">Kırık / Çakışma</span>
                        <span
                          className={cn(
                            "font-mono text-sm font-semibold",
                            item.broken_refs + item.invalid_refs + item.collisions.length > 0
                              ? "text-destructive"
                              : "text-muted-foreground",
                          )}
                        >
                          {item.broken_refs + item.invalid_refs} / {item.collisions.length}
                        </span>
                      </CardContent>
                    </Card>
                  </div>

                  {item.collisions.length > 0 ? (
                    <Alert variant="destructive">
                      <AlertTriangleIcon className="size-4" />
                      <AlertTitle>Tekil dosya adı çakışması</AlertTitle>
                      <AlertDescription>
                        {item.collisions.map((c) => `${c.stem}: ${c.paths.join(" <-> ")}`).join(" · ")}
                      </AlertDescription>
                    </Alert>
                  ) : null}

                  {item.files.length === 0 ? (
                    <Card>
                      <CardHeader>
                        <CardTitle className="text-base">{item.title}</CardTitle>
                        <CardDescription>{item.description}</CardDescription>
                      </CardHeader>
                      <CardContent className="text-sm text-muted-foreground">
                        Bu yol şu anda boş. Yalıtık kalır; diğer yollardan otomatik veri çekmez.
                      </CardContent>
                    </Card>
                  ) : (
                    <>
                      {(item.analytics.cwe_bars?.length ||
                        item.analytics.year_bars?.length ||
                        item.edges.length > 0) ? (
                        <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
                          {item.analytics.cwe_bars && item.analytics.cwe_bars.length > 0 ? (
                            <Card>
                              <CardHeader className="pb-2">
                                <CardTitle className="flex items-center gap-2 text-sm">
                                  <ShieldAlertIcon className="size-4" />
                                  CWE Kök-Neden Dağılımı (tıkla → blok aç)
                                </CardTitle>
                              </CardHeader>
                              <CardContent className="space-y-2">
                                {item.analytics.severities ? (
                                  <div className="flex flex-wrap gap-1.5 pb-1">
                                    {Object.entries(item.analytics.severities).map(([sev, cnt]) => (
                                      <Badge
                                        key={sev}
                                        variant="outline"
                                        className={cn("font-mono text-[11px]", SEV_BADGE_TONE[sev])}
                                      >
                                        {sev}: {cnt}
                                      </Badge>
                                    ))}
                                  </div>
                                ) : null}
                                {item.analytics.cwe_bars.slice(0, 8).map((bar) => (
                                  <button
                                    key={bar.label}
                                    type="button"
                                    onClick={() => {
                                      if (bar.bkz_ref) void openBkz(bar.bkz_ref, false);
                                    }}
                                    className="group flex w-full flex-col gap-1 rounded-md border border-transparent px-2 py-1 text-left transition-colors hover:border-border hover:bg-muted/50"
                                  >
                                    <div className="flex items-center justify-between gap-2 text-xs">
                                      <span className="truncate font-medium">
                                        <span className="font-mono text-primary">{bar.label}</span>
                                        {bar.sub ? (
                                          <span className="ml-1.5 text-muted-foreground">{bar.sub}</span>
                                        ) : null}
                                      </span>
                                      <span className="shrink-0 font-mono text-muted-foreground">
                                        {bar.count} ({bar.share?.toFixed(1)}%)
                                      </span>
                                    </div>
                                    <div className="h-1.5 w-full overflow-hidden rounded-full bg-muted">
                                      <div
                                        className="h-full rounded-full bg-primary transition-all"
                                        style={{ width: `${Math.max(4, Math.round((bar.count / maxCweCount) * 100))}%` }}
                                      />
                                    </div>
                                  </button>
                                ))}
                              </CardContent>
                            </Card>
                          ) : null}

                          <Card>
                            <CardHeader className="pb-2">
                              <CardTitle className="flex items-center gap-2 text-sm">
                                <Link2Icon className="size-4" />
                                bkz() Bağlantı Haritası &amp; Kaynak/Yıl Özeti
                              </CardTitle>
                            </CardHeader>
                            <CardContent className="space-y-3">
                              {item.edges.length > 0 ? (
                                <div className="flex flex-wrap gap-1.5">
                                  {item.edges.map((e) => (
                                    <button
                                      key={`${e.from}-${e.to}`}
                                      type="button"
                                      onClick={() => setActiveStem(e.to)}
                                      className="inline-flex items-center gap-1 rounded-md border bg-muted/40 px-2 py-1 font-mono text-xs transition-colors hover:bg-muted"
                                    >
                                      <span>{e.from}</span>
                                      <span className="text-muted-foreground">→</span>
                                      <span className="text-primary">{e.to}</span>
                                      <Badge variant="secondary" className="ml-0.5 px-1 py-0 text-[10px]">
                                        {e.count}
                                      </Badge>
                                    </button>
                                  ))}
                                </div>
                              ) : null}

                              {item.analytics.sources && item.analytics.sources.length > 0 ? (
                                <div className="space-y-1">
                                  <p className="text-xs font-medium text-muted-foreground">Onaylı Kaynaklar</p>
                                  <div className="flex flex-wrap gap-1.5">
                                    {item.analytics.sources.map((src) => (
                                      <Badge
                                        key={src.label}
                                        variant="outline"
                                        className="cursor-pointer font-mono text-[11px]"
                                        onClick={() => {
                                          if (src.bkz_ref) void openBkz(src.bkz_ref, false);
                                        }}
                                      >
                                        {src.label}: {src.count}
                                      </Badge>
                                    ))}
                                  </div>
                                </div>
                              ) : null}

                              {item.analytics.year_bars && item.analytics.year_bars.length > 0 ? (
                                <div className="space-y-1.5">
                                  <p className="text-xs font-medium text-muted-foreground">Yıl Dağılımı</p>
                                  <div className="space-y-1">
                                    {item.analytics.year_bars.map((y) => (
                                      <div key={y.label} className="flex items-center gap-2 text-xs">
                                        <span className="w-10 font-mono text-muted-foreground">{y.label}</span>
                                        <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-muted">
                                          <div
                                            className="h-full rounded-full bg-primary/80"
                                            style={{
                                              width: `${Math.max(4, Math.round((y.count / maxYearCount) * 100))}%`,
                                            }}
                                          />
                                        </div>
                                        <span className="w-6 text-right font-mono">{y.count}</span>
                                      </div>
                                    ))}
                                  </div>
                                </div>
                              ) : null}
                            </CardContent>
                          </Card>
                        </div>
                      ) : null}

                      <div className="grid grid-cols-1 gap-4 lg:grid-cols-[260px_minmax(0,1fr)]">
                        <Card className="h-fit">
                          <CardHeader className="pb-2">
                            <CardTitle className="text-sm">Düz Metin Dosyaları</CardTitle>
                            <CardDescription className="text-xs">{item.description}</CardDescription>
                          </CardHeader>
                          <CardContent className="space-y-1 px-3 pb-3">
                            {item.files.map((f) => {
                              const selected = f.stem === activeStem;
                              return (
                                <button
                                  key={f.stem}
                                  type="button"
                                  onClick={() => setActiveStem(f.stem)}
                                  className={cn(
                                    "flex w-full items-center justify-between gap-2 rounded-md px-2.5 py-2 text-left text-xs transition-colors",
                                    selected
                                      ? "bg-accent font-medium text-accent-foreground"
                                      : "hover:bg-muted/60 text-muted-foreground hover:text-foreground",
                                  )}
                                >
                                  <span className="flex min-w-0 items-center gap-1.5">
                                    <FileTextIcon className="size-3.5 shrink-0" />
                                    <span className="truncate font-mono">{f.rel_path}</span>
                                  </span>
                                  <span className="shrink-0 font-mono text-[10px] opacity-75">{f.lines}L</span>
                                </button>
                              );
                            })}

                            {fileDetail && fileDetail.sections.length > 0 ? (
                              <>
                                <Separator className="my-2" />
                                <p className="px-2 text-[11px] font-medium text-muted-foreground">
                                  Çapalar ({fileDetail.sections.length})
                                </p>
                                <ScrollArea className="max-h-60">
                                  <div className="space-y-0.5 pr-2">
                                    {fileDetail.sections.slice(0, 40).map((sec) => (
                                      <button
                                        key={`${sec.id}-${sec.start_line}`}
                                        type="button"
                                        onClick={() => void openBkz(`${fileDetail.stem}#${sec.id}`, false)}
                                        className="flex w-full items-center gap-1.5 rounded px-2 py-1 text-left font-mono text-[11px] text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                                      >
                                        <HashIcon className="size-3 shrink-0 opacity-60" />
                                        <span className="truncate">{sec.id}</span>
                                      </button>
                                    ))}
                                  </div>
                                </ScrollArea>
                              </>
                            ) : null}
                          </CardContent>
                        </Card>

                        <div className="flex min-w-0 flex-col gap-4">
                          <Card>
                            <CardHeader className="flex flex-row items-center justify-between gap-2 pb-3">
                              <div className="min-w-0">
                                <CardTitle className="truncate font-mono text-sm">
                                  {fileDetail?.rel_path ?? `${activeStem}.md`}
                                </CardTitle>
                                <CardDescription className="text-xs">
                                  {fileDetail
                                    ? `${fileDetail.lines} satır · ${fileDetail.refs.length} bkz() · ${fileDetail.backlinks.length} ters bağlantı`
                                    : ""}
                                </CardDescription>
                              </div>
                              <Badge variant="outline" className="font-mono text-[11px]">
                                {activeYol}
                              </Badge>
                            </CardHeader>
                            <Separator />
                            <CardContent className="pt-4">
                              {fileLoading ? (
                                <div className="flex items-center gap-2 py-8 text-sm text-muted-foreground">
                                  <Spinner />
                                  Dosya okunuyor…
                                </div>
                              ) : fileDetail ? (
                                <Markdown
                                  text={fileDetail.content}
                                  onBkzClick={(ref) => void openBkz(ref, false)}
                                />
                              ) : (
                                <p className="text-sm text-muted-foreground">Dosya seçilmedi.</p>
                              )}
                            </CardContent>
                          </Card>

                          {fileDetail && fileDetail.backlinks.length > 0 ? (
                            <Card>
                              <CardHeader className="pb-2">
                                <CardTitle className="text-sm">
                                  Bu dosyaya bkz() verenler ({fileDetail.backlinks.length})
                                </CardTitle>
                              </CardHeader>
                              <CardContent className="space-y-1.5">
                                {fileDetail.backlinks.slice(0, 25).map((bl, idx) => (
                                  <button
                                    key={`${bl.from_file}-${bl.line}-${idx}`}
                                    type="button"
                                    onClick={() =>
                                      void openBkz(
                                        bl.from_block ? `${bl.from_file}#${bl.from_block}` : bl.from_file,
                                        false,
                                      )
                                    }
                                    className="flex w-full items-start justify-between gap-2 rounded-md border px-2.5 py-1.5 text-left text-xs transition-colors hover:bg-muted/60"
                                  >
                                    <div className="min-w-0">
                                      <div className="font-mono font-medium text-primary">
                                        {bl.from_file}
                                        {bl.from_block ? `#${bl.from_block}` : ""}{" "}
                                        <span className="text-muted-foreground">L{bl.line}</span>
                                      </div>
                                      <p className="truncate text-muted-foreground">{bl.snippet}</p>
                                    </div>
                                    <Badge variant="outline" className="shrink-0 font-mono text-[10px]">
                                      {bl.raw_ref}
                                    </Badge>
                                  </button>
                                ))}
                              </CardContent>
                            </Card>
                          ) : null}
                        </div>
                      </div>
                    </>
                  )}
                </>
              )}
            </TabsContent>
          );
        })}
      </Tabs>

      <Sheet
        open={sheetOpen}
        onOpenChange={(open) => {
          setSheetOpen(open);
          if (!open) {
            setSheetStack([]);
            setSheetError("");
          }
        }}
      >
        <SheetContent className="flex w-full flex-col gap-0 sm:max-w-2xl data-[side=right]:sm:max-w-2xl">
          <SheetHeader className="gap-1 pr-12">
            <div className="flex items-center gap-2">
              {sheetStack.length > 1 ? (
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  onClick={() => setSheetStack((prev) => prev.slice(0, -1))}
                  aria-label="Önceki bkz bloğu"
                >
                  <ArrowLeftIcon className="size-4" />
                </Button>
              ) : null}
              <SheetTitle className="truncate font-mono text-base">
                {currentSheetItem ? currentSheetItem.ref : "bkz()"}
              </SheetTitle>
            </div>
            <SheetDescription className="flex flex-wrap items-center gap-2 font-mono text-xs">
              {currentSheetItem ? (
                <>
                  <span>{currentSheetItem.rel_path}</span>
                  <span>·</span>
                  <span>
                    L{currentSheetItem.start_line}-L{currentSheetItem.end_line}
                  </span>
                  <Button
                    type="button"
                    variant="link"
                    size="sm"
                    className="h-auto p-0 text-xs"
                    onClick={() => {
                      setActiveStem(currentSheetItem.stem);
                      setSheetOpen(false);
                    }}
                  >
                    Dosyayı aç
                    <ArrowUpRightIcon className="ml-0.5 size-3" />
                  </Button>
                </>
              ) : (
                "Tembel blok okuma"
              )}
            </SheetDescription>
          </SheetHeader>

          <Separator />

          <div className="min-h-0 flex-1 overflow-y-auto px-4 pb-6 break-words">
            {sheetLoading ? (
              <div className="flex items-center gap-2 py-8 text-sm text-muted-foreground">
                <Spinner />
                Blok çözülüyor…
              </div>
            ) : sheetError ? (
              <Alert variant="destructive" className="mt-3">
                <AlertTriangleIcon className="size-4" />
                <AlertTitle>bkz() açılamadı</AlertTitle>
                <AlertDescription>{sheetError}</AlertDescription>
              </Alert>
            ) : currentSheetItem ? (
              <div className="space-y-4 py-4">
                <Markdown
                  text={currentSheetItem.body}
                  onBkzClick={(nextRef) => void openBkz(nextRef, true)}
                />

                {currentSheetItem.backlinks.length > 0 ? (
                  <>
                    <Separator />
                    <div className="space-y-2">
                      <p className="text-xs font-semibold text-muted-foreground">
                        Bu bloğa bkz() verenler ({currentSheetItem.backlinks.length})
                      </p>
                      <div className="space-y-1.5">
                        {currentSheetItem.backlinks.map((bl, idx) => (
                          <button
                            key={`${bl.from_file}-${bl.line}-${idx}`}
                            type="button"
                            onClick={() =>
                              void openBkz(bl.from_block ? `${bl.from_file}#${bl.from_block}` : bl.from_file, true)
                            }
                            className="flex w-full min-w-0 flex-col gap-0.5 rounded-md border px-2.5 py-1.5 text-left text-xs transition-colors hover:bg-muted/60"
                          >
                            <span className="truncate font-mono font-medium text-primary">
                              {bl.from_file}
                              {bl.from_block ? `#${bl.from_block}` : ""} · L{bl.line}
                            </span>
                            <span className="line-clamp-2 break-all text-muted-foreground">{bl.snippet}</span>
                          </button>
                        ))}
                      </div>
                    </div>
                  </>
                ) : null}
              </div>
            ) : null}
          </div>
        </SheetContent>
      </Sheet>
    </div>
  );
}
