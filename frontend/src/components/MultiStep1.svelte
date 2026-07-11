<script lang="ts">
  import { createEventDispatcher } from 'svelte';
  import { API_BASE } from '../lib/api';

  const dispatch = createEventDispatcher();

  const sources = ['Detik.com', 'CNN Indonesia', 'Okezone', 'NewsAPI - US', 'NewsAPI - UK', 'NewsAPI - AU', 'NewsAPI - SG'];
  const categories = ['Nasional', 'Ekonomi', 'Politik', 'Teknologi', 'Entertainment', 'Olahraga', 'Internasional'];

  const MAX_SELECTED = 8;

  // Current scraper slot
  let source = 'CNN Indonesia';
  let category = 'Nasional';
  let loading = false;
  let scrapedArticles: any[] = [];
  let brokenImages = new Set<string>();

  // All selected articles (from any scrape session)
  let selectedArticles: any[] = [];

  async function scrape() {
    loading = true;
    scrapedArticles = [];
    brokenImages = new Set();
    try {
      const res = await fetch(`${API_BASE}/news?source=${encodeURIComponent(source)}&category=${encodeURIComponent(category)}`);
      const json = await res.json();
      if (json.data) {
        scrapedArticles = json.data;
      }
    } catch (e) {
      alert('Gagal scrape: ' + e.message);
    } finally {
      loading = false;
    }
  }

  function isSelected(article: any): boolean {
    return selectedArticles.some(a => a.id === article.id);
  }

  function toggleSelect(article: any) {
    if (isSelected(article)) {
      selectedArticles = selectedArticles.filter(a => a.id !== article.id);
    } else {
      if (selectedArticles.length >= MAX_SELECTED) {
        alert(`Maksimal ${MAX_SELECTED} berita per sesi.`);
        return;
      }
      selectedArticles = [...selectedArticles, article];
    }
  }

  function removeSelected(id: string) {
    selectedArticles = selectedArticles.filter(a => a.id !== id);
  }

  function handleImageError(id: string) {
    brokenImages.add(id);
    brokenImages = brokenImages;
  }

  function hasValidImage(item: any): boolean {
    return item.image_url && item.image_url.length > 0 && !brokenImages.has(item.id);
  }

  function formatTimeAgo(dateStr: string): string {
    if (!dateStr) return '';
    try {
      const date = new Date(dateStr);
      const now = new Date();
      const diffMins = Math.floor((now.getTime() - date.getTime()) / 60000);
      if (diffMins < 60) return `${diffMins} menit lalu`;
      const diffHours = Math.floor(diffMins / 60);
      if (diffHours < 24) return `${diffHours} jam lalu`;
      return `${Math.floor(diffHours / 24)} hari lalu`;
    } catch { return ''; }
  }

  function nextStep() {
    if (selectedArticles.length < 2) {
      alert('Pilih minimal 2 berita untuk melanjutkan.');
      return;
    }
    dispatch('next', { articles: selectedArticles });
  }
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl backdrop-blur-sm">
  <!-- Header -->
  <div class="border-b border-zinc-800 pb-4 mb-6">
    <div class="flex items-center gap-3 mb-1">
      <div class="w-8 h-8 bg-gradient-to-br from-rose-500 to-orange-500 rounded-lg flex items-center justify-center text-sm shadow-lg shadow-rose-500/20">
        🗞️
      </div>
      <h2 class="text-xl font-bold text-zinc-100 uppercase tracking-widest">Step 1 — Pilih Berita Flash</h2>
    </div>
    <p class="text-xs text-zinc-500 ml-11">Scrape dari berbagai sumber, pilih 2–8 berita untuk dijadikan satu video flash news.</p>
  </div>

  <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">

    <!-- LEFT: Scraper panel -->
    <div class="lg:col-span-2 space-y-4">
      <!-- Source selector -->
      <div class="p-4 bg-zinc-950 border border-zinc-800 rounded-xl space-y-3">
        <h3 class="text-xs font-bold text-zinc-400 uppercase tracking-widest">🔎 Sumber & Kategori</h3>
        <div class="grid grid-cols-2 gap-3 text-sm">
          <div class="flex flex-col gap-1.5">
            <label class="text-zinc-500 font-semibold text-xs" for="mn-source">Sumber</label>
            <select bind:value={source} id="mn-source"
              class="bg-zinc-900 border border-zinc-700 p-2.5 rounded-lg focus:outline-none focus:ring-2 focus:ring-rose-500 transition-all text-zinc-100 text-sm">
              {#each sources as src}
                <option value={src}>{src}</option>
              {/each}
            </select>
          </div>
          <div class="flex flex-col gap-1.5">
            <label class="text-zinc-500 font-semibold text-xs" for="mn-cat">Kategori</label>
            <select bind:value={category} id="mn-cat"
              class="bg-zinc-900 border border-zinc-700 p-2.5 rounded-lg focus:outline-none focus:ring-2 focus:ring-rose-500 transition-all text-zinc-100 text-sm">
              {#each categories as cat}
                <option value={cat}>{cat}</option>
              {/each}
            </select>
          </div>
        </div>
        <button
          on:click={scrape}
          disabled={loading}
          class="w-full bg-gradient-to-r from-rose-600 to-orange-600 hover:from-rose-500 hover:to-orange-500 disabled:opacity-50 text-white font-bold py-2.5 rounded-xl shadow-lg shadow-rose-500/20 transition-all flex items-center justify-center gap-2 text-sm">
          {#if loading}
            <span class="animate-spin">⏳</span> Mengambil berita dari {source}...
          {:else}
            🔍 Scrape Berita {category} dari {source}
          {/if}
        </button>
      </div>

      <!-- Results -->
      {#if scrapedArticles.length > 0}
        <div class="p-4 bg-zinc-950 border border-zinc-800 rounded-xl">
          <div class="flex items-center justify-between mb-3">
            <h3 class="text-xs font-bold text-zinc-500 uppercase tracking-wider">
              {scrapedArticles.length} Berita Ditemukan — {source} / {category}
            </h3>
            <span class="text-xs text-zinc-600">{selectedArticles.length}/{MAX_SELECTED} dipilih</span>
          </div>

          <div class="space-y-2 max-h-[500px] overflow-y-auto pr-2 custom-scrollbar">
            {#each scrapedArticles as item}
              <!-- svelte-ignore a11y-click-events-have-key-events -->
              <!-- svelte-ignore a11y-no-static-element-interactions -->
              <div
                class="p-2.5 border rounded-xl cursor-pointer transition-all {isSelected(item) ? 'border-rose-500 bg-rose-500/10 shadow-sm shadow-rose-500/10' : 'border-zinc-800 hover:border-zinc-700 hover:bg-zinc-900/80'}"
                on:click={() => toggleSelect(item)}>
                <div class="flex items-start gap-3">
                  <!-- Checkbox -->
                  <div class="mt-1 flex-shrink-0">
                    <div class="w-5 h-5 rounded border-2 flex items-center justify-center transition-all
                      {isSelected(item) ? 'bg-rose-500 border-rose-500' : 'border-zinc-600'}">
                      {#if isSelected(item)}
                        <svg class="w-3 h-3 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="3">
                          <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
                        </svg>
                      {/if}
                    </div>
                  </div>

                  <!-- Thumbnail -->
                  <div class="w-14 h-14 flex-shrink-0 rounded-lg overflow-hidden bg-zinc-800 border border-zinc-700/50">
                    {#if hasValidImage(item)}
                      <img src={item.image_url} alt="" class="w-full h-full object-cover"
                        on:error={() => handleImageError(item.id)} />
                    {:else}
                      <div class="w-full h-full flex items-center justify-center bg-zinc-800">
                        <span class="text-zinc-600 text-[10px] font-bold">NO IMG</span>
                      </div>
                    {/if}
                  </div>

                  <!-- Content -->
                  <div class="flex-1 min-w-0">
                    <p class="text-sm font-bold text-zinc-200 line-clamp-2 leading-snug">{item.title}</p>
                    <div class="text-[10px] text-zinc-500 mt-1 flex items-center gap-2 flex-wrap">
                      <span class="text-rose-400 font-semibold">{item.source_name}</span>
                      <span>·</span>
                      <span class="text-emerald-400">{item.category}</span>
                      {#if item.published_at}
                        <span>·</span>
                        <span>{formatTimeAgo(item.published_at)}</span>
                      {/if}
                    </div>
                  </div>
                </div>
              </div>
            {/each}
          </div>
        </div>
      {/if}
    </div>

    <!-- RIGHT: Selected articles basket -->
    <div class="space-y-4">
      <div class="p-4 bg-zinc-950 border border-zinc-800 rounded-xl sticky top-4">
        <div class="flex items-center justify-between mb-4">
          <h3 class="text-xs font-bold text-zinc-400 uppercase tracking-widest">🗂️ Keranjang Berita</h3>
          <div class="flex items-center gap-2">
            <span class="text-xs font-bold px-2 py-0.5 rounded-full
              {selectedArticles.length >= 2 ? 'bg-emerald-500/20 text-emerald-400' : 'bg-zinc-800 text-zinc-500'}">
              {selectedArticles.length}/{MAX_SELECTED}
            </span>
          </div>
        </div>

        {#if selectedArticles.length === 0}
          <div class="text-center py-8">
            <div class="text-4xl mb-3 opacity-20">📋</div>
            <p class="text-xs text-zinc-600">Belum ada berita dipilih.<br />Centang berita dari hasil scraping.</p>
          </div>
        {:else}
          <div class="space-y-2 max-h-[420px] overflow-y-auto pr-1 custom-scrollbar">
            {#each selectedArticles as art, i}
              <div class="flex items-start gap-2 p-2 bg-zinc-900 rounded-lg border border-zinc-800 group">
                <span class="text-[10px] font-bold text-rose-400 min-w-[16px] mt-0.5">{i + 1}</span>
                {#if art.image_url}
                  <img src={art.image_url} alt="" class="w-10 h-10 rounded object-cover flex-shrink-0 border border-zinc-700" />
                {:else}
                  <div class="w-10 h-10 rounded bg-zinc-800 flex-shrink-0 flex items-center justify-center">
                    <span class="text-[8px] text-zinc-600">NO IMG</span>
                  </div>
                {/if}
                <div class="flex-1 min-w-0">
                  <p class="text-[11px] font-semibold text-zinc-300 line-clamp-2 leading-snug">{art.title}</p>
                  <p class="text-[9px] text-zinc-600 mt-0.5">{art.source_name}</p>
                </div>
                <button on:click={() => removeSelected(art.id)}
                  class="text-zinc-700 hover:text-red-400 transition-colors opacity-0 group-hover:opacity-100 flex-shrink-0">
                  <svg class="w-3.5 h-3.5" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd"/>
                  </svg>
                </button>
              </div>
            {/each}
          </div>
        {/if}

        <!-- Hint -->
        {#if selectedArticles.length < 2}
          <p class="text-[10px] text-amber-500 mt-3 text-center">
            ⚠️ Pilih minimal 2 berita untuk melanjutkan
          </p>
        {/if}

        <!-- Next button -->
        <button
          disabled={selectedArticles.length < 2}
          on:click={nextStep}
          class="mt-4 w-full bg-gradient-to-r from-rose-600 to-orange-600 hover:from-rose-500 hover:to-orange-500 disabled:from-zinc-800 disabled:to-zinc-800 disabled:text-zinc-500 text-white font-bold py-3 rounded-xl shadow-lg transition-all flex items-center justify-center gap-2 text-sm">
          Lanjut ke Preview →
        </button>
      </div>
    </div>
  </div>
</div>

<style>
  .custom-scrollbar::-webkit-scrollbar { width: 4px; }
  .custom-scrollbar::-webkit-scrollbar-track { background: transparent; }
  .custom-scrollbar::-webkit-scrollbar-thumb { background: #374151; border-radius: 3px; }
  .custom-scrollbar::-webkit-scrollbar-thumb:hover { background: #4b5563; }
</style>
