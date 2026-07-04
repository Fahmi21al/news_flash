<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { API_BASE } from '../lib/api';

  // ─── State ───
  let googleTrends: any[] = [];
  let ytSerpAPI: any[] = [];
  let ytOfficial: any[] = [];
  let syncedTrends: any[] = [];
  let relatedKeywords: any[] = [];
  let selectedKeyword = '';

  let loading = false;
  let loadingRelated = false;
  let errors = { google: '', youtube_serpapi: '', youtube_official: '' };
  let lastFetched = '';

  let geo = 'ID';
  let ytQuery = 'trending indonesia hari ini';
  let activeYtTab: 'official' | 'serpapi' = 'official';

  let refreshInterval: ReturnType<typeof setInterval> | null = null;

  // Analysis State
  let analyzingVideoId = '';
  let analysisResult = '';
  let showAnalysisModal = false;

  async function runViralAnalysis(video: any) {
    analyzingVideoId = video.video_id;
    showAnalysisModal = true;
    analysisResult = '';
    try {
      const res = await fetch(`${API_BASE}/trends/analyze`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          video_id: video.video_id || '',
          title: video.title || '',
          channel: video.channel || '',
          views: video.views || '',
        })
      });
      const json = await res.json();
      if (json.analysis) {
        analysisResult = json.analysis;
      } else {
        analysisResult = '⚠️ Gagal melakukan analisis: ' + (json.error || 'Unknown error');
      }
    } catch (e: any) {
      analysisResult = '❌ Terjadi kesalahan koneksi: ' + e.message;
    } finally {
      analyzingVideoId = '';
    }
  }

  // ─── Fetch all trend data ───
  async function fetchTrends() {
    loading = true;
    errors = { google: '', youtube_serpapi: '', youtube_official: '' };
    try {
      const res = await fetch(`${API_BASE}/trends/sync?geo=${geo}&yt_query=${encodeURIComponent(ytQuery)}`);
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const json = await res.json();

      googleTrends = json.google_trends || [];
      ytSerpAPI = json.youtube_serpapi || [];
      ytOfficial = json.youtube_official || [];
      syncedTrends = json.synced_trends || [];
      errors = {
        google: json.errors?.google || '',
        youtube_serpapi: json.errors?.youtube_serpapi || '',
        youtube_official: json.errors?.youtube_official || '',
      };
      lastFetched = new Date().toLocaleTimeString('id-ID');
    } catch (e: any) {
      errors.google = 'Gagal mengambil data: ' + e.message;
    } finally {
      loading = false;
    }
  }

  // ─── Fetch related keywords for a selected keyword ───
  async function fetchRelated(keyword: string) {
    if (!keyword) return;
    selectedKeyword = keyword;
    loadingRelated = true;
    relatedKeywords = [];
    try {
      const res = await fetch(`${API_BASE}/trends/related?q=${encodeURIComponent(keyword)}`);
      const json = await res.json();
      relatedKeywords = json.data || [];
    } catch (e) {
      console.error('fetchRelated error:', e);
    } finally {
      loadingRelated = false;
    }
  }

  // ─── Copy keyword to clipboard ───
  async function copyKeyword(kw: string) {
    try {
      await navigator.clipboard.writeText(kw);
      showCopied = kw;
      setTimeout(() => showCopied = '', 2000);
    } catch {}
  }

  let showCopied = '';

  // ─── Auto-refresh every 15 minutes ───
  onMount(() => {
    fetchTrends();
    refreshInterval = setInterval(fetchTrends, 15 * 60 * 1000);
  });

  onDestroy(() => {
    if (refreshInterval) clearInterval(refreshInterval);
  });

  function getTrafficColor(rank: number): string {
    if (rank <= 3) return 'text-rose-400';
    if (rank <= 7) return 'text-amber-400';
    if (rank <= 15) return 'text-emerald-400';
    return 'text-zinc-400';
  }

  function formatViews(v: string): string {
    return v || '—';
  }
</script>

<div class="space-y-6">
  <!-- ═══ HEADER ═══ -->
  <div class="border border-zinc-800 rounded-2xl bg-gradient-to-br from-zinc-900/80 to-emerald-950/20 p-6 shadow-xl backdrop-blur-sm">
    <div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
      <div>
        <h2 class="text-xl font-bold text-zinc-100 flex items-center gap-2">
          📊 Trend Monitor
          {#if loading}
            <span class="w-4 h-4 border-2 border-emerald-500 border-t-transparent rounded-full animate-spin inline-block"></span>
          {/if}
        </h2>
        <p class="text-xs text-zinc-500 mt-1">
          Google Trends & YouTube Trending Indonesia — Real-time sync via SerpAPI + YouTube Data API v3
          {#if lastFetched}
            · <span class="text-emerald-500/70">Updated {lastFetched}</span>
          {/if}
        </p>
      </div>
      <div class="flex gap-2 flex-wrap">
        <!-- Geo selector -->
        <select bind:value={geo} class="bg-zinc-900 border border-zinc-800 px-3 py-2 rounded-lg text-zinc-200 text-xs outline-none focus:border-emerald-500">
          <option value="ID">🇮🇩 Indonesia</option>
          <option value="US">🇺🇸 USA</option>
          <option value="GB">🇬🇧 UK</option>
          <option value="SG">🇸🇬 Singapore</option>
          <option value="MY">🇲🇾 Malaysia</option>
        </select>
        <button
          on:click={fetchTrends}
          disabled={loading}
          class="bg-emerald-600 hover:bg-emerald-500 text-white font-bold py-2 px-4 rounded-lg text-sm transition-all disabled:opacity-50 flex items-center gap-2">
          {loading ? '⏳' : '🔄'} Refresh
        </button>
      </div>
    </div>
  </div>

  <!-- ═══ MAIN GRID ═══ -->
  <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">

    <!-- ─── COL 1: Google Trends ─── -->
    <div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-5 shadow-xl">
      <div class="flex items-center justify-between mb-4">
        <h3 class="text-sm font-bold text-rose-400 flex items-center gap-2">
          🔥 Google Trends
          <span class="text-[10px] bg-rose-500/10 text-rose-400 px-2 py-0.5 rounded-full">{geo}</span>
        </h3>
        <span class="text-[10px] text-zinc-600">{googleTrends.length} keyword</span>
      </div>

      {#if errors.google && googleTrends.length === 0}
        <div class="p-3 bg-red-500/5 border border-red-500/20 rounded-lg text-xs text-red-400">
          ⚠️ {errors.google}
        </div>
      {:else if loading && googleTrends.length === 0}
        <div class="space-y-2">
          {#each Array(8) as _}
            <div class="h-9 bg-zinc-800 rounded-lg animate-pulse"></div>
          {/each}
        </div>
      {:else if googleTrends.length > 0}
        <div class="space-y-1.5 max-h-[520px] overflow-y-auto pr-1">
          {#each googleTrends as item}
            <!-- svelte-ignore a11y-click-events-have-key-events -->
            <!-- svelte-ignore a11y-no-static-element-interactions -->
            <div
              class="flex items-center gap-2 p-2.5 rounded-lg border cursor-pointer transition-all group {selectedKeyword === item.query ? 'border-emerald-500/60 bg-emerald-950/20' : 'border-zinc-800 hover:border-zinc-700 bg-zinc-900/60'}"
              on:click={() => fetchRelated(item.query)}>
              <!-- Rank badge -->
              <span class="w-6 h-6 flex items-center justify-center text-[10px] font-bold rounded {item.rank <= 3 ? 'bg-rose-500 text-white' : 'bg-zinc-800 text-zinc-400'} flex-shrink-0">
                {item.rank}
              </span>
              <div class="flex-1 min-w-0">
                <p class="text-xs font-bold {getTrafficColor(item.rank)} truncate">{item.query}</p>
                {#if item.traffic_value}
                  <p class="text-[9px] text-zinc-600">{item.traffic_value} searches</p>
                {/if}
              </div>
              <!-- Copy button -->
              <button
                class="opacity-0 group-hover:opacity-100 text-[10px] bg-zinc-800 hover:bg-emerald-600 text-zinc-400 hover:text-white px-2 py-0.5 rounded transition-all"
                on:click|stopPropagation={() => copyKeyword(item.query)}>
                {showCopied === item.query ? '✓' : '📋'}
              </button>
            </div>
          {/each}
        </div>
        <p class="text-[10px] text-zinc-600 mt-3 text-center">Klik keyword untuk melihat related queries ↓</p>
      {:else}
        <p class="text-xs text-zinc-600 py-6 text-center">Klik Refresh untuk mengambil data Google Trends</p>
      {/if}
    </div>

    <!-- ─── COL 2: Synced Trends ─── -->
    <div class="border border-emerald-500/20 rounded-2xl bg-gradient-to-b from-emerald-950/20 to-zinc-900/50 p-5 shadow-xl">
      <h3 class="text-sm font-bold text-emerald-400 mb-4 flex items-center gap-2">
        🎯 Synchronized Trends
        <span class="text-[10px] bg-emerald-500/10 text-emerald-400 px-2 py-0.5 rounded-full">{syncedTrends.length} synced</span>
      </h3>

      {#if loading && syncedTrends.length === 0}
        <div class="space-y-2">
          {#each Array(5) as _}
            <div class="h-16 bg-zinc-800 rounded-lg animate-pulse"></div>
          {/each}
        </div>
      {:else if syncedTrends.length > 0}
        <div class="space-y-2 max-h-[520px] overflow-y-auto pr-1">
          {#each syncedTrends as item, i}
            <!-- svelte-ignore a11y-click-events-have-key-events -->
            <!-- svelte-ignore a11y-no-static-element-interactions -->
            <div
              class="p-3 rounded-xl border border-emerald-500/20 bg-emerald-950/10 hover:bg-emerald-950/20 cursor-pointer transition-all group"
              on:click={() => fetchRelated(item.keyword)}>
              <div class="flex items-start justify-between gap-2">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-bold text-emerald-300 truncate">#{i+1} {item.keyword}</p>
                  <div class="flex items-center gap-2 mt-1 flex-wrap">
                    <span class="text-[9px] bg-rose-500/10 text-rose-400 px-1.5 py-0.5 rounded">
                      🔍 G#{item.google_rank}
                    </span>
                    <span class="text-[9px] bg-red-600/10 text-red-400 px-1.5 py-0.5 rounded">
                      ▶ {item.youtube_hits} video
                    </span>
                    {#if item.google_traffic}
                      <span class="text-[9px] text-zinc-500">{item.google_traffic}</span>
                    {/if}
                  </div>
                  {#if item.youtube_titles?.length > 0}
                    <p class="text-[9px] text-zinc-600 mt-1 truncate">"{item.youtube_titles[0]}"</p>
                  {/if}
                </div>
                <!-- Sync score heat bar -->
                <div class="flex flex-col items-center gap-1 flex-shrink-0">
                  <div class="h-8 w-2 bg-zinc-800 rounded-full overflow-hidden">
                    <div class="w-full bg-emerald-400 rounded-full transition-all" style="height: {Math.min(100, item.sync_score * 4)}%"></div>
                  </div>
                  <button
                    class="opacity-0 group-hover:opacity-100 text-[9px] text-zinc-500 hover:text-emerald-400"
                    on:click|stopPropagation={() => copyKeyword(item.keyword)}>
                    {showCopied === item.keyword ? '✓' : '📋'}
                  </button>
                </div>
              </div>
            </div>
          {/each}
        </div>
      {:else if !loading}
        <div class="py-8 text-center">
          <p class="text-4xl mb-3">🎯</p>
          <p class="text-xs text-zinc-500">Belum ada keyword yang sinkron antara Google Trends dan YouTube.</p>
          <p class="text-[10px] text-zinc-600 mt-1">Klik Refresh untuk mulai deteksi.</p>
        </div>
      {/if}
    </div>

    <!-- ─── COL 3: YouTube Trending ─── -->
    <div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-5 shadow-xl">
      <div class="flex items-center justify-between mb-3">
        <h3 class="text-sm font-bold text-red-400 flex items-center gap-2">▶️ YouTube Trending</h3>
        <!-- Tab: official vs serpapi -->
        <div class="flex bg-zinc-950 border border-zinc-800 rounded-lg p-0.5 text-[10px] font-bold">
          <button
            class="px-2.5 py-1 rounded transition-all {activeYtTab === 'official' ? 'bg-red-600 text-white' : 'text-zinc-500 hover:text-zinc-300'}"
            on:click={() => activeYtTab = 'official'}>Official</button>
          <button
            class="px-2.5 py-1 rounded transition-all {activeYtTab === 'serpapi' ? 'bg-orange-600 text-white' : 'text-zinc-500 hover:text-zinc-300'}"
            on:click={() => activeYtTab = 'serpapi'}>SerpAPI</button>
        </div>
      </div>

      {#if activeYtTab === 'official'}
        {#if errors.youtube_official && ytOfficial.length === 0}
          <div class="p-3 bg-amber-500/5 border border-amber-500/20 rounded-lg text-xs text-amber-400 mb-2">
            ⚠️ YouTube Data API: {errors.youtube_official}
          </div>
        {/if}
        {#if loading && ytOfficial.length === 0}
          <div class="space-y-2">
            {#each Array(6) as _}
              <div class="h-16 bg-zinc-800 rounded-lg animate-pulse"></div>
            {/each}
          </div>
        {:else if ytOfficial.length > 0}
          <div class="space-y-2 max-h-[500px] overflow-y-auto pr-1">
            {#each ytOfficial as v, i}
              <a href={v.link} target="_blank" rel="noopener noreferrer"
                class="flex items-center gap-2.5 p-2 rounded-lg border border-zinc-800 hover:border-red-500/40 hover:bg-red-950/10 transition-all group block">
                <img src={v.thumbnail} alt="" class="w-10 h-10 object-cover rounded flex-shrink-0" loading="lazy" />
                <div class="flex-1 min-w-0">
                  <p class="text-[11px] font-bold text-zinc-200 line-clamp-2 leading-tight">{v.title}</p>
                  <p class="text-[9px] text-zinc-500 mt-0.5">{v.channel} · {formatViews(v.views)}</p>
                </div>
                <button
                  on:click|preventDefault|stopPropagation={() => runViralAnalysis(v)}
                  class="opacity-0 group-hover:opacity-100 bg-indigo-600 hover:bg-indigo-500 text-white font-bold px-2 py-0.5 text-[9px] rounded transition-all shrink-0">
                  {analyzingVideoId === v.video_id ? '⏳' : '🔍 Analisis'}
                </button>
                <span class="text-[10px] text-zinc-700 group-hover:text-zinc-400 flex-shrink-0">#{i+1}</span>
              </a>
            {/each}
          </div>
          <p class="text-[9px] text-zinc-700 mt-2 text-center">Sumber: YouTube Data API v3 — mostPopular regionCode={geo}</p>
        {:else}
          <p class="text-xs text-zinc-600 py-4 text-center">Data YouTube Official tidak tersedia. Pastikan GOOGLE_API_KEY diset.</p>
        {/if}

      {:else}
        <!-- SerpAPI YouTube results -->
        {#if errors.youtube_serpapi && ytSerpAPI.length === 0}
          <div class="p-3 bg-amber-500/5 border border-amber-500/20 rounded-lg text-xs text-amber-400 mb-2">
            ⚠️ SerpAPI YouTube: {errors.youtube_serpapi}
          </div>
        {/if}
        {#if loading && ytSerpAPI.length === 0}
          <div class="space-y-2">
            {#each Array(6) as _}
              <div class="h-16 bg-zinc-800 rounded-lg animate-pulse"></div>
            {/each}
          </div>
        {:else if ytSerpAPI.length > 0}
          <div class="mb-3">
            <div class="flex gap-2">
              <input
                type="text"
                bind:value={ytQuery}
                placeholder="Query YouTube SerpAPI..."
                class="flex-1 bg-zinc-950 border border-zinc-800 px-3 py-1.5 rounded-lg text-xs text-zinc-200 outline-none focus:border-orange-500"
              />
              <button
                on:click={fetchTrends}
                class="bg-orange-600 hover:bg-orange-500 text-white font-bold px-3 rounded-lg text-xs transition-all">
                🔍
              </button>
            </div>
          </div>
          <div class="space-y-2 max-h-[460px] overflow-y-auto pr-1">
            {#each ytSerpAPI as v, i}
              <a href={v.link} target="_blank" rel="noopener noreferrer"
                class="flex items-center gap-2.5 p-2 rounded-lg border border-zinc-800 hover:border-orange-500/40 hover:bg-orange-950/10 transition-all group block">
                <img src={v.thumbnail} alt="" class="w-10 h-10 object-cover rounded flex-shrink-0" loading="lazy" />
                <div class="flex-1 min-w-0">
                  <p class="text-[11px] font-bold text-zinc-200 line-clamp-2 leading-tight">{v.title}</p>
                  <p class="text-[9px] text-zinc-500 mt-0.5">{v.channel} · {formatViews(v.views)}</p>
                </div>
                <button
                  on:click|preventDefault|stopPropagation={() => runViralAnalysis(v)}
                  class="opacity-0 group-hover:opacity-100 bg-orange-600 hover:bg-orange-500 text-white font-bold px-2 py-0.5 text-[9px] rounded transition-all shrink-0">
                  {analyzingVideoId === v.video_id ? '⏳' : '🔍 Analisis'}
                </button>
                <span class="text-[10px] text-zinc-700 group-hover:text-zinc-400 flex-shrink-0">#{i+1}</span>
              </a>
            {/each}
          </div>
          <p class="text-[9px] text-zinc-700 mt-2 text-center">Sumber: SerpAPI YouTube Search</p>
        {:else}
          <p class="text-xs text-zinc-600 py-4 text-center">Klik Refresh untuk mengambil data YouTube via SerpAPI</p>
        {/if}
      {/if}
    </div>
  </div>

  <!-- ═══ RELATED KEYWORDS ═══ -->
  {#if selectedKeyword}
    <div class="border border-violet-500/20 rounded-2xl bg-gradient-to-r from-violet-950/20 to-zinc-900/50 p-5 shadow-xl">
      <div class="flex items-center justify-between mb-4">
        <h3 class="text-sm font-bold text-violet-400 flex items-center gap-2">
          🔍 Related Keywords
          <span class="text-[10px] bg-violet-500/20 text-violet-300 px-2 py-0.5 rounded-full">"{selectedKeyword}"</span>
          {#if loadingRelated}
            <span class="w-3 h-3 border-2 border-violet-400 border-t-transparent rounded-full animate-spin"></span>
          {/if}
        </h3>
        <button class="text-[10px] text-zinc-600 hover:text-zinc-400" on:click={() => { selectedKeyword = ''; relatedKeywords = []; }}>✕ Tutup</button>
      </div>

      {#if loadingRelated}
        <div class="flex gap-2 flex-wrap">
          {#each Array(10) as _}
            <div class="h-7 w-24 bg-zinc-800 rounded-full animate-pulse"></div>
          {/each}
        </div>
      {:else if relatedKeywords.length > 0}
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <!-- Top queries -->
          <div>
            <p class="text-[10px] font-bold text-zinc-500 uppercase mb-2">🔝 Top Queries</p>
            <div class="flex flex-wrap gap-2">
              {#each relatedKeywords.filter(k => k.type === 'top') as kw}
                <!-- svelte-ignore a11y-click-events-have-key-events -->
                <!-- svelte-ignore a11y-no-static-element-interactions -->
                <span
                  class="inline-flex items-center gap-1.5 bg-violet-950/40 border border-violet-500/20 text-violet-300 text-xs px-3 py-1.5 rounded-full cursor-pointer hover:bg-violet-900/40 hover:border-violet-400/40 transition-all group"
                  on:click={() => copyKeyword(kw.query)}>
                  {kw.query}
                  {#if kw.value}
                    <span class="text-[9px] text-violet-500">{kw.value}</span>
                  {/if}
                  <span class="text-[9px] text-violet-600 group-hover:text-violet-400">
                    {showCopied === kw.query ? '✓' : '📋'}
                  </span>
                </span>
              {/each}
              {#if relatedKeywords.filter(k => k.type === 'top').length === 0}
                <p class="text-xs text-zinc-600">—</p>
              {/if}
            </div>
          </div>
          <!-- Rising queries -->
          <div>
            <p class="text-[10px] font-bold text-zinc-500 uppercase mb-2">📈 Rising Queries</p>
            <div class="flex flex-wrap gap-2">
              {#each relatedKeywords.filter(k => k.type === 'rising') as kw}
                <!-- svelte-ignore a11y-click-events-have-key-events -->
                <!-- svelte-ignore a11y-no-static-element-interactions -->
                <span
                  class="inline-flex items-center gap-1.5 bg-amber-950/30 border border-amber-500/20 text-amber-300 text-xs px-3 py-1.5 rounded-full cursor-pointer hover:bg-amber-900/30 transition-all group"
                  on:click={() => copyKeyword(kw.query)}>
                  {kw.query}
                  {#if kw.value}
                    <span class="text-[9px] text-amber-600">+{kw.value}</span>
                  {/if}
                  <span class="text-[9px] text-amber-700 group-hover:text-amber-400">
                    {showCopied === kw.query ? '✓' : '📋'}
                  </span>
                </span>
              {/each}
              {#if relatedKeywords.filter(k => k.type === 'rising').length === 0}
                <p class="text-xs text-zinc-600">—</p>
              {/if}
            </div>
          </div>
        </div>
        <p class="text-[10px] text-zinc-600 mt-3">💡 Klik keyword untuk copy ke clipboard. Pakai di Step 1 atau Multi Studio!</p>
      {:else if !loadingRelated}
        <p class="text-xs text-zinc-600">Tidak ada related queries ditemukan untuk "{selectedKeyword}".</p>
      {/if}
    </div>
  {/if}

  <!-- ═══ INFO BAR ═══ -->
  <div class="text-[10px] text-zinc-700 text-center pb-2 space-y-1">
    <p>📡 Data Google Trends via SerpAPI · 📺 YouTube via Data API v3 (mostPopular) + SerpAPI YouTube</p>
    <p>⏱️ Auto-refresh setiap 15 menit · 🌏 Geo: {geo} · Klik keyword untuk Related Queries</p>
  </div>

  <!-- ═══ VIRAL ANALYSIS MODAL ═══ -->
  {#if showAnalysisModal}
    <!-- svelte-ignore a11y-click-events-have-key-events -->
    <!-- svelte-ignore a11y-no-static-element-interactions -->
    <div class="fixed inset-0 bg-black/80 backdrop-blur-md flex items-center justify-center z-50 p-4" on:click={() => showAnalysisModal = false}>
      <div class="bg-zinc-900 border border-zinc-850 rounded-2xl max-w-2xl w-full max-h-[80vh] flex flex-col shadow-2xl overflow-hidden" on:click|stopPropagation>
        <header class="p-4 border-b border-zinc-800 flex items-center justify-between bg-zinc-950/20">
          <h3 class="font-bold text-indigo-400 flex items-center gap-2 text-sm">
            🔥 Analisis Viralitas AI
          </h3>
          <button class="text-zinc-400 hover:text-zinc-200 text-xs px-2 py-1 rounded border border-zinc-800 hover:bg-zinc-850 transition-colors" on:click={() => showAnalysisModal = false}>✕ Tutup</button>
        </header>

        <div class="p-6 overflow-y-auto text-zinc-350 text-xs leading-relaxed space-y-3">
          {#if !analysisResult}
            <div class="flex flex-col items-center justify-center py-16 space-y-4">
              <span class="w-8 h-8 border-4 border-indigo-500 border-t-transparent rounded-full animate-spin"></span>
              <p class="text-zinc-400 font-semibold animate-pulse">Gemini sedang membedah data video...</p>
              <p class="text-[10px] text-zinc-650 italic">Harap tunggu beberapa detik.</p>
            </div>
          {:else}
            <div class="prose prose-invert max-w-none text-zinc-350 space-y-3.5">
              {#each analysisResult.split('\n') as line}
                {#if line.startsWith('1. ') || line.startsWith('2. ') || line.startsWith('3. ') || line.startsWith('4. ') || line.startsWith('5. ') || line.startsWith('**') || line.startsWith('- ')}
                  {@const isHeader = line.startsWith('1. ') || line.startsWith('2. ') || line.startsWith('3. ') || line.startsWith('4. ') || line.startsWith('5. ')}
                  {@const formattedLine = line.replace(/^\d+\.\s+\*\*(.*?)\*\*:/, '$1:')}
                  {@const boldParts = formattedLine.split('**')}
                  <div class={isHeader ? 'mt-4 border-b border-zinc-850 pb-1.5' : ''}>
                    {#if isHeader}
                      <h4 class="text-indigo-300 font-bold text-xs mb-1 uppercase tracking-wider">
                        {#each boldParts as part, pi}
                          {#if pi % 2 === 1}
                            <span class="text-indigo-400 font-extrabold">{part}</span>
                          {:else}
                            {part}
                          {/if}
                        {/each}
                      </h4>
                    {:else}
                      <p>
                        {#each boldParts as part, pi}
                          {#if pi % 2 === 1}
                            <strong class="text-indigo-400 font-bold">{part}</strong>
                          {:else}
                            {part}
                          {/if}
                        {/each}
                      </p>
                    {/if}
                  </div>
                {:else if line.trim() !== ''}
                  {@const boldParts = line.split('**')}
                  <p>
                    {#each boldParts as part, pi}
                      {#if pi % 2 === 1}
                        <strong class="text-indigo-450 font-semibold">{part}</strong>
                      {:else}
                        {part}
                      {/if}
                    {/each}
                  </p>
                {/if}
              {/each}
            </div>
          {/if}
        </div>
      </div>
    </div>
  {/if}
</div>
