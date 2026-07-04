<script lang="ts">
  import { createEventDispatcher, onMount } from 'svelte';
  import { API_BASE } from '../lib/api';

  const dispatch = createEventDispatcher();

  // renderedArticles: { article, flashText, audioBase64, videoPath, duration }[]
  export let renderedArticles: any[] = [];
  export let ytConnected = false;

  // ─── State ───
  let concatenating = false;
  let exportDone = false;
  let finalVideoUrl = '';
  let finalFilename = '';
  let exportError = '';

  // Transition settings
  let transition = 'fade';
  let transitionDuration = 0.5;
  const transitionOptions = [
    { value: 'fade',        label: '🌅 Fade (gelap)' },
    { value: 'dissolve',    label: '💫 Dissolve' },
    { value: 'wipeleft',    label: '⬅️ Wipe Left' },
    { value: 'wiperight',   label: '➡️ Wipe Right' },
    { value: 'slideleft',   label: '🔀 Slide Left' },
    { value: 'slideright',  label: '🔀 Slide Right' },
    { value: 'pixelize',    label: '🟦 Pixelize' },
    { value: 'smoothleft',  label: '🌊 Smooth Left' },
    { value: 'smoothright', label: '🌊 Smooth Right' },
  ];

  // YouTube metadata
  let ytTitle = '';
  let ytDescription = '';
  let ytHashtags = '#beritaviral #shorts #fyp #beritaterkini #indonesia #flashnews';
  let metaLoading = false;
  let uploading = false;
  let ytUrl = '';
  let cleaning = false;
  let cleanupMsg = '';

  let ytChannels: any[] = [];
  let selectedChannelId = '';

  onMount(async () => {
    // Build combined title from first article
    if (renderedArticles.length > 0) {
      const first = renderedArticles[0]?.article;
      ytTitle = `Flash News: ${first?.title?.slice(0, 60) || 'Berita Terkini'}... (+${renderedArticles.length - 1} lainnya)`;
    }

    // Build combined description from all flash texts
    buildDescription();
    await checkYouTubeStatus();
  });

  function buildDescription() {
    const lines = renderedArticles.map((ra, i) =>
      `${i + 1}. [${ra.article?.source_name}] ${ra.flashText}`
    ).join('\n');
    ytDescription = `Rangkuman Flash News Terkini:\n\n${lines}\n\nSumber Berita:`;
    const sources = renderedArticles.map(ra => `• ${ra.article?.source_name} – ${ra.article?.url || ra.article?.title}`).join('\n');
    ytDescription += `\n${sources}`;
  }

  async function checkYouTubeStatus() {
    try {
      const res = await fetch(`${API_BASE}/youtube/status`);
      const json = await res.json();
      ytConnected = json.authenticated && json.channels?.length > 0;
      if (json.channels) {
        ytChannels = json.channels;
        if (ytChannels.length > 0) {
          selectedChannelId = ytChannels[0].channel_id;
        }
      }
    } catch {}
  }

  // ─── Concat with transitions ───

  async function handleConcat() {
    concatenating = true;
    exportError = '';

    try {
      const paths = renderedArticles.map(ra => ra.videoPath);
      const combinedTitle = renderedArticles[0]?.article?.title || 'Flash News';

      const res = await fetch(`${API_BASE}/multi-news/concat-articles`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          article_paths: paths,
          title_text: combinedTitle,
          transition: transition,
          transition_duration: transitionDuration,
        }),
      });

      const json = await res.json();
      if (json.output_path) {
        finalVideoUrl = json.output_path;
        finalFilename = json.filename || 'multi_flash_news.mp4';
        exportDone = true;
      } else {
        exportError = json.error || 'Gagal concat video';
      }
    } catch (e) {
      exportError = 'Koneksi gagal: ' + e.message;
    } finally {
      concatenating = false;
    }
  }

  function getPreviewUrl(path: string): string {
    return `${API_BASE}/preview-video?path=${encodeURIComponent(path)}`;
  }

  async function downloadVideo() {
    if (!finalVideoUrl) return;
    try {
      const res = await fetch(`${API_BASE}/download-video?path=${encodeURIComponent(finalVideoUrl)}`);
      if (!res.ok) { alert('Gagal download'); return; }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = finalFilename;
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      URL.revokeObjectURL(url);
    } catch (e) {
      alert('Download gagal: ' + e.message);
    }
  }

  async function connectYouTube() {
    try {
      const res = await fetch(`${API_BASE}/youtube/auth-url`);
      const json = await res.json();
      if (json.url) {
        window.open(json.url, '_blank');
        const interval = setInterval(async () => {
          await checkYouTubeStatus();
          if (ytConnected) clearInterval(interval);
        }, 3000);
        setTimeout(() => clearInterval(interval), 120000);
      }
    } catch (e) {
      alert('Gagal connect YouTube: ' + e.message);
    }
  }

  async function uploadToYouTube() {
    if (!finalVideoUrl) return;
    uploading = true;
    try {
      const sources = renderedArticles.map(ra =>
        `${ra.article?.source_name}${ra.article?.url ? ` – ${ra.article.url}` : ''}`
      ).join('\n');

      const fullDesc = `${ytTitle}\n\n${ytDescription}\n\n${ytHashtags}`;

      const res = await fetch(`${API_BASE}/youtube/upload`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          video_path: finalVideoUrl,
          title: ytTitle,
          description: fullDesc,
          tags: ytHashtags,
          channel_id: selectedChannelId,
        }),
      });
      const json = await res.json();
      if (json.url) {
        ytUrl = json.url;
      } else {
        alert('Upload gagal: ' + (json.error || 'Unknown'));
      }
    } catch (e) {
      alert('Upload error: ' + e.message);
    } finally {
      uploading = false;
    }
  }

  async function cleanupFiles() {
    if (!confirm('Hapus semua file render flash news dari temp?')) return;
    cleaning = true;
    try {
      const res = await fetch(`${API_BASE}/cleanup`, { method: 'DELETE' });
      const json = await res.json();
      cleanupMsg = `✅ ${json.deleted_dirs} folder dihapus, ${json.freed_space_mb} MB dibebaskan`;
    } catch (e) {
      cleanupMsg = `❌ Gagal: ${e.message}`;
    } finally {
      cleaning = false;
    }
  }

  function copyMeta() {
    const text = `${ytTitle}\n\n${ytDescription}\n\n${ytHashtags}`;
    navigator.clipboard.writeText(text).then(() => alert('✅ Metadata disalin!'));
  }

  function prevStep() { dispatch('prev'); }
  function resetAll() { dispatch('reset'); }

  $: totalDuration = renderedArticles.reduce((acc, ra) => acc + (ra.duration || 0), 0);
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl backdrop-blur-sm">
  <!-- Header -->
  <div class="border-b border-zinc-800 pb-4 mb-6">
    <div class="flex items-center gap-3 mb-1">
      <div class="w-8 h-8 bg-gradient-to-br from-amber-500 to-orange-500 rounded-lg flex items-center justify-center text-sm shadow-lg shadow-amber-500/20">
        🚀
      </div>
      <h2 class="text-xl font-bold text-zinc-100 uppercase tracking-widest">Step 5 — Gabung & Publish</h2>
    </div>
    <p class="text-xs text-zinc-500 ml-11">{renderedArticles.length} clip akan digabungkan dengan efek transisi menjadi satu video flash news utuh.</p>
  </div>

  {#if exportError}
    <div class="mb-6 p-4 bg-red-500/10 border border-red-500/30 rounded-xl text-red-400 text-sm">
      ⚠️ {exportError}
    </div>
  {/if}

  {#if !exportDone}
    <!-- ── PRE-EXPORT VIEW ── -->

    <!-- Clip summary -->
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 mb-6">
      <div class="p-3 bg-zinc-950 border border-zinc-800 rounded-xl text-center">
        <p class="text-2xl font-bold text-amber-400">{renderedArticles.length}</p>
        <p class="text-[10px] text-zinc-500 mt-0.5">Clip Berita</p>
      </div>
      <div class="p-3 bg-zinc-950 border border-zinc-800 rounded-xl text-center">
        <p class="text-2xl font-bold text-emerald-400">{totalDuration.toFixed(0)}s</p>
        <p class="text-[10px] text-zinc-500 mt-0.5">Total Durasi</p>
      </div>
      <div class="p-3 bg-zinc-950 border border-zinc-800 rounded-xl text-center">
        <p class="text-2xl font-bold text-violet-400">1080p</p>
        <p class="text-[10px] text-zinc-500 mt-0.5">9:16 Shorts</p>
      </div>
      <div class="p-3 bg-zinc-950 border border-zinc-800 rounded-xl text-center">
        <p class="text-2xl font-bold text-rose-400">{renderedArticles.filter(r => r.audioBase64).length}</p>
        <p class="text-[10px] text-zinc-500 mt-0.5">Dengan TTS</p>
      </div>
    </div>

    <!-- Clip list mini -->
    <div class="p-4 bg-zinc-950 border border-zinc-800 rounded-xl mb-6">
      <h3 class="text-xs font-bold text-zinc-500 uppercase tracking-wider mb-3">📋 Urutan Clip</h3>
      <div class="space-y-2">
        {#each renderedArticles as ra, i}
          <div class="flex items-center gap-3 py-1.5">
            <span class="w-6 h-6 rounded-md bg-gradient-to-br from-amber-600 to-orange-600 flex items-center justify-center text-white text-[10px] font-bold flex-shrink-0">{i + 1}</span>
            <div class="flex-1 min-w-0">
              <p class="text-xs text-zinc-300 font-semibold line-clamp-1">{ra.article?.title}</p>
              <p class="text-[9px] text-zinc-600">{ra.article?.source_name} · {ra.duration?.toFixed(1)}s</p>
            </div>
            {#if i < renderedArticles.length - 1}
              <span class="text-[10px] px-2 py-0.5 rounded-full bg-zinc-800 text-zinc-500 flex-shrink-0">→ {transition}</span>
            {/if}
          </div>
        {/each}
      </div>
    </div>

    <!-- Transition settings -->
    <div class="p-4 bg-zinc-950 border border-zinc-800 rounded-xl mb-6">
      <h3 class="text-xs font-bold text-zinc-400 uppercase tracking-wider mb-4">✨ Efek Transisi Antar Clip</h3>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div class="flex flex-col gap-2">
          <label class="text-[10px] font-bold text-zinc-500 uppercase" for="mn-transition">Jenis Transisi</label>
          <select id="mn-transition" bind:value={transition}
            class="bg-zinc-900 border border-zinc-700 px-3 py-2.5 rounded-lg text-white text-sm focus:outline-none focus:ring-2 focus:ring-amber-500">
            {#each transitionOptions as opt}
              <option value={opt.value}>{opt.label}</option>
            {/each}
          </select>
        </div>
        <div class="flex flex-col gap-2">
          <label class="text-[10px] font-bold text-zinc-500 uppercase" for="mn-trans-dur">
            Durasi Transisi: <span class="text-amber-400">{transitionDuration.toFixed(1)}s</span>
          </label>
          <div class="flex items-center gap-3">
            <span class="text-[10px] text-zinc-600">0.3s</span>
            <input id="mn-trans-dur" type="range" min="0.3" max="1.0" step="0.1" bind:value={transitionDuration}
              class="flex-1 accent-amber-500" />
            <span class="text-[10px] text-zinc-600">1.0s</span>
          </div>
        </div>
      </div>

      <!-- Transition preview chips -->
      <div class="mt-4 flex flex-wrap gap-2">
        {#each transitionOptions as opt}
          <button on:click={() => transition = opt.value}
            class="text-[10px] font-bold px-3 py-1.5 rounded-full transition-all
              {transition === opt.value ? 'bg-amber-500 text-white shadow-md shadow-amber-500/20' : 'bg-zinc-800 text-zinc-400 hover:bg-zinc-700'}">
            {opt.label}
          </button>
        {/each}
      </div>
    </div>

    <!-- Concat button -->
    <button on:click={handleConcat} disabled={concatenating}
      class="w-full bg-gradient-to-r from-amber-500 to-orange-500 hover:from-amber-400 hover:to-orange-400 disabled:opacity-50 text-white font-bold py-5 rounded-2xl shadow-xl shadow-amber-500/20 transition-all text-lg flex items-center justify-center gap-3 mb-6">
      {#if concatenating}
        <span class="animate-spin text-2xl">🔄</span>
        <div class="text-left">
          <p>Menggabungkan {renderedArticles.length} clip...</p>
          <p class="text-xs opacity-70 font-normal">Menerapkan efek transisi "{transition}"</p>
        </div>
      {:else}
        <span class="text-2xl">🚀</span>
        <div class="text-left">
          <p>GABUNG & EXPORT VIDEO FINAL</p>
          <p class="text-xs opacity-70 font-normal">{renderedArticles.length} clip · Transisi: {transition} ({transitionDuration}s)</p>
        </div>
      {/if}
    </button>

  {:else}
    <!-- ── POST-EXPORT SUCCESS VIEW ── -->

    <div class="mb-6 p-6 bg-emerald-950/40 border border-emerald-500/50 rounded-2xl text-center shadow-[0_0_30px_rgba(16,185,129,0.08)]">
      <div class="text-4xl mb-3">🎉</div>
      <h3 class="text-xl font-bold text-emerald-400 mb-1">FLASH NEWS VIDEO SELESAI!</h3>
      <p class="text-sm text-zinc-400">{renderedArticles.length} berita · Total ~{totalDuration.toFixed(0)} detik · 1080×1920</p>
    </div>

    <!-- Video preview -->
    <div class="flex flex-col items-center mb-8">
      <div class="max-w-xs w-full">
        <!-- svelte-ignore a11y-media-has-caption -->
        <video controls class="w-full rounded-2xl border border-emerald-500/30 shadow-2xl"
          src={getPreviewUrl(finalVideoUrl)}>
        </video>
      </div>
      <p class="text-xs text-zinc-500 mt-2">📁 {finalFilename}</p>
    </div>

    <!-- Download button -->
    <div class="flex justify-center mb-8">
      <button on:click={downloadVideo}
        class="bg-emerald-600 hover:bg-emerald-500 text-white font-bold py-3 px-10 rounded-xl shadow-lg shadow-emerald-500/20 transition-all flex items-center gap-2 text-lg">
        ⬇️ Download Video Flash News
      </button>
    </div>

    <!-- YouTube Upload -->
    <div class="border border-zinc-800 rounded-2xl bg-zinc-950 p-5 mb-6">
      <h3 class="text-sm font-bold text-red-400 mb-4 flex items-center gap-2">▶️ Upload ke YouTube Shorts</h3>

      <!-- Metadata editing -->
      <div class="space-y-3 mb-5">
        <div>
          <label class="text-[10px] font-bold text-zinc-500 uppercase mb-1 block" for="mn-yt-title">Judul Video</label>
          <input id="mn-yt-title" type="text" bind:value={ytTitle}
            class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2 rounded-lg text-white font-bold text-sm focus:outline-none focus:ring-1 focus:ring-red-500" />
        </div>
        <div>
          <label class="text-[10px] font-bold text-zinc-500 uppercase mb-1 block" for="mn-yt-desc">Deskripsi</label>
          <textarea id="mn-yt-desc" bind:value={ytDescription} rows="8"
            class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2 rounded-lg text-white text-xs resize-none focus:outline-none focus:ring-1 focus:ring-red-500">
          </textarea>
        </div>
        <div>
          <label class="text-[10px] font-bold text-zinc-500 uppercase mb-1 block" for="mn-yt-tags">Hashtag</label>
          <input id="mn-yt-tags" type="text" bind:value={ytHashtags}
            class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2 rounded-lg text-indigo-400 text-xs font-mono focus:outline-none focus:ring-1 focus:ring-red-500" />
        </div>

        <!-- Sources summary -->
        <div class="p-3 bg-zinc-900 border border-zinc-800 rounded-lg">
          <p class="text-[10px] font-bold text-zinc-500 uppercase mb-2">📰 Sumber Berita</p>
          {#each renderedArticles as ra}
            <div class="flex items-start gap-2 text-[10px] text-zinc-400 mb-1">
              <span class="text-rose-400 font-semibold">{ra.article?.source_name}</span>
              <span>—</span>
              <span class="line-clamp-1">{ra.article?.title}</span>
            </div>
          {/each}
        </div>
      </div>

      <!-- Target Channel selection -->
      {#if ytConnected}
        {#if ytChannels.length > 1}
          <div class="mb-4 text-left">
            <label class="text-[10px] font-bold text-zinc-500 uppercase tracking-wider block mb-1">Target Channel:</label>
            <select bind:value={selectedChannelId} class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2 rounded-lg text-white font-bold text-xs focus:outline-none focus:ring-1 focus:ring-red-500">
              {#each ytChannels as ch}
                <option value={ch.channel_id}>{ch.name}</option>
              {/each}
            </select>
          </div>
        {:else if ytChannels.length === 1}
          <p class="text-[10px] text-emerald-400 mb-3 text-left">✅ Target Channel: <b>{ytChannels[0].name}</b></p>
        {/if}
      {/if}

      <div class="flex gap-3">
        <button on:click={copyMeta}
          class="flex-1 bg-zinc-800 hover:bg-zinc-700 text-white font-bold py-2.5 rounded-xl transition-all text-sm">
          📋 Copy Metadata
        </button>

        {#if ytUrl}
          <div class="flex-1 bg-emerald-950/50 border border-emerald-500/30 rounded-xl p-3 text-center">
            <p class="text-emerald-400 font-bold text-xs mb-1">✅ Upload Berhasil!</p>
            <a href={ytUrl} target="_blank"
              class="text-indigo-400 underline hover:text-indigo-300 text-[10px] font-mono break-all">{ytUrl}</a>
          </div>
        {:else if !ytConnected}
          <button on:click={connectYouTube}
            class="flex-1 bg-red-600 hover:bg-red-500 text-white font-bold py-2.5 rounded-xl transition-all text-sm flex items-center justify-center gap-2">
            🔗 Connect YouTube
          </button>
        {:else}
          <button on:click={uploadToYouTube} disabled={uploading}
            class="flex-1 bg-red-600 hover:bg-red-500 disabled:opacity-50 text-white font-bold py-2.5 rounded-xl transition-all text-sm flex items-center justify-center gap-2">
            {uploading ? '⏳ Uploading...' : '🚀 Upload ke YouTube'}
          </button>
        {/if}
      </div>
    </div>

    <!-- Actions -->
    <div class="flex items-center justify-center gap-3 flex-wrap">
      <button on:click={resetAll}
        class="bg-gradient-to-r from-rose-600 to-orange-600 hover:from-rose-500 hover:to-orange-500 text-white font-bold py-2.5 px-8 rounded-xl transition-all shadow-lg">
        🔄 Buat Flash News Baru
      </button>
      <button on:click={cleanupFiles} disabled={cleaning}
        class="bg-zinc-800 hover:bg-red-600/20 border border-zinc-700 hover:border-red-500/30 text-zinc-300 font-bold py-2.5 px-6 rounded-xl transition-all disabled:opacity-50 text-sm">
        {cleaning ? '⏳...' : '🗑️ Bersihkan File Render'}
      </button>
    </div>
    {#if cleanupMsg}
      <p class="text-xs mt-2 text-center {cleanupMsg.startsWith('✅') ? 'text-emerald-400' : 'text-red-400'}">{cleanupMsg}</p>
    {/if}
  {/if}

  {#if !exportDone}
    <div class="flex justify-start pt-4 border-t border-zinc-800">
      <button on:click={prevStep} disabled={concatenating}
        class="border border-zinc-700 hover:bg-zinc-800 disabled:opacity-50 text-zinc-300 font-bold py-2.5 px-6 rounded-xl transition-all text-sm">
        ← Kembali ke Render
      </button>
    </div>
  {/if}
</div>
