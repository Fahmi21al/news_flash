<script lang="ts">
  import { createEventDispatcher, onMount } from 'svelte';
  import { API_BASE } from '../lib/api';
  
  const dispatch = createEventDispatcher();
  
  export let aiData = null;
  export let slides = [];
  export let sourceName = '';
  export let article = null;
  export let backsoundUrl = '';       // optional: URL of backsound audio
  export let backsoundVolume = 0.33; // default 33%
  
  // Per-slide render state
  let slideRenders = [
    { rendering: false, rendered: false, path: '', duration: 0, error: '' },
    { rendering: false, rendered: false, path: '', duration: 0, error: '' },
    { rendering: false, rendered: false, path: '', duration: 0, error: '' },
  ];

  // Final concat state
  let concatenating = false;
  let exportSuccess = false;
  let videoUrl = null;
  let videoFilename = '';
  let error = '';
  
  let title = '';
  let description = '';
  let hashtags = '';
  let metaLoading = false;

  $: if (aiData && !title) {
    title = `${aiData.title} 😱`;
  }

  $: allSlidesRendered = slideRenders.every(s => s.rendered);
  $: renderedCount = slideRenders.filter(s => s.rendered).length;

  let ytChannels: any[] = [];
  let selectedChannelId = '';

  // Generate AI metadata + check TikTok status on mount
  onMount(async () => {
    if (aiData) {
      await generateMetadata();
    }
    await checkTikTokStatus();
    await fetchYouTubeChannels();
  });

  async function fetchYouTubeChannels() {
    try {
      const res = await fetch(`${API_BASE}/youtube/status`);
      const json = await res.json();
      if (json.channels) {
        ytChannels = json.channels;
        if (ytChannels.length > 0) {
          selectedChannelId = ytChannels[0].channel_id;
        }
      }
    } catch (e) {
      console.error('Failed to fetch YouTube channels:', e);
    }
  }

  async function generateMetadata() {
    metaLoading = true;
    try {
      const res = await fetch(`${API_BASE}/generate-metadata`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          title: aiData?.title || '',
          slide_1: aiData?.slide_1_text || '',
          slide_2: aiData?.slide_2_text || '',
          slide_3: aiData?.slide_3_text || '',
          category: article?.category || 'Nasional',
          source_name: article?.source_name || sourceName || '',
          article_url: article?.url || '',
        })
      });
      const json = await res.json();
      if (json.data) {
        description = json.data.description || description;
        hashtags = json.data.hashtags || hashtags;
      }
    } catch (e) {
      console.error('Metadata generation failed:', e);
      description = `${aiData?.title || 'Berita terkini'} — Simak fakta lengkapnya di video ini!`;
      hashtags = '#beritaviral #shorts #fyp #beritaterkini #indonesia';
    } finally {
      metaLoading = false;
    }
  }

  // ─── Per-Slide Rendering ───

  async function renderSingleSlide(index: number) {
    slideRenders[index].rendering = true;
    slideRenders[index].error = '';
    slideRenders = slideRenders;

    try {
      const slide = slides[index];
      const res = await fetch(`${API_BASE}/render-slide`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          slide: slide,
          slide_index: index,
          source_name: sourceName || 'News',
        })
      });

      const json = await res.json();
      if (json.output_path) {
        slideRenders[index].rendered = true;
        slideRenders[index].path = json.output_path;
        slideRenders[index].duration = json.duration || 0;
      } else {
        slideRenders[index].error = json.error || 'Render gagal';
      }
    } catch (e) {
      console.error(e);
      slideRenders[index].error = 'Koneksi gagal: ' + e.message;
    } finally {
      slideRenders[index].rendering = false;
      slideRenders = slideRenders;
    }
  }

  async function renderAllSlides() {
    for (let i = 0; i < slides.length; i++) {
      if (!slideRenders[i].rendered) {
        await renderSingleSlide(i);
      }
    }
  }

  function getPreviewUrl(path: string): string {
    return `${API_BASE}/preview-video?path=${encodeURIComponent(path)}`;
  }

  // ─── Concat (Final Export) ───

  async function handleConcat() {
    concatenating = true;
    error = '';

    try {
      const paths = slideRenders.map(s => s.path);
      const res = await fetch(`${API_BASE}/concat-slides`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          slide_paths: paths,
          title_text: aiData?.title || 'Breaking News',
          backsound_url: backsoundUrl || '',
          backsound_volume: backsoundVolume || 0.33,
        })
      });

      const json = await res.json();
      if (json.output_path) {
        exportSuccess = true;
        videoUrl = json.output_path;
        videoFilename = json.filename || 'video.mp4';
      } else {
        error = 'Gagal concat: ' + (json.error || 'Unknown error');
      }
    } catch (e) {
      console.error(e);
      error = 'Koneksi gagal saat concat: ' + e.message;
    } finally {
      concatenating = false;
    }
  }

  async function downloadVideo() {
    if (!videoUrl) return;
    try {
      const res = await fetch(`${API_BASE}/download-video?path=${encodeURIComponent(videoUrl)}`);
      if (!res.ok) {
        alert('Gagal download video');
        return;
      }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = videoFilename || 'flash_news.mp4';
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      URL.revokeObjectURL(url);
    } catch (e) {
      alert('Download gagal: ' + e.message);
    }
  }

  let uploading = false;
  export let ytConnected = false;
  let ytUrl = '';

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
      } else {
        alert(json.error || 'Gagal mendapatkan URL auth');
      }
    } catch (e) {
      alert('Gagal connect YouTube: ' + e.message);
    }
  }

  // ─── TikTok State ───
  let ttConnected = false;
  let ttConfigured = false;
  let ttUser = null; // { display_name, avatar_url, open_id }
  let ttUploading = false;
  let ttPublishId = '';
  let ttStatus = ''; // processing | PUBLISH_COMPLETE | failed...
  let ttPrivacy = 'SELF_ONLY';
  let ttPolling = false;



  async function checkTikTokStatus() {
    try {
      const res = await fetch(`${API_BASE}/tiktok/status`);
      const json = await res.json();
      ttConfigured = json.configured;
      ttConnected = json.authenticated;
      if (ttConnected) {
        await loadTikTokUser();
      }
    } catch (e) {
      console.error('TikTok status check failed:', e);
    }
  }

  async function loadTikTokUser() {
    try {
      const res = await fetch(`${API_BASE}/tiktok/user-info`);
      if (res.ok) {
        const json = await res.json();
        ttUser = json;
      }
    } catch (e) {
      console.error('Failed to load TikTok user:', e);
    }
  }

  async function connectTikTok() {
    try {
      const res = await fetch(`${API_BASE}/tiktok/auth-url`);
      const json = await res.json();
      if (json.url) {
        window.open(json.url, '_blank');
        // Poll for auth completion
        const interval = setInterval(async () => {
          await checkTikTokStatus();
          if (ttConnected) clearInterval(interval);
        }, 3000);
        setTimeout(() => clearInterval(interval), 120000);
      } else {
        alert(json.error || 'Gagal mendapatkan TikTok auth URL');
      }
    } catch (e) {
      alert('Gagal connect TikTok: ' + e.message);
    }
  }

  async function disconnectTikTok() {
    if (!confirm('Putuskan koneksi TikTok?')) return;
    try {
      await fetch(`${API_BASE}/tiktok/disconnect`, { method: 'DELETE' });
      ttConnected = false;
      ttUser = null;
      ttStatus = '';
      ttPublishId = '';
    } catch (e) {
      alert('Gagal disconnect: ' + e.message);
    }
  }

  async function uploadToTikTok() {
    if (!videoUrl) return;
    ttUploading = true;
    ttStatus = '';
    ttPublishId = '';
    try {
      const ttTitle = title.slice(0, 150); // TikTok max title: 150 chars
      const res = await fetch(`${API_BASE}/tiktok/upload`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          video_path: videoUrl,
          title: ttTitle,
          privacy_level: ttPrivacy,
        })
      });
      const json = await res.json();
      if (json.publish_id) {
        ttPublishId = json.publish_id;
        ttStatus = 'processing';
        pollTikTokStatus();
      } else {
        alert('TikTok upload gagal: ' + (json.error || 'Unknown'));
      }
    } catch (e) {
      alert('TikTok upload error: ' + e.message);
    } finally {
      ttUploading = false;
    }
  }

  async function pollTikTokStatus() {
    if (!ttPublishId || ttPolling) return;
    ttPolling = true;
    const maxAttempts = 20;
    let attempts = 0;
    const interval = setInterval(async () => {
      attempts++;
      try {
        const res = await fetch(`${API_BASE}/tiktok/publish-status?publish_id=${encodeURIComponent(ttPublishId)}`);
        const json = await res.json();
        if (json.status) {
          ttStatus = json.status;
          if (ttStatus === 'PUBLISH_COMPLETE' || ttStatus.startsWith('failed') || attempts >= maxAttempts) {
            clearInterval(interval);
            ttPolling = false;
          }
        }
      } catch (e) {
        console.error('TikTok status poll error:', e);
      }
    }, 5000);
  }

  function buildSourceAttribution() {
    const src = article?.source_name || sourceName || '';
    const url = article?.url || '';
    if (!src && !url) return '';
    let attr = '\n\n';
    if (src) attr += `Sumber: ${src}`;
    if (url) attr += `\nLink: ${url}`;
    return attr;
  }

  async function uploadToYouTube() {
    if (!videoUrl) return;
    uploading = true;
    try {
      const sourceAttr = buildSourceAttribution();
      const fullDesc = `${title}\n\n${description}${sourceAttr}\n\n${hashtags}`;
      const res = await fetch(`${API_BASE}/youtube/upload`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          video_path: videoUrl,
          title: title,
          description: fullDesc,
          tags: hashtags,
          channel_id: selectedChannelId
        })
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

  function copyMetadata() {
    const sourceAttr = buildSourceAttribution();
    const text = `${title}\n\n${description}${sourceAttr}\n\n${hashtags}`;
    navigator.clipboard.writeText(text).then(() => alert('Copied!'));
  }

  function prevStep() { dispatch('prev'); }
  function resetProject() { dispatch('reset'); }

  let cleaning = false;
  let cleanupMsg = '';
  async function cleanupRenderedFiles() {
    if (!confirm('Hapus semua file render dari temp folder? Video yang belum di-download akan hilang.')) return;
    cleaning = true;
    cleanupMsg = '';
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

  function getAudioPreview(slide) {
    if (slide.audio_base64) {
      return `data:audio/wav;base64,${slide.audio_base64}`;
    }
    return null;
  }

  const slideLabels = ['Slide 1 — Konteks', 'Slide 2 — Dampak', 'Slide 3 — Penutup'];
  const slideColorsCSS = ['border-emerald-500', 'border-indigo-500', 'border-pink-500'];
  const slideBgCSS = ['bg-emerald-600', 'bg-indigo-600', 'bg-pink-600'];
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl backdrop-blur-sm">
  <h2 class="text-xl font-bold mb-6 text-zinc-100 uppercase tracking-widest border-b border-zinc-800 pb-3">
    Step 4: Review & Final Export
  </h2>

  {#if error}
    <div class="mb-6 p-4 bg-red-500/10 border border-red-500/30 rounded-xl flex items-start gap-3 text-red-400 text-sm">
      <span class="shrink-0">⚠️</span>
      <p>{error}</p>
    </div>
  {/if}

  {#if exportSuccess}
    <!-- ═══ SUCCESS STATE ═══ -->
    <div class="p-6 bg-emerald-950/40 border border-emerald-500/50 rounded-xl mb-6 text-center shadow-[0_0_20px_rgba(16,185,129,0.1)]">
      <h3 class="text-xl font-bold text-emerald-400 mb-2">✅ EXPORT SELESAI!</h3>
      <p class="text-zinc-300 text-sm mb-4">Video {slides.length} slide berhasil digabungkan!</p>

      <!-- Final Video Preview -->
      <div class="mb-6 max-w-xs mx-auto">
        <!-- svelte-ignore a11y-media-has-caption -->
        <video controls class="w-full rounded-xl border border-emerald-500/30 shadow-lg"
          src={getPreviewUrl(videoUrl)}>
        </video>
      </div>
      
      <div class="bg-black/50 p-4 rounded-lg inline-block text-left mb-4 border border-zinc-800">
        <p class="text-xs text-zinc-500 font-mono mb-1">📁 File:</p>
        <p class="text-sm font-bold text-zinc-200">{videoFilename}</p>
        <p class="text-[10px] text-zinc-500 mt-1">Resolusi: 1080x1920 (9:16) | {slides.length} Slides</p>
      </div>

      <div class="flex justify-center gap-4 mb-6">
        <button on:click={downloadVideo}
          class="bg-emerald-600 hover:bg-emerald-500 text-white font-bold py-3 px-8 rounded-xl shadow-lg transition-all flex items-center gap-2 text-lg">
          ⬇️ Download Video
        </button>
      </div>

      <!-- Upload Platform Row: YouTube + TikTok -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">

        <!-- YouTube Upload -->
        <div class="p-4 bg-red-950/30 border border-red-500/30 rounded-xl">
          <h4 class="text-sm font-bold text-red-400 mb-3 flex items-center gap-2">▶️ YouTube Shorts</h4>
          {#if ytUrl}
            <div class="bg-emerald-950/50 border border-emerald-500/30 p-3 rounded-lg text-center">
              <p class="text-emerald-400 font-bold mb-2 text-sm">✅ Upload Berhasil!</p>
              <a href={ytUrl} target="_blank" class="text-indigo-400 underline hover:text-indigo-300 text-xs font-mono break-all">{ytUrl}</a>
            </div>
          {:else if !ytConnected}
            <p class="text-xs text-zinc-400 mb-3">Hubungkan akun YouTube untuk upload langsung.</p>
            <button on:click={connectYouTube}
              class="w-full bg-red-600 hover:bg-red-500 text-white font-bold py-2.5 rounded-lg transition-all flex items-center justify-center gap-2 text-sm">
              🔗 Connect YouTube
            </button>
          {:else}
            {#if ytChannels.length > 1}
              <div class="mb-3 text-left">
                <label class="text-[10px] font-bold text-zinc-400 uppercase tracking-wider block mb-1">Target Channel:</label>
                <select bind:value={selectedChannelId} class="w-full bg-zinc-900 border border-zinc-800 text-xs text-white p-2 rounded-lg outline-none focus:border-red-500">
                  {#each ytChannels as ch}
                    <option value={ch.channel_id}>{ch.name}</option>
                  {/each}
                </select>
              </div>
            {:else if ytChannels.length === 1}
              <p class="text-xs text-emerald-400 mb-3">✅ Terhubung ke: <b>{ytChannels[0].name}</b></p>
            {:else}
              <p class="text-xs text-emerald-400 mb-3">✅ YouTube terhubung.</p>
            {/if}
            <button on:click={uploadToYouTube} disabled={uploading}
              class="w-full bg-red-600 hover:bg-red-500 text-white font-bold py-3 rounded-lg transition-all flex items-center justify-center gap-2 disabled:opacity-50">
              {uploading ? '⏳ Uploading...' : '🚀 Upload ke YouTube Shorts'}
            </button>
          {/if}
        </div>

        <!-- TikTok Upload -->
        <div class="p-4 rounded-xl border relative overflow-hidden"
          style="background: linear-gradient(135deg, rgba(0,0,0,0.6) 0%, rgba(22,163,74,0.08) 50%, rgba(239,68,68,0.08) 100%); border-color: rgba(255,255,255,0.12);">
          <!-- TikTok gradient accent bar -->
          <div class="absolute top-0 left-0 right-0 h-0.5" style="background: linear-gradient(90deg, #69c9d0, #ee1d52, #010101);"></div>

          <h4 class="text-sm font-bold mb-3 flex items-center gap-2" style="color: #ee1d52;">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor" style="color:#ee1d52">
              <path d="M19.59 6.69a4.83 4.83 0 01-3.77-4.25V2h-3.45v13.67a2.89 2.89 0 01-2.88 2.5 2.89 2.89 0 01-2.89-2.89 2.89 2.89 0 012.89-2.89c.28 0 .54.04.79.1V9.01a6.33 6.33 0 00-.79-.05 6.34 6.34 0 00-6.34 6.34 6.34 6.34 0 006.34 6.34 6.34 6.34 0 006.33-6.34V8.69a8.16 8.16 0 004.77 1.52V6.76a4.85 4.85 0 01-1-.07z"/>
            </svg>
            TikTok
          </h4>

          {#if !ttConfigured}
            <!-- Not configured -->
            <div class="text-center py-2">
              <p class="text-xs text-zinc-400 mb-2">TikTok API belum dikonfigurasi.</p>
              <div class="text-[10px] text-zinc-500 space-y-0.5">
                <p>1. Register di <a href="https://developers.tiktok.com/" target="_blank" class="text-indigo-400 underline">developers.tiktok.com</a></p>
                <p>2. Tambahkan <code class="bg-zinc-800 px-1 rounded">TIKTOK_CLIENT_ID</code> &amp; <code class="bg-zinc-800 px-1 rounded">TIKTOK_CLIENT_SECRET</code> ke .env</p>
                <p>3. Redirect URI: <code class="bg-zinc-800 px-1 rounded text-emerald-400">localhost:8086/tiktok/callback</code></p>
              </div>
            </div>
          {:else if ttStatus === 'PUBLISH_COMPLETE'}
            <div class="bg-emerald-950/50 border border-emerald-500/30 p-3 rounded-lg text-center">
              <p class="text-emerald-400 font-bold text-sm">✅ Upload ke TikTok Berhasil!</p>
              <p class="text-[10px] text-zinc-400 mt-1">Video sedang diproses oleh TikTok. Cek akunmu!</p>
              <p class="text-[10px] font-mono text-zinc-500 mt-1">ID: {ttPublishId}</p>
            </div>
          {:else if ttStatus.startsWith('failed')}
            <div class="bg-red-950/50 border border-red-500/30 p-3 rounded-lg text-center">
              <p class="text-red-400 font-bold text-sm">❌ Upload Gagal</p>
              <p class="text-[10px] text-zinc-400 mt-1">{ttStatus}</p>
            </div>
          {:else if !ttConnected}
            <p class="text-xs text-zinc-400 mb-3">Hubungkan akun TikTok <strong class="text-white">berbeda</strong> dari YouTube.</p>
            <button on:click={connectTikTok}
              class="w-full text-white font-bold py-2.5 rounded-lg transition-all flex items-center justify-center gap-2 text-sm"
              style="background: linear-gradient(135deg, #010101 0%, #ee1d52 100%);">
              🔗 Connect TikTok Account
            </button>
          {:else}
            <!-- Connected state -->
            {#if ttUser}
              <div class="flex items-center gap-2 mb-3 p-2 bg-black/30 rounded-lg">
                {#if ttUser.avatar_url}
                  <img src={ttUser.avatar_url} alt="TikTok Avatar" class="w-8 h-8 rounded-full object-cover border border-white/10" />
                {/if}
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-bold text-white truncate">{ttUser.display_name || 'TikTok User'}</p>
                  <p class="text-[10px] text-zinc-400">✅ Terhubung</p>
                </div>
                <button on:click={disconnectTikTok} class="text-[10px] text-zinc-500 hover:text-red-400 transition-colors shrink-0">Putuskan</button>
              </div>
            {:else}
              <p class="text-xs text-emerald-400 mb-3">✅ TikTok terhubung.</p>
            {/if}

            <!-- Privacy selector -->
            <div class="mb-3">
              <label class="text-[10px] font-bold text-zinc-500 uppercase" for="tt-privacy">Visibilitas:</label>
              <select id="tt-privacy" bind:value={ttPrivacy}
                class="w-full mt-1 bg-zinc-900 border border-zinc-700 px-2 py-1.5 rounded-lg text-white text-xs">
                <option value="PUBLIC_TO_EVERYONE">🌍 Publik</option>
                <option value="FOLLOWER_OF_CREATOR">👥 Follower Saja</option>
                <option value="MUTUAL_FOLLOW_FRIENDS">🤝 Teman Mutual</option>
                <option value="SELF_ONLY">🔒 Hanya Saya (Sandbox)</option>
              </select>
            </div>

            {#if ttStatus === 'processing' || ttPolling}
              <div class="flex items-center gap-2 mb-2 text-xs text-amber-400">
                <span class="animate-pulse">⏳</span> Memproses di TikTok...
                <span class="text-zinc-500 font-mono text-[10px]">({ttStatus})</span>
              </div>
            {/if}

            <button on:click={uploadToTikTok} disabled={ttUploading || ttPolling}
              class="w-full text-white font-bold py-3 rounded-lg transition-all flex items-center justify-center gap-2 disabled:opacity-50"
              style="background: linear-gradient(135deg, #010101 30%, #ee1d52 100%);">
              {ttUploading ? '⏳ Uploading...' : '🚀 Upload ke TikTok'}
            </button>
          {/if}
        </div>
      </div>

      <div class="text-left bg-zinc-950 p-4 rounded-lg border border-zinc-800 mb-6 space-y-2">
        <p class="text-xs font-bold text-zinc-500 uppercase">📋 Copy untuk Upload:</p>
        <p class="text-sm font-bold text-white">{title}</p>
        <p class="text-xs text-zinc-400">{description}</p>
        {#if article?.source_name || sourceName}
          <p class="text-xs text-zinc-400">
            Sumber: {article?.source_name || sourceName}{#if article?.url} | Link: {article.url}{/if}
          </p>
        {/if}
        <p class="text-xs text-indigo-400 font-mono">{hashtags}</p>
        <button on:click={copyMetadata} class="mt-2 text-xs bg-zinc-800 hover:bg-zinc-700 text-white px-3 py-1.5 rounded-lg transition-all">📋 Copy</button>
      </div>

      <div class="flex items-center justify-center gap-3 flex-wrap">
        <button on:click={resetProject} class="bg-indigo-600 hover:bg-indigo-500 text-white font-bold py-2 px-6 rounded-lg transition-all">
          🔄 Mulai Proyek Baru
        </button>
        <button on:click={cleanupRenderedFiles} disabled={cleaning}
          class="bg-zinc-700 hover:bg-red-600 text-white font-bold py-2 px-6 rounded-lg transition-all disabled:opacity-50">
          {cleaning ? '⏳ Menghapus...' : '🗑️ Hapus File Render'}
        </button>
      </div>
      {#if cleanupMsg}
        <p class="text-xs mt-2 {cleanupMsg.startsWith('✅') ? 'text-emerald-400' : 'text-red-400'}">{cleanupMsg}</p>
      {/if}
    </div>
  {:else}
    <!-- ═══ REVIEW & RENDER STATE ═══ -->
    <div class="space-y-6">

      <!-- Render All Button -->
      <div class="flex items-center justify-between p-4 bg-zinc-950 border border-zinc-800 rounded-xl">
        <div>
          <h3 class="text-sm font-bold text-zinc-200">🎬 Render Per Slide</h3>
          <p class="text-[10px] text-zinc-500 mt-0.5">Render setiap slide satu per satu, lalu preview hasilnya sebelum digabung.</p>
        </div>
        <div class="flex items-center gap-3">
          <span class="text-xs font-bold {allSlidesRendered ? 'text-emerald-400' : 'text-zinc-500'}">
            {renderedCount}/{slides.length} rendered
          </span>
          <button 
            on:click={renderAllSlides}
            disabled={slideRenders.some(s => s.rendering) || allSlidesRendered}
            class="bg-indigo-600 hover:bg-indigo-500 text-white font-bold py-2 px-4 rounded-lg transition-all disabled:opacity-50 text-sm whitespace-nowrap">
            {#if slideRenders.some(s => s.rendering)}
              <span class="animate-pulse">⏳ Rendering...</span>
            {:else if allSlidesRendered}
              ✅ Semua Selesai
            {:else}
              🎬 Render Semua
            {/if}
          </button>
        </div>
      </div>

      <!-- Per-Slide Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        {#each slides as slide, i}
          <div class="border rounded-xl overflow-hidden bg-zinc-900 {slideRenders[i].rendered ? slideColorsCSS[i] : 'border-zinc-700'} transition-all">
            
            <!-- Rendered Video Preview or Source Preview -->
            <div class="aspect-[9/16] relative bg-zinc-800">
              {#if slideRenders[i].rendered}
                <!-- Show rendered video -->
                <!-- svelte-ignore a11y-media-has-caption -->
                <video controls class="w-full h-full object-contain bg-black"
                  src={getPreviewUrl(slideRenders[i].path)}>
                </video>
                <div class="absolute top-2 right-2 bg-emerald-500 text-[10px] px-2 py-0.5 rounded-full font-bold">
                  ✅ {slideRenders[i].duration.toFixed(1)}s
                </div>
              {:else if slide.image_url}
                <img src={slide.image_url} alt="Slide {i+1}" class="w-full h-full object-cover" />
                <div class="absolute bottom-0 left-0 right-0 p-3 bg-gradient-to-t from-black/90 to-transparent">
                  <p class="text-white text-xs font-bold leading-snug drop-shadow-lg">{slide.text}</p>
                </div>
              {:else if slide.video_url}
                <div class="w-full h-full flex flex-col items-center justify-center bg-gradient-to-br from-pink-900/30 to-indigo-900/30 gap-2">
                  <span class="text-4xl">🎬</span>
                  <span class="text-[10px] text-zinc-400">Video Background</span>
                </div>
                <div class="absolute bottom-0 left-0 right-0 p-3 bg-gradient-to-t from-black/90 to-transparent">
                  <p class="text-white text-xs font-bold leading-snug drop-shadow-lg">{slide.text}</p>
                </div>
              {:else}
                <div class="w-full h-full flex items-center justify-center bg-zinc-800">
                  <span class="text-zinc-600">No media</span>
                </div>
              {/if}
              
              <div class="absolute top-2 left-2 {slideBgCSS[i]} text-[10px] px-2 py-0.5 rounded-full font-bold">
                Slide {i + 1}
              </div>
            </div>

            <!-- Slide Info Panel -->
            <div class="p-3 space-y-2 border-t border-zinc-800">
              <!-- Text -->
              <div>
                <p class="text-[10px] font-bold text-zinc-500 uppercase">{slideLabels[i]}</p>
                <p class="text-xs text-zinc-300 mt-0.5 leading-relaxed">{slide.text}</p>
              </div>

              <!-- Audio Player -->
              {#if slide.audio_base64}
                <div class="pt-1">
                  <p class="text-[10px] font-bold text-emerald-400 mb-1">🎤 Audio:</p>
                  <!-- svelte-ignore a11y-media-has-caption -->
                  <audio controls src={getAudioPreview(slide)} class="w-full h-7 outline-none"></audio>
                </div>
              {/if}

              <!-- Media info -->
              <div class="pt-1 text-[10px] text-zinc-500 font-bold uppercase">
                {slide.image_url ? '📷 Gambar HD' : '🎬 Video'}
              </div>

              <!-- Render Button / Status -->
              <div class="pt-1">
                {#if slideRenders[i].error}
                  <p class="text-[10px] text-red-400 mb-1">❌ {slideRenders[i].error}</p>
                {/if}
                
                <button 
                  on:click={() => renderSingleSlide(i)}
                  disabled={slideRenders[i].rendering}
                  class="w-full text-sm font-bold py-2 rounded-lg transition-all flex items-center justify-center gap-1
                    {slideRenders[i].rendered 
                      ? 'bg-zinc-800 hover:bg-zinc-700 text-zinc-300 border border-zinc-700' 
                      : 'bg-indigo-600 hover:bg-indigo-500 text-white'}
                    disabled:opacity-50">
                  {#if slideRenders[i].rendering}
                    <span class="animate-pulse">⏳ Rendering Slide {i+1}...</span>
                  {:else if slideRenders[i].rendered}
                    🔄 Re-render Slide {i+1}
                  {:else}
                    🎬 Render Slide {i+1}
                  {/if}
                </button>
              </div>
            </div>
          </div>
        {/each}
      </div>

      <!-- Concat & Metadata Section -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- Metadata (AI-generated) -->
        <div class="p-4 border border-zinc-800 rounded-xl bg-zinc-950">
          <div class="flex items-center justify-between mb-3">
            <h3 class="text-sm font-bold text-red-500">▶️ YouTube Shorts Metadata</h3>
            <button 
              on:click={generateMetadata}
              disabled={metaLoading}
              class="text-[10px] bg-indigo-600 hover:bg-indigo-500 text-white font-bold py-1 px-2.5 rounded-md transition-all disabled:opacity-50">
              {metaLoading ? '⏳ AI...' : '🤖 Regenerate AI'}
            </button>
          </div>
          {#if metaLoading}
            <div class="flex items-center gap-2 text-xs text-indigo-400 mb-3">
              <span class="animate-pulse">🤖</span> AI sedang membuat deskripsi & hashtag...
            </div>
          {/if}
          <div class="space-y-3 text-sm">
            <div>
              <label class="text-[10px] font-bold text-zinc-500 uppercase" for="meta-title">Title:</label>
              <input id="meta-title" type="text" bind:value={title} class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2 rounded-lg text-white font-bold" />
            </div>
            <div>
              <label class="text-[10px] font-bold text-zinc-500 uppercase" for="meta-desc">Description (AI):</label>
              <textarea id="meta-desc" bind:value={description} rows="6" class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2 rounded-lg text-white text-xs"></textarea>
              {#if article?.source_name || sourceName}
                <p class="text-[10px] text-zinc-500 mt-1">📰 Sumber: <span class="text-zinc-300">{article?.source_name || sourceName}</span>
                  {#if article?.url}
                    | Link: <span class="text-indigo-400">{article.url}</span>
                  {/if}
                </p>
              {/if}
            </div>
            <div>
              <label class="text-[10px] font-bold text-zinc-500 uppercase" for="meta-hash">Hashtags (AI):</label>
              <input id="meta-hash" type="text" bind:value={hashtags} class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2 rounded-lg text-indigo-400 font-mono text-xs" />
            </div>
          </div>
        </div>

        <!-- Concat / Final Export -->
        <div class="p-4 border border-zinc-800 rounded-xl bg-zinc-950 flex flex-col justify-between">
          <div>
            <h3 class="text-sm font-bold text-zinc-300 mb-3">🔗 Gabung & Export Final</h3>
            <div class="text-xs text-zinc-500 space-y-1 mb-4">
              <p>📐 Resolusi: 1080x1920 (9:16)</p>
              <p>🎞️ Slides: {renderedCount}/{slides.length} sudah di-render</p>
              {#each slideRenders as sr, i}
                <p class="flex items-center gap-1.5">
                  <span class={sr.rendered ? 'text-emerald-400' : 'text-zinc-600'}>
                    {sr.rendered ? '✅' : '⬜'}
                  </span>
                  Slide {i+1}: {sr.rendered ? `${sr.duration.toFixed(1)}s` : 'belum di-render'}
                </p>
              {/each}
              {#if allSlidesRendered}
                <p class="text-emerald-400 font-bold mt-2">
                  ⏱️ Total: ~{slideRenders.reduce((a, s) => a + s.duration, 0).toFixed(1)}s
                </p>
              {/if}
            </div>
          </div>
          <button 
            on:click={handleConcat}
            disabled={!allSlidesRendered || concatenating}
            class="w-full bg-gradient-to-r from-red-600 to-indigo-600 hover:from-red-500 hover:to-indigo-500 text-white font-bold py-4 rounded-xl shadow-xl shadow-red-500/20 transition-all text-lg flex items-center justify-center gap-2 disabled:opacity-50">
            {#if concatenating}
              <span class="animate-pulse">🔄 Menggabungkan {slides.length} Slide...</span>
            {:else if !allSlidesRendered}
              ⚠️ Render Semua Slide Dulu
            {:else}
              🚀 GABUNG & EXPORT VIDEO FINAL
            {/if}
          </button>
        </div>
      </div>
    </div>
  {/if}

  {#if !exportSuccess}
    <div class="flex justify-start pt-6 mt-6 border-t border-zinc-800">
      <button 
        on:click={prevStep}
        disabled={concatenating || slideRenders.some(s => s.rendering)}
        class="border border-zinc-700 hover:bg-zinc-800 text-zinc-300 font-bold py-2.5 px-6 rounded-xl transition-all disabled:opacity-50">
        ← Kembali ke Step 3
      </button>
    </div>
  {/if}
</div>
