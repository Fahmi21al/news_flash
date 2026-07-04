<script lang="ts">
  import { createEventDispatcher, onMount } from 'svelte';
  import { API_BASE } from '../lib/api';

  const dispatch = createEventDispatcher();

  export let socialUrl: string = '';
  export let socialPlatform: string = 'tiktok';

  // ── State ──
  let phase: 'upload' | 'ready' | 'rendering' | 'done' | 'error' = 'upload';
  let errorMsg = '';
  let videoPath = '';
  let uploadedFilename = '';
  let uploading = false;
  let uploadProgress = 0;

  // TTS
  const SUBSCRIBE_CTA = 'Jangan lupa like, subscribe, dan share video ini ya! Ikuti terus konten menarik dari kami!';
  let slide1Text = 'Simak video menarik berikut ini!';
  let slide3Text = SUBSCRIBE_CTA;
  let voiceName = 'Kore';
  let slide1Audio = '';
  let slide3Audio = '';
  let slide1AudioLoading = false;
  let slide3AudioLoading = false;

  // Render
  let slide1Path = '';
  let slide3Path = '';
  let finalVideoPath = '';
  let finalFilename = '';
  let backsoundVolume = 0.20;
  let progressStep = '';
  let progressPct = 0;

  // Done phase — title/description/YT upload
  let ytTitle = '';
  let ytDescription = '';
  let ytHashtags = '#shorts #fyp #viral';
  let descLoading = false;
  let ytStatus: 'idle' | 'uploading' | 'done' | 'error' = 'idle';
  let ytError = '';
  let ytVideoUrl = '';
  let ytConfigured = false;
  let ytAuthenticated = false;
  let ytChannels: any[] = [];
  let selectedChannelId = '';

  const platformLabel: Record<string, string> = {
    tiktok: 'TikTok', instagram: 'Instagram', youtube: 'YouTube Shorts', social: 'Social Media',
  };
  const platformIcon: Record<string, string> = {
    tiktok: '🎵', instagram: '📸', youtube: '▶️', social: '📱',
  };
  const platformDownloadUrl: Record<string, string> = {
    tiktok: 'https://snaptik.app/',
    instagram: 'https://snapinsta.app/',
    youtube: 'https://yt1s.com/',
  };

  onMount(async () => {
    try {
      const res = await fetch(`${API_BASE}/tts/config`);
      if (res.ok) {
        const cfg = await res.json();
        voiceName = cfg.gemini_voice || 'Kore';
      }
    } catch (_) {}
    // Check YouTube status
    try {
      const r = await fetch(`${API_BASE}/youtube/status`);
      if (r.ok) {
        const s = await r.json();
        ytConfigured = s.configured;
        ytAuthenticated = s.authenticated && s.channels?.length > 0;
        if (s.channels) {
          ytChannels = s.channels;
          if (ytChannels.length > 0) {
            selectedChannelId = ytChannels[0].channel_id;
          }
        }
      }
    } catch (_) {}
  });

  // ── Upload video ──
  async function handleFileUpload(event: Event) {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;

    // Validate type
    if (!file.type.startsWith('video/') && !file.name.match(/\.(mp4|mov|mkv|webm|avi)$/i)) {
      errorMsg = 'File harus berupa video (mp4, mov, mkv, webm)';
      return;
    }

    uploading = true;
    errorMsg = '';
    uploadProgress = 0;

    try {
      const formData = new FormData();
      formData.append('video', file);
      formData.append('platform', socialPlatform);
      formData.append('url', socialUrl);

      // Simulate progress since fetch doesn't expose upload progress natively
      const progressInterval = setInterval(() => {
        if (uploadProgress < 85) uploadProgress += 10;
      }, 200);

      const res = await fetch(`${API_BASE}/social/upload-video`, {
        method: 'POST',
        body: formData,
      });

      clearInterval(progressInterval);
      uploadProgress = 100;

      const json = await res.json();
      if (!res.ok || json.error) throw new Error(json.error || 'Upload gagal');

      videoPath = json.video_path;
      uploadedFilename = file.name;
      phase = 'ready';
    } catch (e: any) {
      errorMsg = e.message || 'Upload gagal';
      uploadProgress = 0;
    } finally {
      uploading = false;
    }
  }

  // ── Generate TTS ──
  async function generateTTS(slideKey: 'slide1' | 'slide3') {
    const text = slideKey === 'slide1' ? slide1Text : slide3Text;
    if (!text.trim()) { alert(`Teks ${slideKey} tidak boleh kosong`); return; }
    if (slideKey === 'slide1') slide1AudioLoading = true; else slide3AudioLoading = true;
    try {
      const res = await fetch(`${API_BASE}/generate-tts`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ text: text.trim(), voice_name: voiceName, speaking_rate: 1.1 }),
      });
      const json = await res.json();
      if (!res.ok || json.error) throw new Error(json.error || 'TTS gagal');
      if (slideKey === 'slide1') slide1Audio = json.audioBase64;
      else slide3Audio = json.audioBase64;
    } catch (e: any) {
      alert(`Gagal generate TTS ${slideKey}: ` + e.message);
    } finally {
      if (slideKey === 'slide1') slide1AudioLoading = false; else slide3AudioLoading = false;
    }
  }

  async function generateAllTTS() {
    await generateTTS('slide1');
    await generateTTS('slide3');
  }

  // ── Render ──
  async function renderAll() {
    if (!slide1Audio || !slide3Audio) { alert('Generate TTS untuk Slide 1 dan Slide 3 terlebih dahulu!'); return; }
    phase = 'rendering'; errorMsg = '';
    try {
      progressStep = 'Rendering Slide 1...'; progressPct = 50;
      const r1 = await fetch(`${API_BASE}/social/render-slide`, {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ slide_num: 1, video_path: videoPath, audio_base64: slide1Audio, source_name: platformLabel[socialPlatform] || 'Social Media', tts_text: slide1Text }),
      });
      const j1 = await r1.json();
      if (!r1.ok || j1.error) throw new Error('Slide 1: ' + (j1.error || 'render gagal'));
      slide1Path = j1.output_path;

      progressStep = 'Rendering Slide 3...'; progressPct = 70;
      const r3 = await fetch(`${API_BASE}/social/render-slide`, {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ slide_num: 3, video_path: videoPath, audio_base64: slide3Audio, source_name: platformLabel[socialPlatform] || 'Social Media', tts_text: slide3Text }),
      });
      const j3 = await r3.json();
      if (!r3.ok || j3.error) throw new Error('Slide 3: ' + (j3.error || 'render gagal'));
      slide3Path = j3.output_path;

      progressStep = 'Menggabungkan semua slide + backsound...'; progressPct = 85;
      const rc = await fetch(`${API_BASE}/social/concat`, {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ slide1_path: slide1Path, slide2_video_path: videoPath, slide3_path: slide3Path, title_text: `social_${socialPlatform}_${Date.now()}`, backsound_volume: backsoundVolume }),
      });
      const jc = await rc.json();
      if (!rc.ok || jc.error) throw new Error('Concat: ' + (jc.error || 'gagal'));
      finalVideoPath = jc.output_path;
      finalFilename = jc.filename;
      progressPct = 100; progressStep = 'Selesai!';
      onRenderDone();
      phase = 'done';
    } catch (e: any) {
      phase = 'error'; errorMsg = e.message || 'Terjadi kesalahan saat rendering';
    }
  }

  function downloadFinal() {
    if (finalVideoPath) window.open(`${API_BASE}/download-video?path=${encodeURIComponent(finalVideoPath)}`, '_blank');
  }

  function resetToUpload() {
    phase = 'upload'; videoPath = ''; uploadedFilename = '';
    slide1Audio = ''; slide3Audio = ''; slide1Path = ''; slide3Path = '';
    finalVideoPath = ''; finalFilename = ''; errorMsg = ''; uploadProgress = 0;
    ytTitle = ''; ytDescription = ''; ytHashtags = '#shorts #fyp #viral';
    ytStatus = 'idle'; ytError = ''; ytVideoUrl = '';
  }

  // Auto-fill title from slide1Text when render completes
  function onRenderDone() {
    ytTitle = slide1Text.replace(/[^\w\s\u00C0-\u024F\u0400-\u04FF]/g, '').trim().slice(0, 100) || 'Video Sosial Media';
  }

  // Generate AI description
  async function generateDescription() {
    descLoading = true;
    try {
      const res = await fetch(`${API_BASE}/social/generate-description`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          title: ytTitle,
          slide1_text: slide1Text,
          slide3_text: slide3Text,
          platform: platformLabel[socialPlatform] || 'Social Media',
        }),
      });
      const json = await res.json();
      if (!res.ok || json.error) throw new Error(json.error || 'AI gagal');
      ytDescription = json.description || '';
      ytHashtags = json.hashtags || '#shorts #fyp';
    } catch (e: any) {
      alert('Gagal generate deskripsi: ' + e.message);
    } finally {
      descLoading = false;
    }
  }

  // Connect YouTube
  async function connectYouTube() {
    try {
      const res = await fetch(`${API_BASE}/youtube/auth-url`);
      const json = await res.json();
      if (json.url) window.open(json.url, '_blank', 'width=500,height=600');
      // Poll for auth completion
      const poll = setInterval(async () => {
        const r = await fetch(`${API_BASE}/youtube/status`);
        if (r.ok) {
          const s = await r.json();
          if (s.authenticated) { ytAuthenticated = true; clearInterval(poll); }
        }
      }, 3000);
      setTimeout(() => clearInterval(poll), 120000);
    } catch (e: any) { alert('Gagal mendapatkan URL auth: ' + e.message); }
  }

  // Upload to YouTube Shorts
  async function uploadToYouTube() {
    if (!ytTitle.trim()) { alert('Judul wajib diisi'); return; }
    if (!finalVideoPath) { alert('Video belum tersedia'); return; }
    ytStatus = 'uploading'; ytError = '';
    try {
      const res = await fetch(`${API_BASE}/youtube/upload`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          video_path: finalVideoPath,
          title: ytTitle.trim(),
          description: (ytDescription + '\n\n' + ytHashtags).trim(),
          tags: ytHashtags,
          channel_id: selectedChannelId,
        }),
      });
      const json = await res.json();
      if (!res.ok || json.error) throw new Error(json.error || 'Upload gagal');
      ytVideoUrl = json.url;
      ytStatus = 'done';
    } catch (e: any) {
      ytStatus = 'error'; ytError = e.message || 'Upload gagal';
    }
  }

  $: slide1AudioUrl = slide1Audio ? `data:audio/wav;base64,${slide1Audio}` : '';
  $: slide3AudioUrl = slide3Audio ? `data:audio/wav;base64,${slide3Audio}` : '';
  $: canRender = !!slide1Audio && !!slide3Audio && !!videoPath && phase === 'ready';
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl backdrop-blur-sm">

  <!-- Header -->
  <div class="flex items-center gap-3 mb-5 border-b border-zinc-800 pb-4">
    <span class="text-3xl">{platformIcon[socialPlatform] || '📱'}</span>
    <div>
      <h2 class="text-xl font-bold text-zinc-100 uppercase tracking-widest">Social Media Studio</h2>
      <p class="text-xs text-zinc-500 mt-0.5">
        Mode: <span class="text-amber-400 font-bold">{platformLabel[socialPlatform] || socialPlatform}</span>
        · 3 slide otomatis dari video sosmed
      </p>
    </div>
    <button on:click={() => dispatch('back')} class="ml-auto text-xs text-zinc-500 hover:text-zinc-300 border border-zinc-700 px-3 py-1.5 rounded-lg transition-all">
      ← Ganti URL
    </button>
  </div>

  <!-- URL Info -->
  <div class="mb-5 p-3 bg-zinc-950 border border-zinc-800 rounded-xl flex items-center gap-3">
    <span class="text-xl flex-shrink-0">{platformIcon[socialPlatform] || '🔗'}</span>
    <div class="flex-1 min-w-0">
      <p class="text-[10px] text-zinc-500 font-bold uppercase mb-0.5">URL Sumber</p>
      <p class="text-xs text-zinc-300 truncate">{socialUrl}</p>
    </div>
    {#if platformDownloadUrl[socialPlatform]}
      <a href={platformDownloadUrl[socialPlatform]} target="_blank" rel="noreferrer"
        class="text-[10px] text-amber-400 hover:text-amber-300 border border-amber-500/30 px-2 py-1 rounded-lg whitespace-nowrap transition-all">
        ⬇️ Download di sini
      </a>
    {/if}
  </div>

  <!-- ─── UPLOAD PHASE ─── -->
  {#if phase === 'upload'}
    <!-- Download guide -->
    <div class="mb-5 p-4 bg-indigo-500/5 border border-indigo-500/20 rounded-xl">
      <p class="text-xs font-bold text-indigo-400 mb-2">📥 Cara Download Video</p>
      <ol class="text-[11px] text-zinc-400 space-y-1 list-decimal list-inside leading-relaxed">
        {#if socialPlatform === 'tiktok'}
          <li>Buka <strong class="text-white">snaptik.app</strong> atau <strong class="text-white">ssstik.io</strong></li>
        {:else if socialPlatform === 'instagram'}
          <li>Buka <strong class="text-white">snapinsta.app</strong> atau <strong class="text-white">igram.io</strong></li>
        {:else}
          <li>Buka <strong class="text-white">yt1s.com</strong> atau <strong class="text-white">cobalt.tools</strong></li>
        {/if}
        <li>Paste URL: <span class="font-mono text-amber-300/80">{socialUrl.slice(0, 50)}{socialUrl.length > 50 ? '...' : ''}</span></li>
        <li>Download videonya (format <strong class="text-white">MP4</strong>)</li>
        <li>Upload video di bawah ini</li>
      </ol>
    </div>

    <!-- File Upload Area -->
    <label for="video-upload" class="block cursor-pointer">
      <div class="border-2 border-dashed border-zinc-700 hover:border-amber-500/50 rounded-xl p-8 text-center transition-all {uploading ? 'opacity-50 pointer-events-none' : ''}">
        {#if uploading}
          <div class="w-10 h-10 rounded-full border-4 border-amber-500 border-t-transparent animate-spin mx-auto mb-3"></div>
          <p class="text-sm font-bold text-amber-400 mb-2">Mengupload video...</p>
          <div class="w-full bg-zinc-800 rounded-full h-2 mt-2">
            <div class="bg-amber-500 h-2 rounded-full transition-all duration-300" style="width: {uploadProgress}%"></div>
          </div>
          <p class="text-xs text-zinc-500 mt-1">{uploadProgress}%</p>
        {:else}
          <p class="text-4xl mb-3">🎬</p>
          <p class="text-sm font-bold text-zinc-200">Klik untuk pilih video</p>
          <p class="text-xs text-zinc-500 mt-1">MP4, MOV, MKV, WebM — max 500MB</p>
        {/if}
      </div>
    </label>
    <input
      id="video-upload"
      type="file"
      accept="video/mp4,video/quicktime,video/x-matroska,video/webm,video/avi,.mp4,.mov,.mkv,.webm,.avi"
      class="hidden"
      on:change={handleFileUpload}
      disabled={uploading}
    />

    {#if errorMsg}
      <p class="mt-3 text-xs text-red-400 bg-red-500/10 border border-red-500/20 rounded-lg p-2">{errorMsg}</p>
    {/if}
  {/if}

  <!-- ─── READY / RENDERING / DONE ─── -->
  {#if phase === 'ready' || phase === 'rendering' || phase === 'done'}

    <!-- Video uploaded banner -->
    <div class="mb-5 p-3 bg-emerald-500/5 border border-emerald-500/20 rounded-xl flex items-center gap-3">
      <span class="text-2xl">✅</span>
      <div class="flex-1 min-w-0">
        <p class="text-sm font-bold text-emerald-400">Video berhasil diupload!</p>
        <p class="text-[10px] text-zinc-500 font-mono truncate">{uploadedFilename}</p>
      </div>
      {#if phase === 'ready'}
        <button on:click={resetToUpload} class="text-[10px] text-zinc-500 hover:text-zinc-300 border border-zinc-700 px-2 py-1 rounded-lg transition-all">
          Ganti Video
        </button>
      {/if}
    </div>

    <!-- Slide info cards -->
    <div class="mb-5 grid grid-cols-3 gap-3 text-center">
      <div class="p-3 bg-zinc-950 border border-emerald-500/20 rounded-xl">
        <p class="text-xl mb-1">🎬</p>
        <p class="text-[10px] font-bold text-emerald-400 uppercase">Slide 1</p>
        <p class="text-[9px] text-zinc-500 mt-1">Video + TTS + Overlay</p>
        <p class="text-[9px] text-zinc-600">TTS + 2 detik</p>
      </div>
      <div class="p-3 bg-zinc-950 border border-amber-500/20 rounded-xl">
        <p class="text-xl mb-1">📽️</p>
        <p class="text-[10px] font-bold text-amber-400 uppercase">Slide 2</p>
        <p class="text-[9px] text-zinc-500 mt-1">Video Utuh + Overlay 2</p>
        <p class="text-[9px] text-zinc-600">Full video</p>
      </div>
      <div class="p-3 bg-zinc-950 border border-pink-500/20 rounded-xl">
        <p class="text-xl mb-1">🔔</p>
        <p class="text-[10px] font-bold text-pink-400 uppercase">Slide 3</p>
        <p class="text-[9px] text-zinc-500 mt-1">Video + CTA + Overlay</p>
        <p class="text-[9px] text-zinc-600">TTS + 2 detik</p>
      </div>
    </div>

    <!-- TTS Voice -->
    <div class="mb-4 p-3 bg-zinc-950 border border-indigo-500/20 rounded-xl flex items-center gap-3">
      <span class="text-xs text-zinc-500 font-bold uppercase whitespace-nowrap">🎤 Suara:</span>
      <select id="soc-voice" bind:value={voiceName}
        class="flex-1 bg-zinc-900 border border-zinc-800 p-2 rounded-lg text-white text-xs outline-none focus:border-indigo-500 transition-colors"
        disabled={phase !== 'ready'}>
        <option value="Kore">Kore — Pria Tegas</option>
        <option value="Puck">Puck — Wanita Ekspresif</option>
        <option value="Charon">Charon — Pria Dalam</option>
        <option value="Aoede">Aoede — Wanita Halus</option>
        <option value="Fenrir">Fenrir — Pria Berkarakter</option>
        <option value="Leda">Leda — Wanita Profesional</option>
      </select>
    </div>

    <!-- Slide 1 TTS -->
    <div class="mb-4 p-4 bg-zinc-950 border border-emerald-500/20 rounded-xl">
      <div class="flex items-center justify-between mb-2">
        <h3 class="text-xs font-bold text-emerald-400 uppercase">🎬 Slide 1 — Narasi Pembuka</h3>
        {#if slide1Audio}<span class="text-[9px] bg-emerald-500/20 text-emerald-400 px-2 py-0.5 rounded-full">✓ TTS Siap</span>{/if}
      </div>
      <textarea bind:value={slide1Text} rows="2"
        class="w-full bg-zinc-900 border border-zinc-800 px-3 py-2 rounded-lg text-white text-sm outline-none focus:border-emerald-500 transition-colors resize-none mb-2"
        disabled={phase !== 'ready'}></textarea>
      <div class="flex items-center gap-2">
        <button on:click={() => generateTTS('slide1')} disabled={slide1AudioLoading || phase !== 'ready'}
          class="text-xs bg-emerald-600 hover:bg-emerald-500 text-white font-bold py-1.5 px-3 rounded-lg transition-all disabled:opacity-50">
          {slide1AudioLoading ? '⏳...' : slide1Audio ? '🔄 Re-generate' : '🎙️ Generate TTS'}
        </button>
        {#if slide1AudioUrl}<!-- svelte-ignore a11y-media-has-caption --><audio controls src={slide1AudioUrl} class="flex-1 h-8"></audio>{/if}
      </div>
    </div>

    <!-- Slide 2 info -->
    <div class="mb-4 p-3 bg-zinc-950 border border-amber-500/20 rounded-xl">
      <h3 class="text-xs font-bold text-amber-400 uppercase mb-1">📽️ Slide 2 — Video Utuh (Otomatis)</h3>
      <p class="text-[10px] text-zinc-500">Video diputar penuh dengan <strong class="text-amber-400/80">overlay_2.png</strong>. Tidak ada TTS.</p>
    </div>

    <!-- Slide 3 TTS -->
    <div class="mb-5 p-4 bg-zinc-950 border border-pink-500/20 rounded-xl">
      <div class="flex items-center justify-between mb-2">
        <h3 class="text-xs font-bold text-pink-400 uppercase">🔔 Slide 3 — CTA Like & Subscribe</h3>
        {#if slide3Audio}<span class="text-[9px] bg-pink-500/20 text-pink-400 px-2 py-0.5 rounded-full">✓ TTS Siap</span>{/if}
      </div>
      <textarea bind:value={slide3Text} rows="2"
        class="w-full bg-zinc-900 border border-zinc-800 px-3 py-2 rounded-lg text-white text-sm outline-none focus:border-pink-500 transition-colors resize-none mb-2"
        disabled={phase !== 'ready'}></textarea>
      <div class="flex items-center gap-2">
        <button on:click={() => generateTTS('slide3')} disabled={slide3AudioLoading || phase !== 'ready'}
          class="text-xs bg-pink-600 hover:bg-pink-500 text-white font-bold py-1.5 px-3 rounded-lg transition-all disabled:opacity-50">
          {slide3AudioLoading ? '⏳...' : slide3Audio ? '🔄 Re-generate' : '🎙️ Generate TTS'}
        </button>
        {#if slide3AudioUrl}<!-- svelte-ignore a11y-media-has-caption --><audio controls src={slide3AudioUrl} class="flex-1 h-8"></audio>{/if}
      </div>
    </div>

    <!-- Action buttons (ready phase) -->
    {#if phase === 'ready'}
      <div class="flex flex-col gap-3">
        <button on:click={generateAllTTS} disabled={slide1AudioLoading || slide3AudioLoading}
          class="w-full bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-500 hover:to-purple-500 text-white font-bold py-2.5 rounded-xl text-sm disabled:opacity-50 transition-all">
          {slide1AudioLoading || slide3AudioLoading ? '⏳ Generating TTS...' : '🎙️ Generate Semua TTS Sekaligus'}
        </button>

        <!-- Backsound volume -->
        <div class="p-3 bg-zinc-950 border border-violet-500/20 rounded-xl flex items-center gap-3">
          <span class="text-xs text-zinc-500 whitespace-nowrap">🎵 Backsound:</span>
          <input type="range" min="0.05" max="0.5" step="0.01" bind:value={backsoundVolume} class="flex-1 accent-violet-500" />
          <span class="text-xs text-violet-400 font-bold w-10">{Math.round(backsoundVolume * 100)}%</span>
        </div>

        <button on:click={renderAll} disabled={!canRender}
          class="w-full bg-gradient-to-r from-amber-600 to-orange-600 hover:from-amber-500 hover:to-orange-500 disabled:from-zinc-700 disabled:to-zinc-700 disabled:text-zinc-500 text-white font-bold py-3 rounded-xl text-sm shadow-lg transition-all">
          {!slide1Audio || !slide3Audio ? '⚠️ Generate TTS Dulu' : '🎬 Render Video Final'}
        </button>
      </div>
    {/if}

    <!-- Rendering progress -->
    {#if phase === 'rendering'}
      <div class="p-5 bg-zinc-950 border border-amber-500/20 rounded-xl text-center">
        <div class="w-10 h-10 rounded-full border-4 border-amber-500 border-t-transparent animate-spin mx-auto mb-3"></div>
        <p class="text-sm font-bold text-amber-400">{progressStep}</p>
        <div class="mt-3 w-full bg-zinc-800 rounded-full h-2">
          <div class="bg-amber-500 h-2 rounded-full transition-all duration-700" style="width: {progressPct}%"></div>
        </div>
        <p class="text-xs text-zinc-600 mt-2">{progressPct}%</p>
      </div>
    {/if}

    <!-- Done -->
    {#if phase === 'done'}
      <div class="space-y-4">

        <!-- 🎉 Header -->
        <div class="p-4 bg-emerald-500/5 border border-emerald-500/30 rounded-xl flex items-center gap-3">
          <span class="text-3xl">🎉</span>
          <div class="flex-1 min-w-0">
            <p class="text-sm font-bold text-emerald-400">Video Selesai Dirender!</p>
            <p class="text-[10px] text-zinc-500 font-mono truncate">{finalFilename}</p>
          </div>
          <button on:click={resetToUpload}
            class="text-[10px] border border-zinc-700 hover:bg-zinc-800 text-zinc-400 font-bold py-1.5 px-3 rounded-lg transition-all whitespace-nowrap">
            🔄 Buat Lagi
          </button>
        </div>

        <!-- 📺 Video Preview -->
        <div class="rounded-xl overflow-hidden bg-black border border-zinc-800">
          <!-- svelte-ignore a11y-media-has-caption -->
          <video
            src="{API_BASE}/download-video?path={encodeURIComponent(finalVideoPath)}"
            controls
            playsinline
            class="w-full max-h-64 object-contain"
          ></video>
        </div>

        <!-- 📝 Title & Description untuk YT -->
        <div class="p-4 bg-zinc-950 border border-zinc-800 rounded-xl space-y-3">
          <h3 class="text-xs font-bold text-zinc-300 uppercase tracking-wider">📝 Metadata YouTube Shorts</h3>

          <!-- Title -->
          <div>
            <label class="text-[10px] text-zinc-500 font-bold uppercase mb-1 block">Judul</label>
            <input
              type="text"
              bind:value={ytTitle}
              maxlength="100"
              placeholder="Judul video YouTube Shorts..."
              class="w-full bg-zinc-900 border border-zinc-700 focus:border-amber-500 px-3 py-2 rounded-lg text-white text-sm outline-none transition-colors"
            />
            <p class="text-[9px] text-zinc-600 mt-0.5 text-right">{ytTitle.length}/100</p>
          </div>

          <!-- Description -->
          <div>
            <div class="flex items-center justify-between mb-1">
              <label class="text-[10px] text-zinc-500 font-bold uppercase">Deskripsi</label>
              <button on:click={generateDescription} disabled={descLoading}
                class="text-[10px] bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-white font-bold px-3 py-1 rounded-lg transition-all flex items-center gap-1">
                {#if descLoading}
                  <span class="inline-block w-3 h-3 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
                  Generating...
                {:else}
                  ✨ Generate AI
                {/if}
              </button>
            </div>
            <textarea
              bind:value={ytDescription}
              rows="4"
              placeholder="Deskripsi video... atau klik Generate AI untuk otomatis"
              class="w-full bg-zinc-900 border border-zinc-700 focus:border-indigo-500 px-3 py-2 rounded-lg text-white text-xs outline-none transition-colors resize-none"
            ></textarea>
          </div>

          <!-- Hashtags -->
          <div>
            <label class="text-[10px] text-zinc-500 font-bold uppercase mb-1 block">Hashtags</label>
            <input
              type="text"
              bind:value={ytHashtags}
              placeholder="#shorts #fyp #viral..."
              class="w-full bg-zinc-900 border border-zinc-700 focus:border-pink-500 px-3 py-2 rounded-lg text-white text-xs outline-none transition-colors"
            />
          </div>
        </div>

        <!-- ▶️ YouTube Upload -->
        <div class="p-4 bg-red-500/5 border border-red-500/20 rounded-xl space-y-3">
          <h3 class="text-xs font-bold text-red-400 uppercase tracking-wider flex items-center gap-2">
            <svg class="w-4 h-4 fill-red-500" viewBox="0 0 24 24"><path d="M23.5 6.19a3.02 3.02 0 0 0-2.12-2.14C19.54 3.5 12 3.5 12 3.5s-7.54 0-9.38.55A3.02 3.02 0 0 0 .5 6.19C0 8.04 0 12 0 12s0 3.96.5 5.81a3.02 3.02 0 0 0 2.12 2.14C4.46 20.5 12 20.5 12 20.5s7.54 0 9.38-.55a3.02 3.02 0 0 0 2.12-2.14C24 15.96 24 12 24 12s0-3.96-.5-5.81zM9.75 15.52V8.48L15.5 12l-5.75 3.52z"/></svg>
            Upload ke YouTube Shorts
          </h3>

          {#if !ytConfigured}
            <!-- Not configured -->
            <div class="p-3 bg-zinc-900 rounded-lg text-center">
              <p class="text-xs text-zinc-400 mb-2">YouTube OAuth belum dikonfigurasi.</p>
              <p class="text-[10px] text-zinc-600">Set <code class="text-amber-400">YOUTUBE_CLIENT_ID</code> dan <code class="text-amber-400">YOUTUBE_CLIENT_SECRET</code> di <code>.env</code></p>
            </div>

          {:else if !ytAuthenticated}
            <!-- Not authenticated -->
            <div class="text-center">
              <p class="text-xs text-zinc-400 mb-3">Hubungkan akun YouTube untuk upload langsung.</p>
              <button on:click={connectYouTube}
                class="bg-red-600 hover:bg-red-500 text-white font-bold py-2 px-6 rounded-xl text-sm transition-all">
                🔗 Hubungkan YouTube
              </button>
            </div>

          {:else if ytStatus === 'idle'}
            <!-- Ready to upload -->
            {#if ytChannels.length > 1}
              <div class="mb-3 text-left">
                <label class="text-[10px] font-bold text-zinc-400 uppercase tracking-wider block mb-1">Target Channel:</label>
                <select bind:value={selectedChannelId} class="w-full bg-zinc-950 border border-zinc-800 text-xs text-white p-2 rounded-lg outline-none focus:border-red-500">
                  {#each ytChannels as ch}
                    <option value={ch.channel_id}>{ch.name}</option>
                  {/each}
                </select>
              </div>
            {:else if ytChannels.length === 1}
              <p class="text-[10px] text-emerald-400 mb-3 text-left">✅ Target Channel: <b>{ytChannels[0].name}</b></p>
            {/if}
            <div class="flex gap-2">
              <button on:click={downloadFinal}
                class="flex-1 bg-zinc-700 hover:bg-zinc-600 text-white font-bold py-2.5 rounded-xl text-sm transition-all">
                ⬇️ Download
              </button>
              <button on:click={uploadToYouTube} disabled={!ytTitle.trim()}
                class="flex-1 bg-red-600 hover:bg-red-500 disabled:opacity-40 text-white font-bold py-2.5 rounded-xl text-sm transition-all">
                🚀 Upload Shorts
              </button>
            </div>

          {:else if ytStatus === 'uploading'}
            <!-- Uploading -->
            <div class="text-center py-3">
              <div class="w-8 h-8 rounded-full border-4 border-red-500 border-t-transparent animate-spin mx-auto mb-2"></div>
              <p class="text-sm font-bold text-red-400">Mengupload ke YouTube...</p>
              <p class="text-[10px] text-zinc-500 mt-1">Jangan tutup halaman ini</p>
            </div>

          {:else if ytStatus === 'done'}
            <!-- Upload success -->
            <div class="p-3 bg-emerald-500/10 border border-emerald-500/20 rounded-xl text-center">
              <p class="text-sm font-bold text-emerald-400 mb-1">✅ Upload Berhasil!</p>
              <a href={ytVideoUrl} target="_blank" rel="noreferrer"
                class="text-xs text-amber-400 hover:text-amber-300 underline break-all">{ytVideoUrl}</a>
              <div class="flex gap-2 mt-3">
                <a href={ytVideoUrl} target="_blank" rel="noreferrer"
                  class="flex-1 bg-red-600 hover:bg-red-500 text-white font-bold py-2 rounded-xl text-xs text-center transition-all">
                  Buka di YouTube
                </a>
                <button on:click={downloadFinal}
                  class="flex-1 bg-zinc-700 hover:bg-zinc-600 text-white font-bold py-2 rounded-xl text-xs transition-all">
                  ⬇️ Download
                </button>
              </div>
            </div>

          {:else if ytStatus === 'error'}
            <!-- Upload error -->
            <div class="p-3 bg-red-500/10 border border-red-500/20 rounded-xl">
              <p class="text-xs text-red-400 font-bold mb-1">❌ Upload Gagal</p>
              <p class="text-[10px] text-red-300 mb-2">{ytError}</p>
              <div class="flex gap-2">
                <button on:click={uploadToYouTube}
                  class="flex-1 bg-red-600 hover:bg-red-500 text-white font-bold py-1.5 rounded-lg text-xs transition-all">
                  🔄 Coba Lagi
                </button>
                <button on:click={downloadFinal}
                  class="flex-1 bg-zinc-700 hover:bg-zinc-600 text-white font-bold py-1.5 rounded-lg text-xs transition-all">
                  ⬇️ Download Saja
                </button>
              </div>
            </div>
          {/if}
        </div>

      </div>
    {/if}

  {/if}

  <!-- Error (render error only) -->
  {#if phase === 'error'}
    <div class="p-4 bg-red-500/10 border border-red-500/30 rounded-xl">
      <p class="text-sm text-red-400 font-bold mb-1">❌ Rendering Gagal</p>
      <p class="text-xs text-red-300 mb-3">{errorMsg}</p>
      <div class="flex gap-2">
        <button on:click={() => { phase = 'ready'; errorMsg = ''; }}
          class="text-xs bg-red-600 hover:bg-red-500 text-white font-bold py-1.5 px-4 rounded-lg transition-all">
          🔄 Coba Lagi
        </button>
        <button on:click={resetToUpload}
          class="text-xs border border-zinc-700 text-zinc-400 font-bold py-1.5 px-4 rounded-lg transition-all">
          Upload Ulang
        </button>
      </div>
    </div>
  {/if}

</div>

<style>
  audio { border-radius: 8px; }
</style>
