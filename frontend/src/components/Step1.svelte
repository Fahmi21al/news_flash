<script lang="ts">
  import { createEventDispatcher } from 'svelte';
  import { API_BASE } from '../lib/api';
  
  const dispatch = createEventDispatcher();
  
  export let selectedArticle = null;
  
  // States
  let source = 'Detik.com';
  let category = 'Nasional';
  let loading = false;
  let articles = [];
  let brokenImages = new Set();

  // Mode: 'vendor' (existing) or 'url' (custom URL)
  let mode: 'vendor' | 'url' = 'vendor';
  let customUrl = '';
  let loadingUrl = false;
  let urlError = '';
  
  const sources = ['Detik.com', 'CNN Indonesia', 'Okezone', 'NewsAPI - US', 'NewsAPI - UK', 'NewsAPI - AU', 'NewsAPI - SG'];
  const categories = ['Nasional', 'Ekonomi', 'Politik', 'Teknologi', 'Entertainment', 'Olahraga', 'Internasional'];
  
  async function scrapeNews() {
    loading = true;
    articles = [];
    brokenImages = new Set();
    try {
      const res = await fetch(`${API_BASE}/news?source=${encodeURIComponent(source)}&category=${encodeURIComponent(category)}`);
      const json = await res.json();
      if (json.data) {
        articles = json.data;
      }
    } catch (e) {
      console.error(e);
      alert('Gagal mengambil berita trending');
    } finally {
      loading = false;
    }
  }

  // Detect if URL is a social media platform (TikTok, Instagram Story, YouTube Shorts)
  function detectSocialMedia(url: string): string | null {
    const u = url.toLowerCase();
    if (u.includes('tiktok.com')) return 'tiktok';
    if (u.includes('instagram.com')) return 'instagram';
    if (u.includes('youtube.com/shorts') || (u.includes('youtu.be') && !u.includes('youtube.com/watch'))) return 'youtube';
    return null;
  }

  async function scrapeFromURL() {
    if (!customUrl.trim()) {
      urlError = 'URL tidak boleh kosong';
      return;
    }
    if (!customUrl.startsWith('http')) {
      urlError = 'URL harus dimulai dengan http:// atau https://';
      return;
    }
    urlError = '';

    // ── Social Media Detection ──
    const socialPlatform = detectSocialMedia(customUrl.trim());
    if (socialPlatform) {
      dispatch('social-media-detected', { url: customUrl.trim(), platform: socialPlatform });
      customUrl = '';
      return;
    }

    // ── Normal news article scrape ──
    loadingUrl = true;
    try {
      const res = await fetch(`${API_BASE}/scrape-url`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ url: customUrl.trim() }),
      });
      const json = await res.json();
      if (json.data) {
        // Prepend to articles list and auto-select
        articles = [json.data, ...articles.filter(a => a.url !== json.data.url)];
        selectedArticle = json.data;
        customUrl = '';
      } else {
        urlError = json.error || 'Gagal mengambil konten dari URL tersebut';
      }
    } catch (e) {
      console.error(e);
      urlError = 'Gagal terhubung ke server';
    } finally {
      loadingUrl = false;
    }
  }
  
  function selectArticle(article) {
    selectedArticle = article;
  }

  
  function nextStep() {
    dispatch('next', { article: selectedArticle });
  }

  function handleImageError(id: string) {
    brokenImages.add(id);
    brokenImages = brokenImages; // trigger reactivity
  }

  function hasValidImage(item): boolean {
    return item.image_url && item.image_url.length > 0 && !brokenImages.has(item.id);
  }

  function formatTimeAgo(dateStr: string): string {
    if (!dateStr) return '';
    try {
      const date = new Date(dateStr);
      const now = new Date();
      const diffMs = now.getTime() - date.getTime();
      const diffMins = Math.floor(diffMs / 60000);
      if (diffMins < 60) return `${diffMins} menit lalu`;
      const diffHours = Math.floor(diffMins / 60);
      if (diffHours < 24) return `${diffHours} jam lalu`;
      const diffDays = Math.floor(diffHours / 24);
      if (diffDays < 7) return `${diffDays} hari lalu`;
      return date.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' });
    } catch {
      return '';
    }
  }
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl backdrop-blur-sm">
  <h2 class="text-xl font-bold mb-6 text-zinc-100 uppercase tracking-widest border-b border-zinc-800 pb-3">
    Step 1: Scrape & Pilih Sumber Berita
  </h2>

  <!-- Mode Toggle -->
  <div class="flex bg-zinc-950 border border-zinc-800 rounded-xl p-1 mb-6">
    <button
      id="mode-vendor"
      class="flex-1 py-2 px-4 rounded-lg text-sm font-bold transition-all {mode === 'vendor' ? 'bg-indigo-600 text-white shadow-lg shadow-indigo-500/20' : 'text-zinc-400 hover:text-zinc-200'}"
      on:click={() => { mode = 'vendor'; urlError = ''; }}>
      📰 Dari Vendor
    </button>
    <button
      id="mode-url"
      class="flex-1 py-2 px-4 rounded-lg text-sm font-bold transition-all {mode === 'url' ? 'bg-amber-600 text-white shadow-lg shadow-amber-500/20' : 'text-zinc-400 hover:text-zinc-200'}"
      on:click={() => { mode = 'url'; urlError = ''; }}>
      🔗 Dari URL Saya
    </button>
  </div>

  {#if mode === 'vendor'}
    <!-- ─ Vendor Mode (existing) ─ -->
    <div class="space-y-4 mb-8 text-sm">
      <div class="flex flex-col gap-1.5">
        <label class="text-zinc-400 font-semibold" for="source">Sumber Berita</label>
        <select bind:value={source} id="source" class="bg-zinc-950 border border-zinc-800 p-2.5 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 transition-all text-zinc-100">
          {#each sources as src}
            <option value={src}>{src}</option>
          {/each}
        </select>
      </div>

      <div class="flex flex-col gap-1.5">
        <label class="text-zinc-400 font-semibold" for="cat">Kategori</label>
        <select bind:value={category} id="cat" class="bg-zinc-950 border border-zinc-800 p-2.5 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-500 transition-all text-zinc-100">
          {#each categories as cat}
            <option value={cat}>{cat}</option>
          {/each}
        </select>
      </div>

      <button 
        on:click={scrapeNews} 
        disabled={loading}
        class="w-full mt-2 bg-indigo-600 hover:bg-indigo-500 text-white font-bold py-2.5 px-4 rounded-xl shadow-lg transition-all disabled:opacity-50 disabled:cursor-not-allowed">
        {loading ? `Mengambil 25 berita ${category} dari ${source}...` : 'Scrape Berita Trending'}
      </button>
    </div>

  {:else}
    <!-- ─ URL Mode (new) ─ -->
    <div class="space-y-4 mb-6 text-sm">
      <div class="p-3 bg-amber-500/5 border border-amber-500/20 rounded-lg">
        <p class="text-xs text-amber-400 flex items-center gap-2">
          <svg class="w-4 h-4 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0Zm-7-4a1 1 0 1 1-2 0 1 1 0 0 1 2 0ZM9 9a.75.75 0 0 0 0 1.5h.253a.25.25 0 0 1 .244.304l-.459 2.066A1.75 1.75 0 0 0 10.747 15H11a.75.75 0 0 0 0-1.5h-.253a.25.25 0 0 1-.244-.304l.459-2.066A1.75 1.75 0 0 0 9.253 9H9Z" clip-rule="evenodd" /></svg>
          Paste URL artikel dari website manapun. Sistem akan mengekstrak judul, konten, dan gambar otomatis.
        </p>
      </div>

      <div class="flex flex-col gap-1.5">
        <label class="text-zinc-400 font-semibold" for="custom-url">URL Artikel Berita</label>
        <div class="flex gap-2">
          <input
            id="custom-url"
            type="url"
            bind:value={customUrl}
            placeholder="https://www.detik.com/..., https://tempo.co/..., dll"
            class="flex-1 bg-zinc-950 border {urlError ? 'border-red-500' : 'border-zinc-800'} p-2.5 rounded-lg focus:outline-none focus:ring-2 focus:ring-amber-500 transition-all text-zinc-100 text-sm"
            on:keydown={(e) => e.key === 'Enter' && scrapeFromURL()}
          />
          <button
            id="btn-scrape-url"
            on:click={scrapeFromURL}
            disabled={loadingUrl}
            class="bg-amber-600 hover:bg-amber-500 text-white font-bold py-2.5 px-5 rounded-xl shadow-lg transition-all disabled:opacity-50 disabled:cursor-not-allowed whitespace-nowrap text-sm">
            {loadingUrl ? '⏳ Mengambil...' : '🔗 Ambil Berita'}
          </button>
        </div>
        {#if urlError}
          <p class="text-xs text-red-400 flex items-center gap-1">
            <svg class="w-3 h-3" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0Zm-7 4a1 1 0 1 1-2 0 1 1 0 0 1 2 0Zm-1-9a1 1 0 0 1 1 1v4a1 1 0 1 1-2 0V6a1 1 0 0 1 1-1Z" clip-rule="evenodd" /></svg>
            {urlError}
          </p>
        {/if}
      </div>

      <!-- URL tips -->
      <div class="grid grid-cols-2 gap-2 text-[10px] text-zinc-600">
        {#each ['tempo.co', 'kumparan.com', 'tribunnews.com', 'liputan6.com', 'viva.co.id', 'merdeka.com'] as domain}
          <!-- svelte-ignore a11y-click-events-have-key-events -->
          <!-- svelte-ignore a11y-no-static-element-interactions -->
          <span
            class="cursor-pointer hover:text-amber-400 transition-colors flex items-center gap-1"
            on:click={() => customUrl = `https://www.${domain}/`}>
            🔗 {domain}
          </span>
        {/each}
      </div>
    </div>
  {/if}

  {#if articles.length > 0}
    <div class="rounded-xl border border-zinc-800 bg-zinc-950 p-4 mb-6">
      <h3 class="text-xs font-bold text-zinc-500 mb-3 uppercase tracking-wider">
        Hasil Scraping: {articles.length} berita {category} dari {source}
      </h3>
      <div class="space-y-2 max-h-[600px] overflow-y-auto pr-2 custom-scrollbar">
        {#each articles as item, i}
          <!-- svelte-ignore a11y-click-events-have-key-events -->
          <!-- svelte-ignore a11y-no-static-element-interactions -->
          <div 
            class="p-2.5 border rounded-lg cursor-pointer transition-all {selectedArticle?.id === item.id ? 'border-indigo-500 bg-indigo-500/10 shadow-md shadow-indigo-500/10' : 'border-zinc-800 hover:border-zinc-700 hover:bg-zinc-900/80'}"
            on:click={() => selectArticle(item)}>
            <div class="flex items-start gap-3">
              <!-- Radio -->
              <input type="radio" checked={selectedArticle?.id === item.id} class="mt-4 flex-shrink-0 accent-indigo-500" />

              <!-- Thumbnail -->
              <div class="w-16 h-16 flex-shrink-0 rounded-lg overflow-hidden bg-zinc-800 border border-zinc-700/50">
                {#if hasValidImage(item)}
                  <img 
                    src={item.image_url} 
                    alt="" 
                    class="w-full h-full object-cover"
                    on:error={() => handleImageError(item.id)}
                  />
                {:else}
                  <!-- No Image Placeholder -->
                  <div class="w-full h-full flex flex-col items-center justify-center bg-zinc-800/80">
                    <svg class="w-6 h-6 text-zinc-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5">
                      <path stroke-linecap="round" stroke-linejoin="round" d="m2.25 15.75 5.159-5.159a2.25 2.25 0 0 1 3.182 0l5.159 5.159m-1.5-1.5 1.409-1.409a2.25 2.25 0 0 1 3.182 0l2.909 2.909M3.75 21h16.5A2.25 2.25 0 0 0 22.5 18.75V5.25A2.25 2.25 0 0 0 20.25 3H3.75A2.25 2.25 0 0 0 1.5 5.25v13.5A2.25 2.25 0 0 0 3.75 21Z" />
                    </svg>
                    <span class="text-[7px] text-zinc-600 mt-0.5 font-bold">NO IMG</span>
                  </div>
                {/if}
              </div>

              <!-- Content -->
              <div class="flex-1 min-w-0">
                <p class="font-bold text-sm text-zinc-200 line-clamp-2 leading-snug">{i + 1}. {item.title}</p>
                <div class="text-[10px] text-zinc-500 mt-1.5 flex items-center gap-2 flex-wrap">
                  <span class="text-indigo-400 font-semibold">{item.source_name}</span>
                  <span class="w-0.5 h-0.5 bg-zinc-600 rounded-full"></span>
                  <span class="text-emerald-400">{item.category}</span>
                  {#if item.published_at}
                    <span class="w-0.5 h-0.5 bg-zinc-600 rounded-full"></span>
                    <span>{formatTimeAgo(item.published_at)}</span>
                  {/if}
                  {#if hasValidImage(item)}
                    <span class="text-sky-400 flex items-center gap-0.5">
                      <svg class="w-2.5 h-2.5" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M1 5.25A2.25 2.25 0 0 1 3.25 3h13.5A2.25 2.25 0 0 1 19 5.25v9.5A2.25 2.25 0 0 1 16.75 17H3.25A2.25 2.25 0 0 1 1 14.75v-9.5Zm1.5 5.81V14.75c0 .414.336.75.75.75h13.5a.75.75 0 0 0 .75-.75v-2.06l-2.47-2.47a.75.75 0 0 0-1.06 0l-3.22 3.22-1.97-1.97a.75.75 0 0 0-1.06 0L2.5 11.06ZM10 8.5a1.5 1.5 0 1 0-3 0 1.5 1.5 0 0 0 3 0Z" clip-rule="evenodd" /></svg>
                      IMG
                    </span>
                  {:else}
                    <span class="text-zinc-600 flex items-center gap-0.5">
                      <svg class="w-2.5 h-2.5" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M1 5.25A2.25 2.25 0 0 1 3.25 3h13.5A2.25 2.25 0 0 1 19 5.25v9.5A2.25 2.25 0 0 1 16.75 17H3.25A2.25 2.25 0 0 1 1 14.75v-9.5Zm1.5 5.81V14.75c0 .414.336.75.75.75h13.5a.75.75 0 0 0 .75-.75v-2.06l-2.47-2.47a.75.75 0 0 0-1.06 0l-3.22 3.22-1.97-1.97a.75.75 0 0 0-1.06 0L2.5 11.06ZM10 8.5a1.5 1.5 0 1 0-3 0 1.5 1.5 0 0 0 3 0Z" clip-rule="evenodd" /></svg>
                      NO IMG
                    </span>
                  {/if}
                </div>
              </div>
            </div>
          </div>
        {/each}
      </div>
    </div>
  {/if}

  <div class="flex justify-end pt-2 border-t border-zinc-800">
    <button 
      disabled={!selectedArticle}
      on:click={nextStep}
      class="bg-emerald-600 hover:bg-emerald-500 disabled:bg-zinc-800 disabled:text-zinc-500 text-white font-bold py-2.5 px-6 rounded-xl shadow-lg transition-all flex items-center gap-2">
      Lanjut ke Step 2 →
    </button>
  </div>
</div>

<style>
  .custom-scrollbar::-webkit-scrollbar {
    width: 6px;
  }
  .custom-scrollbar::-webkit-scrollbar-track {
    background: transparent;
  }
  .custom-scrollbar::-webkit-scrollbar-thumb {
    background: #374151;
    border-radius: 3px;
  }
  .custom-scrollbar::-webkit-scrollbar-thumb:hover {
    background: #4b5563;
  }
</style>
