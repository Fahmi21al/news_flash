<script lang="ts">
  import { API_BASE } from '../lib/api';
  import { onMount } from 'svelte';

  let customUrl = '';
  let rawContent = '';
  let scraping = false;
  let generating = false;
  let errorMessage = '';
  let scrapeSuccessMessage = '';

  // Active sub-tab inside generated output
  let activeSubTab: 'summary' | 'script' | 'storyboard' | 'publishing' = 'summary';

  // Result object
  let sportsData: any = null;

  // Active copied states for feedback
  let copiedField: string | null = null;

  // Edge TTS Configuration loaded from backend
  let edgeVoice = 'id-ID-ArdiNeural';

  // Backsound & final merge states
  let concatenating = false;
  let mergedVideoUrl = '';
  let mergedVideoFilename = '';
  let backsoundUrl = 'backend/assets/backsound.mp3';
  let backsoundVolume = 0.33;
  let mergeError = '';

  let backsoundOption = 'backend/assets/backsound.mp3';
  let customBacksoundUrl = '';

  $: if (backsoundOption === 'custom') {
    backsoundUrl = customBacksoundUrl;
  } else {
    backsoundUrl = backsoundOption;
  }

  onMount(async () => {
    try {
      const res = await fetch(`${API_BASE}/tts/config`);
      const json = await res.json();
      if (json.edge_tts_voice) {
        edgeVoice = json.edge_tts_voice;
      }
    } catch (e) {
      console.error('Gagal memuat konfigurasi Edge TTS:', e);
    }
    await checkYouTubeStatus();
  });

  async function handleScrape() {
    if (!customUrl.trim()) {
      errorMessage = 'Masukkan URL terlebih dahulu';
      return;
    }
    if (!customUrl.startsWith('http')) {
      errorMessage = 'URL harus dimulai dengan http:// atau https://';
      return;
    }

    errorMessage = '';
    scrapeSuccessMessage = '';
    scraping = true;
    try {
      const res = await fetch(`${API_BASE}/scrape-url`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ url: customUrl.trim() }),
      });
      const json = await res.json();
      if (json.data) {
        rawContent = json.data.content || '';
        scrapeSuccessMessage = `Berhasil mengambil berita: "${json.data.title || 'Untitled'}"`;
        customUrl = '';
      } else {
        errorMessage = json.error || 'Gagal mengambil konten dari URL tersebut';
      }
    } catch (e) {
      errorMessage = 'Gagal terhubung ke server scraper';
    } finally {
      scraping = false;
    }
  }

  async function handleGenerate() {
    if (!rawContent.trim()) {
      errorMessage = 'Konten berita tidak boleh kosong. Silakan scrape URL atau ketik/paste konten berita.';
      return;
    }

    errorMessage = '';
    generating = true;
    sportsData = null;
    mergedVideoUrl = '';
    mergeError = '';
    try {
      const res = await fetch(`${API_BASE}/generate-sports-package`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ content: rawContent }),
      });
      const json = await res.json();
      if (json.data) {
        // Initialize extra reactive fields for each storyboard scene
        const initializedStoryboard = (json.data.storyboard || []).map((scene: any) => ({
          ...scene,
          image_url: '',
          preview_url: '',
          audio_base64: '',
          video_path: '',
          generatingTTS: false,
          generatingImage: false,
          rendering: false
        }));
        sportsData = {
          ...json.data,
          storyboard: initializedStoryboard
        };
      } else {
        errorMessage = json.error || 'Gagal memproses AI Sports News Creator';
      }
    } catch (e) {
      errorMessage = 'Gagal terhubung ke server AI';
    } finally {
      generating = false;
    }
  }

  function copyToClipboard(text: string, fieldId: string) {
    navigator.clipboard.writeText(text);
    copiedField = fieldId;
    setTimeout(() => {
      if (copiedField === fieldId) {
        copiedField = null;
      }
    }, 2000);
  }

  function handleReset() {
    customUrl = '';
    rawContent = '';
    sportsData = null;
    errorMessage = '';
    scrapeSuccessMessage = '';
    mergedVideoUrl = '';
    mergeError = '';
  }

  // --- TTS Generation (Edge TTS) ---
  async function generateTTS(index: number) {
    const scene = sportsData.storyboard[index];
    scene.generatingTTS = true;
    sportsData = sportsData; // trigger Svelte update

    try {
      const res = await fetch(`${API_BASE}/tts/test-provider`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          text: scene.narasi,
          provider: 'edge-tts',
          voice: edgeVoice
        })
      });
      const json = await res.json();
      if (json.audioBase64) {
        scene.audio_base64 = json.audioBase64;
      } else {
        alert('Gagal menghasilkan Edge TTS: ' + (json.error || 'Unknown error'));
      }
    } catch (e: any) {
      alert('Koneksi server gagal saat TTS: ' + e.message);
    } finally {
      scene.generatingTTS = false;
      sportsData = sportsData; // trigger Svelte update
    }
  }

  // --- Custom Image Upload ---
  async function handleImageUpload(event: Event, index: number) {
    const target = event.target as HTMLInputElement;
    if (!target.files || target.files.length === 0) return;
    const file = target.files[0];

    const scene = sportsData.storyboard[index];
    const formData = new FormData();
    formData.append('image', file);

    try {
      const res = await fetch(`${API_BASE}/upload-image`, {
        method: 'POST',
        body: formData
      });
      const json = await res.json();
      if (json.image_path) {
        scene.image_url = json.image_path;
        
        // Load local file for browser visual preview
        const reader = new FileReader();
        reader.onload = (e) => {
          scene.preview_url = e.target?.result as string;
          sportsData = sportsData;
        };
        reader.readAsDataURL(file);
      } else {
        alert('Upload gambar gagal: ' + (json.error || 'Unknown error'));
      }
    } catch (e: any) {
      alert('Koneksi upload gagal: ' + e.message);
    } finally {
      sportsData = sportsData;
    }
  }

  // --- Generate AI Image ---
  async function generateAIImage(index: number) {
    const scene = sportsData.storyboard[index];
    scene.generatingImage = true;
    sportsData = sportsData; // trigger reactivity

    try {
      const res = await fetch(`${API_BASE}/generate-image`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          prompt: scene.prompt_gambar,
          negative_prompt: sportsData.negative_prompt || ''
        })
      });
      const json = await res.json();
      if (json.image_path) {
        scene.image_url = json.image_path;
        scene.preview_url = `${API_BASE}/preview-image?path=${encodeURIComponent(json.image_path)}`;
      } else {
        alert('Gagal generate gambar: ' + (json.error || 'Unknown error'));
      }
    } catch (e: any) {
      alert('Koneksi server gagal saat generate gambar: ' + e.message);
    } finally {
      scene.generatingImage = false;
      sportsData = sportsData; // trigger reactivity
    }
  }

  // --- Render Single Scene ---
  async function renderScene(index: number) {
    const scene = sportsData.storyboard[index];
    scene.rendering = true;
    scene.video_path = '';
    sportsData = sportsData;

    let sceneDur = parseFloat(scene.durasi) || 5;

    try {
      const res = await fetch(`${API_BASE}/render-slide`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          slide: {
            image_url: scene.image_url,
            text: scene.narasi,
            duration: sceneDur,
            audio_base64: scene.audio_base64
          },
          slide_index: index,
          source_name: 'Sports Studio'
        })
      });
      const json = await res.json();
      if (json.output_path) {
        scene.video_path = json.output_path;
        scene.durasi = (json.duration || sceneDur).toFixed(1) + 's';
      } else {
        alert('Render scene gagal: ' + (json.error || 'Unknown error'));
      }
    } catch (e: any) {
      alert('Koneksi render gagal: ' + e.message);
    } finally {
      scene.rendering = false;
      sportsData = sportsData;
    }
  }

  // --- Merge All Pre-rendered Scenes (Concat) ---
  async function handleConcat() {
    const renderedScenes = sportsData.storyboard.filter((s: any) => s.video_path);
    if (renderedScenes.length === 0) {
      alert('Harap render setidaknya 1 scene terlebih dahulu!');
      return;
    }

    concatenating = true;
    mergeError = '';
    mergedVideoUrl = '';

    const paths = renderedScenes.map((s: any) => s.video_path);
    try {
      const res = await fetch(`${API_BASE}/concat-slides`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          slide_paths: paths,
          title_text: sportsData.ringkasan.inti_berita || 'Sports_News',
          backsound_url: backsoundUrl,
          backsound_volume: backsoundVolume
        })
      });
      const json = await res.json();
      if (json.output_path) {
        mergedVideoUrl = json.output_path;
        mergedVideoFilename = json.filename || 'merged_sports_studio.mp4';
      } else {
        mergeError = json.error || 'Gagal menggabungkan scenes';
      }
    } catch (e: any) {
      mergeError = 'Koneksi gagal saat menggabungkan: ' + e.message;
    } finally {
      concatenating = false;
    }
  }

  // YouTube Upload & connection states
  let ytConnected = false;
  let ytConnecting = false;
  let ytStatus = { configured: false, authenticated: false, channels: [] };
  let ytChannels: any[] = [];
  let selectedChannelId = '';
  let ytUploading = false;
  let ytUploadedUrl = '';
  let ytTitle = '';
  let ytDescription = '';
  let ytTags = '';

  // Prefill metadata when mergedVideoUrl is generated
  $: if (mergedVideoUrl && sportsData && !ytTitle) {
    ytTitle = sportsData.judul_seo?.[0] || sportsData.ringkasan?.inti_berita || 'Berita Sports';
    if (ytTitle.length > 100) {
      ytTitle = ytTitle.substring(0, 97) + '...';
    }
    const tagsStr = (sportsData.hashtags || []).join(' ');
    ytDescription = `${sportsData.deskripsi || ''}\n\n${sportsData.caption || ''}\n\n${tagsStr}`;
    ytTags = (sportsData.hashtags || []).map((t: string) => t.replace('#', '')).join(', ');
  }

  async function checkYouTubeStatus() {
    try {
      const res = await fetch(`${API_BASE}/youtube/status`);
      ytStatus = await res.json();
      ytConnected = ytStatus.authenticated && ytStatus.channels?.length > 0;
      if (ytStatus.channels) {
        ytChannels = ytStatus.channels;
        if (ytChannels.length > 0) {
          selectedChannelId = ytChannels[0].channel_id;
        }
      }
    } catch (e) {
      console.log('YouTube status check failed:', e);
    }
  }

  async function connectYouTube() {
    ytConnecting = true;
    try {
      const res = await fetch(`${API_BASE}/youtube/auth-url`);
      const json = await res.json();
      if (json.url) {
        window.open(json.url, '_blank', 'width=600,height=700');
        // Poll for connection status
        const pollInterval = setInterval(async () => {
          const statusRes = await fetch(`${API_BASE}/youtube/status`);
          const status = await statusRes.json();
          if (status.authenticated) {
            clearInterval(pollInterval);
            await checkYouTubeStatus();
            ytConnecting = false;
          }
        }, 2000);

        // Stop polling after 5 minutes
        setTimeout(() => {
          clearInterval(pollInterval);
          ytConnecting = false;
        }, 300000);
      }
    } catch (e) {
      alert('Gagal connect YouTube: ' + e.message);
      ytConnecting = false;
    }
  }

  async function uploadToYouTube() {
    if (!mergedVideoUrl) return;
    ytUploading = true;
    try {
      const res = await fetch(`${API_BASE}/youtube/upload`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          video_path: mergedVideoUrl,
          title: ytTitle,
          description: ytDescription,
          tags: ytTags,
          channel_id: selectedChannelId
        })
      });
      const json = await res.json();
      if (json.url) {
        ytUploadedUrl = json.url;
      } else {
        alert('Upload YouTube gagal: ' + (json.error || 'Unknown'));
      }
    } catch (e: any) {
      alert('Koneksi upload YouTube gagal: ' + e.message);
    } finally {
      ytUploading = false;
    }
  }

  // --- Download final video ---
  async function downloadVideo() {
    if (!mergedVideoUrl) return;
    try {
      const res = await fetch(`${API_BASE}/download-video?path=${encodeURIComponent(mergedVideoUrl)}`);
      if (!res.ok) {
        alert('Gagal mengunduh video');
        return;
      }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = mergedVideoFilename || 'merged_sports.mp4';
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      URL.revokeObjectURL(url);
    } catch (e: any) {
      alert('Unduhan gagal: ' + e.message);
    }
  }
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl backdrop-blur-sm">
  <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 mb-6 border-b border-zinc-800 pb-4">
    <div>
      <h2 class="text-xl font-bold text-transparent bg-clip-text bg-gradient-to-r from-violet-400 to-fuchsia-400 uppercase tracking-widest flex items-center gap-2">
        ⚽ Sports Studio: YouTube Shorts Creator
      </h2>
      <p class="text-xs text-zinc-500 mt-1">Generasi paket script, visual, storyboard anime & publishing kit dalam satu alur kerja otomatis.</p>
    </div>
    {#if sportsData}
      <button
        on:click={handleReset}
        class="px-4 py-2 bg-zinc-800 hover:bg-zinc-700 text-zinc-300 hover:text-white rounded-lg text-xs font-bold transition-all flex items-center gap-1.5 border border-zinc-700">
        🔄 Reset Form
      </button>
    {/if}
  </div>

  {#if !sportsData}
    <div class="space-y-6">
      <!-- Scraper Section -->
      <div class="p-4 bg-zinc-950 border border-zinc-800 rounded-xl">
        <label for="sports-url-input" class="block text-xs font-bold text-zinc-400 uppercase tracking-widest mb-2.5">
          🔗 Langkah 1: Ambil Berita Olahraga dari URL (Opsional)
        </label>
        <div class="flex gap-2">
          <input
            id="sports-url-input"
            type="url"
            placeholder="https://sport.detik.com/... atau link artikel sepak bola lainnya"
            bind:value={customUrl}
            class="flex-1 bg-zinc-900 border border-zinc-800 focus:border-violet-500 rounded-xl px-4 py-3 text-sm text-zinc-200 outline-none transition-all placeholder:text-zinc-600"
            disabled={scraping || generating}
            on:keydown={(e) => e.key === 'Enter' && handleScrape()}
          />
          <button
            on:click={handleScrape}
            disabled={scraping || generating || !customUrl.trim()}
            class="px-5 bg-violet-600 hover:bg-violet-500 disabled:bg-zinc-800 text-white rounded-xl text-sm font-bold shadow-lg shadow-violet-500/20 disabled:shadow-none transition-all flex items-center justify-center gap-2 min-w-[120px]">
            {#if scraping}
              <span class="animate-spin text-xs">⏳</span> Scraping...
            {:else}
              <span>🔍 Scrape URL</span>
            {/if}
          </button>
        </div>
        {#if scrapeSuccessMessage}
          <p class="text-xs text-emerald-400 mt-2 flex items-center gap-1">✅ {scrapeSuccessMessage}</p>
        {/if}
      </div>

      <!-- Raw Content Editor -->
      <div class="p-4 bg-zinc-950 border border-zinc-800 rounded-xl">
        <label for="sports-content-input" class="block text-xs font-bold text-zinc-400 uppercase tracking-widest mb-2.5">
          📝 Langkah 2: Isi/Edit Konten Berita
        </label>
        <textarea
          id="sports-content-input"
          placeholder="Tempelkan berita di sini atau scrape dari link di atas..."
          bind:value={rawContent}
          rows="8"
          class="w-full bg-zinc-900 border border-zinc-800 focus:border-violet-500 rounded-xl p-4 text-sm text-zinc-200 outline-none transition-all placeholder:text-zinc-600 resize-y leading-relaxed"
          disabled={generating}
        ></textarea>
        <div class="mt-1.5 flex justify-between items-center text-[10px] text-zinc-500">
          <span>Ketik konten berita minimal 50 karakter untuk hasil optimal.</span>
          <span>{rawContent.length} karakter</span>
        </div>
      </div>

      {#if errorMessage}
        <div class="p-3.5 bg-red-950/30 border border-red-500/30 rounded-xl text-xs text-red-400 flex items-center gap-2">
          <span>❌ Error:</span>
          <span>{errorMessage}</span>
        </div>
      {/if}

      <!-- Generate Button -->
      <button
        on:click={handleGenerate}
        disabled={generating || !rawContent.trim()}
        class="w-full py-4 rounded-xl text-white font-bold bg-gradient-to-r from-violet-600 to-fuchsia-600 hover:from-violet-500 hover:to-fuchsia-500 shadow-xl shadow-violet-500/20 disabled:shadow-none disabled:opacity-50 transition-all flex items-center justify-center gap-2">
        {#if generating}
          <span class="animate-spin text-lg">⏳</span> Memproses AI Sports Shorts Package... (Mungkin memakan waktu 15-30 detik)
        {:else}
          <span>⚽ Generate Sports Shorts Package</span>
        {/if}
      </button>
    </div>
  {:else}
    <!-- Output Section with Tabs -->
    <div class="space-y-6 animate-fadeIn">
      <!-- Sub-Tabs Navigation -->
      <nav class="flex gap-1.5 bg-zinc-950 border border-zinc-800 rounded-xl p-1 overflow-x-auto">
        <button
          on:click={() => activeSubTab = 'summary'}
          class="flex-1 min-w-max py-2 px-3 rounded-lg text-xs font-bold transition-all {activeSubTab === 'summary' ? 'bg-zinc-800 text-violet-400 border border-zinc-700' : 'text-zinc-400 hover:text-zinc-200'}">
          📊 Analisis & Ide
        </button>
        <button
          on:click={() => activeSubTab = 'script'}
          class="flex-1 min-w-max py-2 px-3 rounded-lg text-xs font-bold transition-all {activeSubTab === 'script' ? 'bg-zinc-800 text-violet-400 border border-zinc-700' : 'text-zinc-400 hover:text-zinc-200'}">
          📝 Skrip & Subtitle
        </button>
        <button
          on:click={() => activeSubTab = 'storyboard'}
          class="flex-1 min-w-max py-2 px-3 rounded-lg text-xs font-bold transition-all {activeSubTab === 'storyboard' ? 'bg-zinc-800 text-violet-400 border border-zinc-700' : 'text-zinc-400 hover:text-zinc-200'}">
          🎨 Storyboard & Prompts
        </button>
        <button
          on:click={() => activeSubTab = 'publishing'}
          class="flex-1 min-w-max py-2 px-3 rounded-lg text-xs font-bold transition-all {activeSubTab === 'publishing' ? 'bg-zinc-800 text-violet-400 border border-zinc-700' : 'text-zinc-400 hover:text-zinc-200'}">
          🚀 Publishing Kit
        </button>
      </nav>

      <!-- Panel Content -->

      <!-- TAB 1: SUMMARY / ANALISIS & IDE -->
      {#if activeSubTab === 'summary'}
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <!-- Left side: Ringkasan Analitis -->
          <div class="p-5 bg-zinc-950 border border-zinc-800 rounded-xl space-y-4">
            <h3 class="text-xs font-bold text-violet-400 uppercase tracking-widest border-b border-zinc-800 pb-2">
              🔬 Analisis Berita (Langkah 1)
            </h3>
            
            <div class="space-y-3.5 text-sm">
              <div>
                <span class="text-xs font-bold text-zinc-500 uppercase block">Inti Berita:</span>
                <p class="text-zinc-200 leading-relaxed font-medium mt-0.5">{sportsData.ringkasan.inti_berita}</p>
              </div>
              <hr class="border-zinc-900" />
              <div>
                <span class="text-xs font-bold text-zinc-500 uppercase block">Konflik Utama:</span>
                <p class="text-zinc-200 leading-relaxed font-medium mt-0.5">{sportsData.ringkasan.konflik_utama}</p>
              </div>
              <hr class="border-zinc-900" />
              <div>
                <span class="text-xs font-bold text-zinc-500 uppercase block">Tokoh Utama:</span>
                <p class="text-zinc-200 leading-relaxed font-medium mt-0.5">{sportsData.ringkasan.tokoh_utama}</p>
              </div>
              <hr class="border-zinc-900" />
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <span class="text-xs font-bold text-zinc-500 uppercase block">Fakta Menarik:</span>
                  <p class="text-zinc-200 leading-relaxed mt-0.5">{sportsData.ringkasan.fakta_menarik}</p>
                </div>
                <div>
                  <span class="text-xs font-bold text-zinc-500 uppercase block">Fakta Unik:</span>
                  <p class="text-zinc-200 leading-relaxed mt-0.5">{sportsData.ringkasan.fakta_unik}</p>
                </div>
              </div>
              <hr class="border-zinc-900" />
              <div>
                <span class="text-xs font-bold text-zinc-500 uppercase block">Dampak Berita:</span>
                <p class="text-zinc-200 leading-relaxed mt-0.5">{sportsData.ringkasan.dampak_berita}</p>
              </div>
              <hr class="border-zinc-900" />
              <div>
                <span class="text-xs font-bold text-zinc-500 uppercase block">Angle Menarik:</span>
                <p class="text-emerald-400 font-semibold leading-relaxed mt-0.5">{sportsData.ringkasan.angle_menarik}</p>
              </div>
            </div>
          </div>

          <!-- Right side: Ide Konten & Hook -->
          <div class="space-y-4">
            <!-- Ide Konten -->
            <div class="p-5 bg-zinc-950 border border-zinc-800 rounded-xl space-y-2">
              <h3 class="text-xs font-bold text-violet-400 uppercase tracking-widest border-b border-zinc-800 pb-2">
                💡 Ide Pembahasan Konten
              </h3>
              <p class="text-sm text-zinc-200 leading-relaxed">{sportsData.ide_konten}</p>
            </div>

            <!-- Hook -->
            <div class="p-5 bg-zinc-950 border border-zinc-800 rounded-xl space-y-3 relative overflow-hidden group">
              <div class="absolute right-0 top-0 w-24 h-24 bg-gradient-to-br from-violet-600/10 to-fuchsia-600/10 rounded-bl-full pointer-events-none"></div>
              <div class="flex justify-between items-center border-b border-zinc-800 pb-2">
                <h3 class="text-xs font-bold text-violet-400 uppercase tracking-widest flex items-center gap-1.5">
                  🪝 Hook Utama (Langkah 2)
                </h3>
                <button
                  on:click={() => copyToClipboard(sportsData.hook, 'hook')}
                  class="text-[10px] bg-zinc-800 hover:bg-zinc-700 text-zinc-300 hover:text-white px-2 py-1 rounded transition-all font-bold">
                  {copiedField === 'hook' ? '✅ Terkopi!' : '📋 Salin Hook'}
                </button>
              </div>
              <div>
                <p class="text-lg font-black text-transparent bg-clip-text bg-gradient-to-r from-violet-400 to-fuchsia-400 leading-tight">
                  "{sportsData.hook}"
                </p>
                <p class="text-[10px] text-zinc-500 mt-2 uppercase tracking-wide">Panjang: {sportsData.hook.split(' ').length} Kata (Maksimal 15 kata)</p>
              </div>
            </div>

            <!-- CD Notes Card -->
            <div class="p-5 bg-zinc-950 border border-zinc-800 rounded-xl space-y-3 text-xs text-zinc-400">
              <h4 class="font-bold text-zinc-300 uppercase tracking-wider">📋 Catatan Kreatif Tersemat</h4>
              <ul class="list-disc pl-4 space-y-1 text-zinc-400 font-medium">
                <li>Emosi: Tegang, Penasaran, Kompetitif</li>
                <li>Editing Style: Fast Cut (Zoom, Flash, Motion Blur)</li>
                <li>BGM: Epic Sport dengan Sound Effect: Whoosh, Impact, Crowd Cheer</li>
              </ul>
            </div>
          </div>
        </div>
      {/if}

      <!-- TAB 2: SCRIPT & SUBTITLES -->
      {#if activeSubTab === 'script'}
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <!-- Voiceover Script -->
          <div class="p-5 bg-zinc-950 border border-zinc-800 rounded-xl space-y-3">
            <div class="flex justify-between items-center border-b border-zinc-800 pb-2">
              <h3 class="text-xs font-bold text-violet-400 uppercase tracking-widest">
                📝 Voiceover Script (Langkah 3)
              </h3>
              <button
                on:click={() => copyToClipboard(sportsData.script, 'script')}
                class="text-[10px] bg-zinc-800 hover:bg-zinc-700 text-zinc-300 hover:text-white px-2 py-1 rounded transition-all font-bold">
                {copiedField === 'script' ? '✅ Terkopi!' : '📋 Salin Skrip'}
              </button>
            </div>
            <textarea
              readonly
              rows="12"
              class="w-full bg-zinc-900 border border-zinc-800 focus:border-violet-500 rounded-xl p-4 text-sm text-zinc-200 outline-none leading-relaxed font-mono"
            >{sportsData.script}</textarea>
            <p class="text-[10px] text-zinc-500 uppercase tracking-wide">Estimasi Durasi: 30-45 Detik</p>
          </div>

          <!-- Subtitle List -->
          <div class="p-5 bg-zinc-950 border border-zinc-800 rounded-xl space-y-3">
            <div class="flex justify-between items-center border-b border-zinc-800 pb-2">
              <h3 class="text-xs font-bold text-violet-400 uppercase tracking-widest">
                💬 Subtitle Singkat (Langkah 7)
              </h3>
              <button
                on:click={() => copyToClipboard(sportsData.subtitles.join('\n'), 'subtitles')}
                class="text-[10px] bg-zinc-800 hover:bg-zinc-700 text-zinc-300 hover:text-white px-2 py-1 rounded transition-all font-bold">
                {copiedField === 'subtitles' ? '✅ Terkopi!' : '📋 Salin Semua Subtitle'}
              </button>
            </div>

            <div class="bg-zinc-900 border border-zinc-800 rounded-xl p-4 max-h-[300px] overflow-y-auto space-y-2">
              {#each sportsData.subtitles as sub, idx}
                <div class="flex items-center gap-3 py-1.5 border-b border-zinc-950/60 last:border-b-0 text-sm">
                  <span class="text-[10px] font-bold text-zinc-600 bg-zinc-950 w-5 h-5 rounded-full flex items-center justify-center flex-shrink-0">{idx + 1}</span>
                  <div class="flex-1 min-w-0">
                    <p class="font-bold text-zinc-200">{sub}</p>
                    <span class="text-[9px] text-zinc-500 uppercase">{sub.split(' ').length} Kata</span>
                  </div>
                </div>
              {/each}
            </div>
            <p class="text-[10px] text-zinc-500">Maksimal 6 kata per subtitle untuk memaksimalkan retensi layar Shorts.</p>
          </div>
        </div>
      {/if}

      <!-- TAB 3: STORYBOARD & AI PROMPTS -->
      {#if activeSubTab === 'storyboard'}
        <div class="space-y-4">
          <!-- Global Negative Prompt Card -->
          <div class="p-4 bg-zinc-950 border border-zinc-800 rounded-xl flex flex-col sm:flex-row justify-between items-start sm:items-center gap-3">
            <div class="flex-1 min-w-0">
              <h4 class="text-xs font-bold text-rose-400 uppercase tracking-wider mb-1">🛑 Negative Prompt Gambar AI</h4>
              <p class="text-xs font-mono text-zinc-400 line-clamp-1">{sportsData.negative_prompt}</p>
            </div>
            <button
              on:click={() => copyToClipboard(sportsData.negative_prompt, 'neg_prompt')}
              class="text-[10px] bg-rose-950/40 hover:bg-rose-900/60 border border-rose-500/20 text-rose-300 px-3 py-1.5 rounded-lg transition-all font-bold flex-shrink-0">
              {copiedField === 'neg_prompt' ? '✅ Terkopi!' : '📋 Salin Negative Prompt'}
            </button>
          </div>

          <!-- Scenes Grid -->
          <div class="space-y-4">
            {#each sportsData.storyboard as scene, index}
              <div class="bg-zinc-950 border border-zinc-800 rounded-xl p-5 space-y-4 relative overflow-hidden">
                <!-- Scene Badge -->
                <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-2 border-b border-zinc-900 pb-3">
                  <div class="flex items-center gap-2">
                    <span class="px-2 py-0.5 bg-violet-600/20 text-violet-400 rounded text-xs font-bold uppercase">Scene {scene.scene_num}</span>
                    <span class="text-xs text-zinc-500 font-mono">🕒 Durasi: {scene.durasi}</span>
                  </div>
                </div>

                <!-- Editable Narasi / Voice Over -->
                <div class="w-full mt-1.5">
                  <label for={`narasi-${index}`} class="block text-[10px] font-bold text-zinc-400 uppercase tracking-widest mb-1">
                    🎙️ Teks Voice Over / Narasi
                  </label>
                  <textarea
                    id={`narasi-${index}`}
                    bind:value={scene.narasi}
                    rows="2"
                    class="w-full bg-zinc-900 border border-zinc-850 focus:border-violet-500 rounded-xl p-3 text-xs text-zinc-200 outline-none resize-none font-medium leading-relaxed"
                    placeholder="Masukkan narasi voice over di sini..."
                  ></textarea>
                </div>

                <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <!-- AI Image Prompt -->
                  <div class="p-4 bg-zinc-900 border border-zinc-850 rounded-xl space-y-2 relative group">
                    <div class="flex justify-between items-center mb-1">
                      <span class="text-[10px] font-bold text-violet-400 uppercase tracking-widest">🎨 AI Image Prompt</span>
                      <button
                        on:click={() => copyToClipboard(scene.prompt_gambar, `img_${index}`)}
                        class="text-[9px] bg-zinc-800 hover:bg-zinc-700 text-zinc-300 hover:text-white px-2 py-0.5 rounded transition-all font-bold">
                        {copiedField === `img_${index}` ? '✅ Terkopi!' : '📋 Salin Prompt'}
                      </button>
                    </div>
                    <p class="text-xs text-zinc-300 leading-relaxed font-mono select-all bg-zinc-950/60 p-3 rounded-lg border border-zinc-950">
                      {scene.prompt_gambar}
                    </p>
                  </div>

                  <!-- AI Animation Prompt -->
                  <div class="p-4 bg-zinc-900 border border-zinc-850 rounded-xl space-y-2 relative group">
                    <div class="flex justify-between items-center mb-1">
                      <span class="text-[10px] font-bold text-fuchsia-400 uppercase tracking-widest">🎬 AI Animation Prompt</span>
                      <button
                        on:click={() => copyToClipboard(scene.prompt_animasi, `anim_${index}`)}
                        class="text-[9px] bg-zinc-800 hover:bg-zinc-700 text-zinc-300 hover:text-white px-2 py-0.5 rounded transition-all font-bold">
                        {copiedField === `anim_${index}` ? '✅ Terkopi!' : '📋 Salin Prompt'}
                      </button>
                    </div>
                    <p class="text-xs text-zinc-300 leading-relaxed font-mono select-all bg-zinc-950/60 p-3 rounded-lg border border-zinc-950">
                      {scene.prompt_animasi}
                    </p>
                  </div>
                </div>

                <!-- Scene Actions & Previews -->
                <div class="grid grid-cols-1 md:grid-cols-3 gap-4 pt-4 border-t border-zinc-900/60">
                  <!-- Column 1: Voice Over (Edge TTS) -->
                  <div class="p-3.5 bg-zinc-900/40 border border-zinc-850 rounded-xl space-y-3">
                    <div class="flex justify-between items-center">
                      <span class="text-[10px] font-bold text-violet-400 uppercase tracking-widest flex items-center gap-1">🗣️ Voice Over</span>
                      <button
                        on:click={() => generateTTS(index)}
                        disabled={scene.generatingTTS || !scene.narasi.trim()}
                        class="px-2.5 py-1 bg-violet-600 hover:bg-violet-500 disabled:bg-zinc-800 text-white rounded text-[10px] font-bold transition-all flex items-center gap-1">
                        {#if scene.generatingTTS}
                          <span class="animate-spin text-[8px]">⏳</span> Proses...
                        {:else}
                          🔊 Generate TTS
                        {/if}
                      </button>
                    </div>
                    
                    {#if scene.audio_base64}
                      <audio controls src={`data:audio/mp3;base64,${scene.audio_base64}`} class="w-full h-8 max-h-8 scale-95 opacity-80"></audio>
                    {:else}
                      <p class="text-[10px] text-zinc-500 italic">Belum ada audio. Klik 'Generate TTS'.</p>
                    {/if}
                  </div>

                  <!-- Column 2: Upload Image -->
                  <div class="p-3.5 bg-zinc-900/40 border border-zinc-850 rounded-xl space-y-3">
                    <span class="text-[10px] font-bold text-violet-400 uppercase tracking-widest block">🖼️ Gambar / Image</span>
                    <div class="flex flex-col gap-2">
                      <label class="w-full px-3 py-1.5 bg-zinc-800 hover:bg-zinc-700 text-zinc-300 hover:text-white rounded text-[10px] font-bold text-center cursor-pointer transition-all border border-zinc-750">
                        📁 Unggah Gambar
                        <input
                          type="file"
                          accept=".png,.jpg,.jpeg"
                          class="hidden"
                          on:change={(e) => handleImageUpload(e, index)}
                        />
                      </label>

                      <button
                        on:click={() => generateAIImage(index)}
                        disabled={scene.generatingImage || !scene.prompt_gambar}
                        class="w-full px-3 py-1.5 bg-indigo-650 hover:bg-indigo-500 disabled:bg-zinc-800 text-white rounded text-[10px] font-bold text-center transition-all flex items-center justify-center gap-1 border border-indigo-500/20">
                        {#if scene.generatingImage}
                          <span class="animate-spin text-[8px]">⏳</span> Generating...
                        {:else}
                          🎨 Generate AI Image
                        {/if}
                      </button>
                    </div>

                    {#if scene.image_url}
                      <div class="relative group aspect-video rounded overflow-hidden bg-zinc-950 border border-zinc-850 flex items-center justify-center p-1">
                        {#if scene.preview_url}
                          <img src={scene.preview_url} alt="Scene Preview" class="w-full h-full object-cover rounded" />
                        {:else}
                          <div class="p-2 text-center w-full">
                            <span class="text-zinc-400 block text-[9px] font-mono truncate">{scene.image_url.split(/[/\\]/).pop()}</span>
                            <span class="text-[8px] text-emerald-400 font-bold block mt-0.5">✓ Uploaded</span>
                          </div>
                        {/if}
                      </div>
                    {:else}
                      <p class="text-[10px] text-zinc-500 italic">Gambar belum diunggah.</p>
                    {/if}
                  </div>

                  <!-- Column 3: Render Scene -->
                  <div class="p-3.5 bg-zinc-900/40 border border-zinc-850 rounded-xl space-y-3">
                    <div class="flex justify-between items-center">
                      <span class="text-[10px] font-bold text-violet-400 uppercase tracking-widest">🎬 Render Scene Video</span>
                      <button
                        on:click={() => renderScene(index)}
                        disabled={scene.rendering || !scene.image_url || !scene.audio_base64}
                        class="px-2.5 py-1 bg-fuchsia-600 hover:bg-fuchsia-500 disabled:bg-zinc-800 text-white rounded text-[10px] font-bold transition-all flex items-center gap-1">
                        {#if scene.rendering}
                          <span class="animate-spin text-[8px]">⏳</span> Rendering...
                        {:else}
                          ⚡ Render
                        {/if}
                      </button>
                    </div>

                    {#if scene.video_path}
                      <div class="aspect-video bg-zinc-950 rounded border border-zinc-850 overflow-hidden relative">
                        <video controls src={`${API_BASE}/preview-video?path=${encodeURIComponent(scene.video_path)}`} class="w-full h-full object-contain"></video>
                      </div>
                    {:else}
                      <p class="text-[10px] text-zinc-500 italic">Video belum dirender. Membutuhkan Gambar & TTS.</p>
                    {/if}
                  </div>
                </div>
              </div>
            {/each}
          </div>

          <!-- Backsound & Concatenation Panel -->
          <div class="p-6 bg-zinc-950 border border-zinc-800 rounded-xl space-y-6">
            <h3 class="text-xs font-bold text-violet-400 uppercase tracking-widest border-b border-zinc-900 pb-2">
              🎵 Musik Latar & Penggabungan Video Final
            </h3>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <!-- Backsound controls -->
              <div class="space-y-4">
                <div>
                  <label for="backsound-select" class="block text-[10px] font-bold text-zinc-400 uppercase tracking-widest mb-1.5">
                    Pilih Musik Latar (Backsound)
                  </label>
                  <div class="space-y-2">
                    <select
                      id="backsound-select"
                      bind:value={backsoundOption}
                      class="w-full bg-zinc-900 border border-zinc-800 focus:border-violet-500 rounded-xl px-3 py-2 text-xs text-zinc-200 outline-none transition-all cursor-pointer"
                    >
                      <option value="backend/assets/backsound.mp3">Preset 1: Default Epic Sport (backsound.mp3)</option>
                      <option value="backend/assets/backsound_2.mp3">Preset 2: Alternative Sport (backsound_2.mp3)</option>
                      <option value="custom">Kustom (Masukkan path sendiri)...</option>
                    </select>

                    {#if backsoundOption === 'custom'}
                      <input
                        id="backsound-path"
                        type="text"
                        bind:value={customBacksoundUrl}
                        class="w-full bg-zinc-900 border border-zinc-800 focus:border-violet-500 rounded-xl px-3 py-2 text-xs text-zinc-200 outline-none transition-all font-mono animate-fadeIn"
                        placeholder="Contoh: backend/assets/backsound_2.mp3"
                      />
                    {/if}
                  </div>
                </div>

                <div>
                  <div class="flex justify-between items-center mb-1.5">
                    <label for="backsound-volume" class="text-[10px] font-bold text-zinc-400 uppercase tracking-widest">
                      Volume Backsound
                    </label>
                    <span class="text-xs text-violet-400 font-bold">{Math.round(backsoundVolume * 100)}%</span>
                  </div>
                  <input
                    id="backsound-volume"
                    type="range"
                    min="0"
                    max="1.5"
                    step="0.01"
                    bind:value={backsoundVolume}
                    class="w-full accent-violet-500"
                  />
                </div>
              </div>

              <!-- Merge execution -->
              <div class="flex flex-col justify-center space-y-3">
                <button
                  on:click={handleConcat}
                  disabled={concatenating || sportsData.storyboard.filter(s => s.video_path).length === 0}
                  class="w-full py-3.5 rounded-xl text-white font-bold bg-gradient-to-r from-violet-600 to-fuchsia-600 hover:from-violet-500 hover:to-fuchsia-500 disabled:from-zinc-800 disabled:to-zinc-850 disabled:text-zinc-500 shadow-xl shadow-violet-500/10 disabled:shadow-none transition-all flex items-center justify-center gap-2">
                  {#if concatenating}
                    <span class="animate-spin text-sm">⏳</span> Menggabungkan Scene & Backsound...
                  {:else}
                    <span>🎬 Gabungkan Semua Scene ({sportsData.storyboard.filter(s => s.video_path).length} / 8 Ready)</span>
                  {/if}
                </button>

                {#if mergeError}
                  <p class="text-xs text-red-400">❌ Error: {mergeError}</p>
                {/if}
              </div>
            </div>

            <!-- Merged Video Result Preview -->
            {#if mergedVideoUrl}
              <div class="pt-6 border-t border-zinc-900 grid grid-cols-1 md:grid-cols-3 gap-6">
                <!-- Video player preview -->
                <div class="md:col-span-1 aspect-[9/16] max-h-[380px] bg-zinc-900 rounded-2xl border border-zinc-800 overflow-hidden shadow-2xl flex items-center justify-center mx-auto">
                  <video controls src={`${API_BASE}/preview-video?path=${encodeURIComponent(mergedVideoUrl)}`} class="w-full h-full object-contain"></video>
                </div>
                
                <!-- Info, Download and YT Upload Panel -->
                <div class="md:col-span-2 space-y-5">
                  <div class="text-left">
                    <h4 class="text-sm font-bold text-zinc-200">🎉 Video Sports Shorts Berhasil Digabungkan!</h4>
                    <p class="text-xs text-zinc-500 mt-1">File telah di-render secara penuh dalam format MP4 (9:16) dengan musik latar yang di-mix dengan rapi.</p>
                  </div>
                  
                  <div class="flex flex-wrap gap-3">
                    <button
                      on:click={downloadVideo}
                      class="px-5 py-2.5 bg-emerald-600 hover:bg-emerald-500 text-white rounded-xl text-xs font-bold shadow-lg shadow-emerald-500/20 transition-all flex items-center justify-center gap-1.5">
                      📥 Download Video Final
                    </button>
                  </div>

                  <!-- YouTube Upload Section -->
                  <div class="p-4 bg-zinc-900 border border-zinc-850 rounded-xl space-y-4 text-left">
                    <div class="flex justify-between items-center border-b border-zinc-800 pb-2">
                      <span class="text-xs font-bold text-red-400 uppercase tracking-widest flex items-center gap-1.5">
                        ▶️ Upload ke YouTube Shorts
                      </span>
                      {#if !ytConnected}
                        <button
                          on:click={connectYouTube}
                          disabled={ytConnecting}
                          class="px-3 py-1 bg-red-600 hover:bg-red-500 disabled:bg-zinc-800 text-white rounded text-[10px] font-bold transition-all">
                          {#if ytConnecting}⏳ Menghubungkan...{:else}🔗 Connect YouTube{/if}
                        </button>
                      {:else}
                        <span class="text-[10px] font-bold text-emerald-400 flex items-center gap-1">
                          ● Connected
                        </span>
                      {/if}
                    </div>

                    {#if ytConnected}
                      <div class="space-y-3">
                        <!-- Target Channel selection -->
                        {#if ytChannels.length > 1}
                          <div>
                            <label class="block text-[9px] font-bold text-zinc-500 uppercase tracking-wider mb-1">Target Channel</label>
                            <select bind:value={selectedChannelId} class="w-full bg-zinc-950 border border-zinc-800 focus:border-red-500 rounded-lg px-3 py-2 text-xs text-white outline-none transition-all">
                              {#each ytChannels as ch}
                                <option value={ch.channel_id}>{ch.name}</option>
                              {/each}
                            </select>
                          </div>
                        {/if}

                        <!-- YT Title -->
                        <div>
                          <label for="yt-title" class="block text-[9px] font-bold text-zinc-500 uppercase tracking-wider mb-1">Judul Video (Max 100 Karakter)</label>
                          <input
                            id="yt-title"
                            type="text"
                            bind:value={ytTitle}
                            maxlength="100"
                            class="w-full bg-zinc-950 border border-zinc-800 focus:border-red-500 rounded-lg px-3 py-2 text-xs text-zinc-200 outline-none transition-all"
                            placeholder="Masukkan judul video..."
                          />
                        </div>

                        <!-- YT Description -->
                        <div>
                          <label for="yt-description" class="block text-[9px] font-bold text-zinc-500 uppercase tracking-wider mb-1">Deskripsi Video</label>
                          <textarea
                            id="yt-description"
                            bind:value={ytDescription}
                            rows="4"
                            class="w-full bg-zinc-950 border border-zinc-800 focus:border-red-500 rounded-lg p-3 text-xs text-zinc-200 outline-none resize-y leading-relaxed"
                            placeholder="Masukkan deskripsi..."
                          ></textarea>
                        </div>

                        <!-- YT Tags -->
                        <div>
                          <label for="yt-tags" class="block text-[9px] font-bold text-zinc-500 uppercase tracking-wider mb-1">Tags (Pisahkan dengan koma)</label>
                          <input
                            id="yt-tags"
                            type="text"
                            bind:value={ytTags}
                            class="w-full bg-zinc-950 border border-zinc-800 focus:border-red-500 rounded-lg px-3 py-2 text-xs text-zinc-200 outline-none transition-all"
                            placeholder="soccer, anime, bluelock"
                          />
                        </div>

                        <!-- Action Button -->
                        <div class="pt-2 flex items-center gap-3">
                          <button
                            on:click={uploadToYouTube}
                            disabled={ytUploading || !ytTitle.trim()}
                            class="px-5 py-2.5 bg-red-600 hover:bg-red-500 disabled:bg-zinc-800 text-white rounded-xl text-xs font-bold shadow-lg shadow-red-500/20 transition-all flex items-center gap-1.5">
                            {#if ytUploading}
                              <span class="animate-spin text-xs">⏳</span> Mengunggah...
                            {:else}
                              🚀 Upload Sekarang
                            {/if}
                          </button>

                          {#if ytUploadedUrl}
                            <a
                              href={ytUploadedUrl}
                              target="_blank"
                              rel="noreferrer"
                              class="text-xs text-red-400 hover:underline font-bold flex items-center gap-1">
                              📺 Lihat Video di YouTube ↗
                            </a>
                          {/if}
                        </div>
                      </div>
                    {:else}
                      <p class="text-xs text-zinc-500">Hubungkan akun YouTube Anda terlebih dahulu untuk mengaktifkan fitur upload langsung beserta metadata otomatis.</p>
                    {/if}
                  </div>
                </div>
              </div>
            {/if}
          </div>
        </div>
      {/if}

      <!-- TAB 4: PUBLISHING KIT -->
      {#if activeSubTab === 'publishing'}
        <div class="space-y-4">
          <!-- Titles Card -->
          <div class="p-5 bg-zinc-950 border border-zinc-800 rounded-xl space-y-4">
            <h3 class="text-xs font-bold text-violet-400 uppercase tracking-widest border-b border-zinc-800 pb-2">
              🏷️ Ide Judul Konten (Langkah 8)
            </h3>
            
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <!-- SEO Titles -->
              <div class="space-y-2">
                <span class="text-xs font-bold text-zinc-500 uppercase tracking-wide block">5 Judul SEO Friendly:</span>
                {#each sportsData.judul_seo as title, idx}
                  <div class="flex items-center gap-2 bg-zinc-900 border border-zinc-850 p-2.5 rounded-lg group">
                    <span class="text-[10px] font-bold text-zinc-500 bg-zinc-950 w-5 h-5 rounded-full flex items-center justify-center flex-shrink-0">{idx + 1}</span>
                    <p class="text-xs text-zinc-200 font-bold flex-1 truncate">{title}</p>
                    <button
                      on:click={() => copyToClipboard(title, `seo_${idx}`)}
                      class="text-[8px] uppercase bg-zinc-800 hover:bg-zinc-700 text-zinc-400 group-hover:text-white px-2 py-1 rounded transition-all">
                      {copiedField === `seo_${idx}` ? 'Copied' : 'Copy'}
                    </button>
                  </div>
                {/each}
              </div>

              <!-- Clickable Titles -->
              <div class="space-y-2">
                <span class="text-xs font-bold text-zinc-500 uppercase tracking-wide block">5 Judul Clickable / Viral:</span>
                {#each sportsData.judul_clickable as title, idx}
                  <div class="flex items-center gap-2 bg-zinc-900 border border-zinc-850 p-2.5 rounded-lg group">
                    <span class="text-[10px] font-bold text-zinc-500 bg-zinc-950 w-5 h-5 rounded-full flex items-center justify-center flex-shrink-0">{idx + 1}</span>
                    <p class="text-xs text-zinc-200 font-bold flex-1 truncate">{title}</p>
                    <button
                      on:click={() => copyToClipboard(title, `click_${idx}`)}
                      class="text-[8px] uppercase bg-zinc-800 hover:bg-zinc-700 text-zinc-400 group-hover:text-white px-2 py-1 rounded transition-all">
                      {copiedField === `click_${idx}` ? 'Copied' : 'Copy'}
                    </button>
                  </div>
                {/each}
              </div>
            </div>
          </div>

          <!-- Description, Caption & Hashtags -->
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <!-- SEO Description -->
            <div class="p-5 bg-zinc-950 border border-zinc-800 rounded-xl space-y-3">
              <div class="flex justify-between items-center border-b border-zinc-800 pb-2">
                <h3 class="text-xs font-bold text-violet-400 uppercase tracking-widest">
                  📝 Deskripsi SEO (Langkah 9)
                </h3>
                <button
                  on:click={() => copyToClipboard(sportsData.deskripsi, 'desc')}
                  class="text-[10px] bg-zinc-800 hover:bg-zinc-700 text-zinc-300 hover:text-white px-2 py-1 rounded transition-all font-bold">
                  {copiedField === 'desc' ? '✅' : '📋'}
                </button>
              </div>
              <p class="text-xs text-zinc-300 leading-relaxed font-medium bg-zinc-900 p-3 rounded-lg border border-zinc-850 max-h-[180px] overflow-y-auto">
                {sportsData.deskripsi}
              </p>
            </div>

            <!-- Short Caption -->
            <div class="p-5 bg-zinc-950 border border-zinc-800 rounded-xl space-y-3">
              <div class="flex justify-between items-center border-b border-zinc-800 pb-2">
                <h3 class="text-xs font-bold text-violet-400 uppercase tracking-widest">
                  📱 Caption Pendek (Langkah 10)
                </h3>
                <button
                  on:click={() => copyToClipboard(sportsData.caption, 'caption')}
                  class="text-[10px] bg-zinc-800 hover:bg-zinc-700 text-zinc-300 hover:text-white px-2 py-1 rounded transition-all font-bold">
                  {copiedField === 'caption' ? '✅' : '📋'}
                </button>
              </div>
              <p class="text-xs text-zinc-200 font-bold bg-zinc-900 p-3 rounded-lg border border-zinc-850">
                "{sportsData.caption}"
              </p>
            </div>

            <!-- Hashtags -->
            <div class="p-5 bg-zinc-950 border border-zinc-800 rounded-xl space-y-3">
              <div class="flex justify-between items-center border-b border-zinc-800 pb-2">
                <h3 class="text-xs font-bold text-violet-400 uppercase tracking-widest">
                  #️⃣ Hashtags (Langkah 11)
                </h3>
                <button
                  on:click={() => copyToClipboard(sportsData.hashtags.join(' '), 'hash')}
                  class="text-[10px] bg-zinc-800 hover:bg-zinc-700 text-zinc-300 hover:text-white px-2 py-1 rounded transition-all font-bold">
                  {copiedField === 'hash' ? '✅' : '📋'}
                </button>
              </div>
              <div class="flex flex-wrap gap-1.5">
                {#each sportsData.hashtags as hash}
                  <span class="text-[10px] font-bold bg-violet-600/10 text-violet-400 px-2 py-1 border border-violet-500/10 rounded">
                    {hash}
                  </span>
                {/each}
              </div>
            </div>
          </div>

          <!-- Pin Comment -->
          <div class="p-5 bg-zinc-950 border border-zinc-800 rounded-xl space-y-3">
            <div class="flex justify-between items-center border-b border-zinc-800 pb-2">
              <h3 class="text-xs font-bold text-violet-400 uppercase tracking-widest">
                📌 Pin Comment / Diskusi Penonton (Langkah 12)
              </h3>
              <button
                on:click={() => copyToClipboard(sportsData.pin_comment, 'pin')}
                class="text-[10px] bg-zinc-800 hover:bg-zinc-700 text-zinc-300 hover:text-white px-3 py-1 rounded transition-all font-bold">
                {copiedField === 'pin' ? '✅ Terkopi!' : '📋 Salin Komentar Pin'}
              </button>
            </div>
            <p class="text-sm font-bold text-transparent bg-clip-text bg-gradient-to-r from-violet-300 to-fuchsia-300 bg-zinc-900 border border-zinc-850 p-4 rounded-xl leading-relaxed">
              "{sportsData.pin_comment}"
            </p>
          </div>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .animate-fadeIn {
    animation: fadeIn 0.4s cubic-bezier(0.16, 1, 0.3, 1) forwards;
  }
  @keyframes fadeIn {
    from {
      opacity: 0;
      transform: translateY(6px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }
</style>
