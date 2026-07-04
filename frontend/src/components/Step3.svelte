<script lang="ts">
  import { createEventDispatcher, onMount } from 'svelte';
  import { API_BASE } from '../lib/api';
  
  const dispatch = createEventDispatcher();
  
  export let article = null;
  export let aiData = null;
  export let newsImageUrl = '';
  
  let loadingVideos = false;
  let loadingPhotos = false;
  
  // Per-slide audio state
  let audioPerSlide = { slide1: null, slide2: null, slide3: null };
  let audioLoading = { slide1: false, slide2: false, slide3: false };
  // Track audio duration per slide (set from manual upload or TTS probe)
  let audioDurationPerSlide: { slide1: number; slide2: number; slide3: number } = { slide1: 0, slide2: 0, slide3: 0 };
  
  let pexelsResults = [];
  let pexelsPhotoResults = [];
  let selectedVideos = { slide2: null, slide3: null };
  let selectedSlide1Photo = null;
  let searchQuery = '';
  let slide1SearchQuery = '';

  // Local video upload state for slide 2 & 3
  let localVideoSlide2: string | null = null; // base64 data URL
  let localVideoSlide2Name: string = '';
  let localVideoSlide3: string | null = null;
  let localVideoSlide3Name: string = '';
  let uploadingLocalVideo = { slide2: false, slide3: false };

  // Backsound state — fixed local file, no UI selection needed
  const BACKSOUND_LOCAL_PATH = 'D:\\flash-news-studio\\backend\\assets\\backsound.mp3';
  let backsoundVolume = 0.33; // 33% default
  
  // Slide 1 image: either from news or from Pexels
  let slide1ImageUrl = '';
  $: slide1ImageUrl = newsImageUrl || (selectedSlide1Photo ? getPhotoUrl(selectedSlide1Photo) : '');

  // TTS Config (loaded from Settings)
  let ttsConfig = {
    gemini_voice: 'Kore',
    mistral_voice_id: '',
    edge_tts_voice: 'id-ID-ArdiNeural',
  };

  // Manual audio upload per slide (overrides TTS-generated audio)
  let manualAudioPerSlide: { slide1: boolean; slide2: boolean; slide3: boolean } = { slide1: false, slide2: false, slide3: false };
  let voiceName = 'Kore';
  let speed = 1.1;

  const geminiVoices = [
    { value: 'Kore',   label: 'Kore — Pria Tegas' },
    { value: 'Puck',   label: 'Puck — Wanita Ekspresif' },
    { value: 'Charon', label: 'Charon — Pria Dalam' },
    { value: 'Aoede',  label: 'Aoede — Wanita Halus' },
    { value: 'Fenrir', label: 'Fenrir — Pria Berkarakter' },
    { value: 'Leda',   label: 'Leda — Wanita Profesional' },
  ];

  onMount(async () => {
    try {
      const res = await fetch(`${API_BASE}/tts/config`);
      if (res.ok) {
        const cfg = await res.json();
        ttsConfig = { ...ttsConfig, ...cfg };
        voiceName = ttsConfig.gemini_voice || 'Kore';
      }
    } catch (e) {
      console.warn('Gagal load TTS config, pakai default:', e);
    }
  });




  // Auto-generate search query from AI data
  $: if (aiData && !searchQuery) {
    searchQuery = aiData.title || article?.category || 'news';
  }
  $: if (aiData && !slide1SearchQuery) {
    slide1SearchQuery = aiData.title || article?.category || 'news indonesia';
  }

  // Check if all audio generated
  $: allAudioReady = audioPerSlide.slide1 && audioPerSlide.slide2 && audioPerSlide.slide3;
  
  // Check if slide 1 has media
  $: slide1HasMedia = !!slide1ImageUrl;
  
  // Check if we can proceed — local video or pexels video counts
  $: slide2HasVideo = !!localVideoSlide2 || !!selectedVideos.slide2 || pexelsResults.length > 0;
  $: slide3HasVideo = !!localVideoSlide3 || !!selectedVideos.slide3 || pexelsResults.length > 0;
  $: canProceed = allAudioReady && slide1HasMedia && (slide2HasVideo || slide3HasVideo);

  async function generateSlideAudio(slideKey: string, text: string) {
    audioLoading[slideKey] = true;
    try {
      const res = await fetch(`${API_BASE}/generate-tts`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ 
          text: text, 
          voice_name: voiceName, 
          speaking_rate: speed 
        })
      });
      
      const json = await res.json();
      if (json.audioBase64) {
        audioPerSlide[slideKey] = `data:audio/wav;base64,${json.audioBase64}`;
        audioPerSlide = audioPerSlide; // trigger reactivity
      } else {
        alert('Gagal generate audio: ' + (json.error || 'Unknown'));
      }
    } catch (e) {
      console.error(e);
      alert('Gagal generate suara untuk slide');
    } finally {
      audioLoading[slideKey] = false;
      audioLoading = audioLoading;
    }
  }

  async function generateAllAudio() {
    const SUBSCRIBE_CTA = 'Jangan lupa subscribe, like, dan share video ini ya!';
    const slides = [
      { key: 'slide1', text: aiData.slide_1_text },
      { key: 'slide2', text: aiData.slide_2_text },
      { key: 'slide3', text: aiData.slide_3_text + ' ' + SUBSCRIBE_CTA },
    ];
    for (const s of slides) {
      if (!audioPerSlide[s.key]) {
        await generateSlideAudio(s.key, s.text);
      }
    }
  }

  async function loadVideoBackgrounds() {
    loadingVideos = true;
    try {
      const q = encodeURIComponent(searchQuery || 'news');
      const res = await fetch(`${API_BASE}/search-background?q=${q}&per_page=80`);
      const json = await res.json();
      if (json.data) {
        pexelsResults = json.data;
      }
    } catch (e) {
      console.error(e);
      alert('Gagal mengambil video latar');
    } finally {
      loadingVideos = false;
    }
  }

  async function searchSlide1Photos() {
    loadingPhotos = true;
    try {
      const q = encodeURIComponent(slide1SearchQuery || 'news');
      const res = await fetch(`${API_BASE}/search-photos?q=${q}&per_page=15`);
      const json = await res.json();
      if (json.data) {
        pexelsPhotoResults = json.data;
      }
    } catch (e) {
      console.error(e);
      alert('Gagal mengambil foto dari Pexels');
    } finally {
      loadingPhotos = false;
    }
  }

  function selectVideoForSlide(slideKey, video) {
    selectedVideos[slideKey] = video;
    selectedVideos = selectedVideos;
  }

  function selectSlide1Photo(photo) {
    selectedSlide1Photo = photo;
  }

  function getVideoUrl(video) {
    if (!video || !video.video_files) return '';
    const hd = video.video_files.find(f => f.quality === 'hd');
    const sd = video.video_files.find(f => f.quality === 'sd');
    return (hd || sd || video.video_files[0])?.link || '';
  }

  function getPhotoUrl(photo) {
    if (!photo || !photo.src) return '';
    // Use portrait for 9:16, or large2x for high quality
    return photo.src.portrait || photo.src.large2x || photo.src.large || photo.src.original || '';
  }

  // Extract raw base64 from data URL
  function extractBase64(dataUrl: string): string {
    if (!dataUrl) return '';
    const idx = dataUrl.indexOf(',');
    return idx !== -1 ? dataUrl.substring(idx + 1) : dataUrl;
  }

  // Get audio duration via Web Audio API (for manual uploads)
  async function getAudioDuration(dataUrl: string): Promise<number> {
    return new Promise((resolve) => {
      try {
        const ctx = new AudioContext();
        fetch(dataUrl)
          .then(r => r.arrayBuffer())
          .then(buf => ctx.decodeAudioData(buf))
          .then(decoded => { ctx.close(); resolve(decoded.duration); })
          .catch(() => resolve(0));
      } catch { resolve(0); }
    });
  }

  // Upload local video file for a specific slide (slide2 or slide3)
  async function uploadLocalVideo(slideKey: 'slide2' | 'slide3', event: Event) {
    const input = event.target as HTMLInputElement;
    const file = input?.files?.[0];
    if (!file) return;

    uploadingLocalVideo[slideKey] = true;
    uploadingLocalVideo = uploadingLocalVideo;

    const reader = new FileReader();
    reader.onload = (e) => {
      const dataUrl = e.target?.result as string;
      if (dataUrl) {
        if (slideKey === 'slide2') {
          localVideoSlide2 = dataUrl;
          localVideoSlide2Name = file.name;
          // Clear Pexels selection for this slide when local is chosen
          selectedVideos.slide2 = null;
          selectedVideos = selectedVideos;
        } else {
          localVideoSlide3 = dataUrl;
          localVideoSlide3Name = file.name;
          selectedVideos.slide3 = null;
          selectedVideos = selectedVideos;
        }
      }
      uploadingLocalVideo[slideKey] = false;
      uploadingLocalVideo = uploadingLocalVideo;
    };
    reader.readAsDataURL(file);
    input.value = '';
  }

  // Upload manual audio file for a slide
  async function uploadManualAudio(slideKey: string, event: Event) {
    const input = event.target as HTMLInputElement;
    const file = input?.files?.[0];
    if (!file) return;

    audioLoading[slideKey] = true;
    audioLoading = audioLoading;

    const reader = new FileReader();
    reader.onload = async (e) => {
      const dataUrl = e.target?.result as string;
      if (dataUrl) {
        audioPerSlide[slideKey] = dataUrl;
        audioPerSlide = audioPerSlide;
        manualAudioPerSlide[slideKey] = true;
        manualAudioPerSlide = manualAudioPerSlide;
        // Probe duration using Web Audio API
        const dur = await getAudioDuration(dataUrl);
        if (dur > 0) {
          audioDurationPerSlide[slideKey] = dur;
          audioDurationPerSlide = audioDurationPerSlide;
        }
      }
      audioLoading[slideKey] = false;
      audioLoading = audioLoading;
    };
    reader.readAsDataURL(file);
    // Reset input so same file can be re-selected
    input.value = '';
  }

  function nextStep() {
    const slides = [
      {
        image_url: slide1ImageUrl || '',
        video_url: '',
        text: aiData.slide_1_text,
        duration: audioDurationPerSlide.slide1 > 0 ? audioDurationPerSlide.slide1 : 4,
        audio_base64: extractBase64(audioPerSlide.slide1),
      },
      {
        image_url: '',
        video_url: localVideoSlide2 || getVideoUrl(selectedVideos.slide2) || (pexelsResults[0] ? getVideoUrl(pexelsResults[0]) : ''),
        text: aiData.slide_2_text,
        duration: audioDurationPerSlide.slide2 > 0 ? audioDurationPerSlide.slide2 : 6,
        audio_base64: extractBase64(audioPerSlide.slide2),
      },
      {
        image_url: '',
        video_url: localVideoSlide3 || getVideoUrl(selectedVideos.slide3) || (pexelsResults[1] ? getVideoUrl(pexelsResults[1]) : ''),
        text: aiData.slide_3_text,
        duration: audioDurationPerSlide.slide3 > 0 ? audioDurationPerSlide.slide3 : 6,
        audio_base64: extractBase64(audioPerSlide.slide3),
      }
    ];
    dispatch('next', { 
      slides,
      audioPreview: {
        slide1: audioPerSlide.slide1,
        slide2: audioPerSlide.slide2,
        slide3: audioPerSlide.slide3,
      },
      backsoundUrl: BACKSOUND_LOCAL_PATH,
      backsoundVolume: backsoundVolume,
    });
  }

  function formatDuration(sec: number): string {
    if (!sec) return '—';
    const m = Math.floor(sec / 60);
    const s = sec % 60;
    return `${m}:${s.toString().padStart(2, '0')}`;
  }


  function prevStep() {
    dispatch('prev');
  }

  const slideConfig = [
    { key: 'slide1', num: 1, label: 'Slide 1 — Konteks', textKey: 'slide_1_text', color: 'emerald' },
    { key: 'slide2', num: 2, label: 'Slide 2 — Dampak', textKey: 'slide_2_text', color: 'indigo' },
    { key: 'slide3', num: 3, label: 'Slide 3 — Penutup', textKey: 'slide_3_text', color: 'pink' },
  ];
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl backdrop-blur-sm">
  <h2 class="text-xl font-bold mb-6 text-zinc-100 uppercase tracking-widest border-b border-zinc-800 pb-3">
    Step 3: Media Processing
  </h2>

  <!-- ═══ SLIDE TEXT PREVIEW ═══ -->
  <div class="mb-6 p-4 bg-zinc-950 border border-zinc-800 rounded-xl">
    <h3 class="text-xs font-bold text-zinc-400 uppercase tracking-wider mb-3">📝 Teks Slide dari Step 2</h3>
    <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
      {#each slideConfig as sc}
        <div class="p-3 bg-zinc-900/80 rounded-lg border border-zinc-700/50">
          <p class="text-[10px] font-bold text-{sc.color}-400 uppercase tracking-wider mb-1.5">{sc.label}</p>
          <p class="text-sm text-zinc-300 leading-relaxed">{aiData?.[sc.textKey] || '—'}</p>
        </div>
      {/each}
    </div>
  </div>

  <!-- ═══ SLIDE 1: NEWS IMAGE (HD) ═══ -->
  <div class="mb-6 p-4 bg-zinc-950 border border-emerald-500/20 rounded-xl">
    <h3 class="text-sm font-bold text-emerald-400 mb-3 flex items-center gap-2">
      📷 Slide 1 — Gambar Berita (HD)
    </h3>

    {#if newsImageUrl}
      <!-- Has news image from article -->
      <div class="flex gap-4 items-start">
        <div class="w-36 flex-shrink-0 aspect-[9/16] bg-zinc-900 rounded-lg overflow-hidden border border-zinc-700">
          <img src={newsImageUrl} alt="news visual HD" class="w-full h-full object-cover" />
        </div>
        <div class="flex-1 space-y-3">
          <div class="p-3 bg-zinc-900 rounded-lg border border-zinc-800">
            <p class="text-[10px] font-bold text-zinc-500 uppercase mb-1">Teks Slide 1:</p>
            <p class="text-sm text-zinc-300">{aiData?.slide_1_text || '—'}</p>
          </div>
          <p class="text-[10px] text-emerald-400/80 flex items-center gap-1.5">
            <svg class="w-3.5 h-3.5" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M16.704 4.153a.75.75 0 0 1 .143 1.052l-8 10.5a.75.75 0 0 1-1.127.075l-4.5-4.5a.75.75 0 0 1 1.06-1.06l3.894 3.893 7.48-9.817a.75.75 0 0 1 1.05-.143Z" clip-rule="evenodd" /></svg>
            Gambar berita dari sumber asli akan digunakan sebagai background Slide 1.
          </p>
        </div>
      </div>
    {:else}
      <!-- No news image — show Pexels photo search -->
      <div class="p-3 bg-amber-500/5 border border-amber-500/20 rounded-lg mb-4">
        <p class="text-xs text-amber-400 flex items-center gap-2">
          <svg class="w-4 h-4 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M8.485 2.495c.673-1.167 2.357-1.167 3.03 0l6.28 10.875c.673 1.167-.17 2.625-1.516 2.625H3.72c-1.347 0-2.189-1.458-1.515-2.625L8.485 2.495ZM10 5a.75.75 0 0 1 .75.75v3.5a.75.75 0 0 1-1.5 0v-3.5A.75.75 0 0 1 10 5Zm0 9a1 1 0 1 0 0-2 1 1 0 0 0 0 2Z" clip-rule="evenodd" /></svg>
          Berita tidak memiliki gambar. Pilih gambar dari Pexels atau lanjutkan tanpa gambar.
        </p>
      </div>
      
      <div class="flex gap-2 mb-4">
        <input 
          type="text" 
          bind:value={slide1SearchQuery} 
          placeholder="Cari gambar Pexels untuk Slide 1..."
          class="flex-1 bg-zinc-900 border border-zinc-800 px-3 py-2 rounded-lg text-white text-sm outline-none focus:border-emerald-500 transition-colors"
        />
        <button 
          on:click={searchSlide1Photos}
          disabled={loadingPhotos}
          class="bg-emerald-600 hover:bg-emerald-500 text-white font-bold py-2 px-4 rounded-lg transition-all disabled:opacity-50 text-sm whitespace-nowrap">
          {loadingPhotos ? '⏳' : '🔍 Cari Foto'}
        </button>
      </div>

      {#if pexelsPhotoResults.length > 0}
        <div class="grid grid-cols-3 md:grid-cols-6 gap-2 mb-3">
          {#each pexelsPhotoResults as photo}
            <!-- svelte-ignore a11y-click-events-have-key-events -->
            <!-- svelte-ignore a11y-no-static-element-interactions -->
            <div 
              class="aspect-[9/16] bg-zinc-900 rounded-lg overflow-hidden relative border-2 cursor-pointer transition-all {selectedSlide1Photo?.id === photo.id ? 'border-emerald-500 shadow-lg shadow-emerald-500/20' : 'border-zinc-800 hover:border-zinc-600'}"
              on:click={() => selectSlide1Photo(photo)}>
              <img src={photo.src.medium} alt="pexels" class="w-full h-full object-cover" />
              {#if selectedSlide1Photo?.id === photo.id}
                <div class="absolute top-1 left-1 bg-emerald-500 text-[8px] px-1.5 py-0.5 rounded font-bold">✓ Slide 1</div>
              {/if}
              <div class="absolute bottom-0 left-0 right-0 bg-gradient-to-t from-black/70 to-transparent p-1.5">
                <p class="text-[7px] text-white/70 truncate">{photo.photographer}</p>
              </div>
            </div>
          {/each}
        </div>
        {#if selectedSlide1Photo}
          <p class="text-[10px] text-emerald-400 flex items-center gap-1.5">
            <svg class="w-3 h-3" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M16.704 4.153a.75.75 0 0 1 .143 1.052l-8 10.5a.75.75 0 0 1-1.127.075l-4.5-4.5a.75.75 0 0 1 1.06-1.06l3.894 3.893 7.48-9.817a.75.75 0 0 1 1.05-.143Z" clip-rule="evenodd" /></svg>
            Foto Pexels terpilih untuk Slide 1
          </p>
        {/if}
      {:else if !loadingPhotos}
        <p class="text-[10px] text-zinc-600">Klik "Cari Foto" untuk mencari gambar dari Pexels</p>
      {/if}

      {#if slide1ImageUrl}
        <div class="mt-3 flex gap-4 items-start">
          <div class="w-28 flex-shrink-0 aspect-[9/16] bg-zinc-900 rounded-lg overflow-hidden border border-emerald-500/30">
            <img src={slide1ImageUrl} alt="slide 1 preview" class="w-full h-full object-cover" />
          </div>
          <div class="flex-1">
            <div class="p-3 bg-zinc-900 rounded-lg border border-zinc-800">
              <p class="text-[10px] font-bold text-zinc-500 uppercase mb-1">Teks Slide 1:</p>
              <p class="text-sm text-zinc-300">{aiData?.slide_1_text || '—'}</p>
            </div>
          </div>
        </div>
      {/if}
    {/if}
  </div>

  <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
    <!-- ═══ AUDIO PER SLIDE ═══ -->
    <div class="p-5 border border-zinc-800 rounded-xl bg-zinc-950/50">
      <h3 class="text-sm font-bold text-indigo-400 mb-4 flex items-center gap-2">
        🎤 Audio Generation (TTS) — Per Slide
      </h3>
      
      <!-- TTS Provider & Voice Config -->
      <div class="space-y-3 text-sm mb-4">

        <!-- Gemini voice selector -->
        <div class="flex flex-col gap-1.5">
          <label class="text-zinc-500 font-bold text-xs uppercase" for="voice">🎤 Suara Utama (Gemini)</label>
          <select id="voice" bind:value={voiceName} class="bg-zinc-900 border border-zinc-800 p-2 rounded-lg text-white outline-none focus:border-indigo-500 transition-colors">
            {#each geminiVoices as v}
              <option value={v.value}>{v.value} — {v.label}</option>
            {/each}
          </select>
        </div>

        <!-- Fallback providers status -->
        <div class="p-3 bg-zinc-900/80 border border-zinc-800 rounded-lg">
          <p class="text-[10px] font-bold text-zinc-500 uppercase mb-2">🔄 Fallback Otomatis</p>
          <div class="space-y-1.5">

            <!-- Mistral -->
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <div class="w-1.5 h-1.5 rounded-full {ttsConfig.mistral_voice_id ? 'bg-violet-400' : 'bg-zinc-600'}"></div>
                <span class="text-[11px] text-zinc-400">Mistral Voxtral</span>
              </div>
              {#if ttsConfig.mistral_voice_id}
                <span class="text-[10px] text-violet-400 bg-violet-500/10 px-2 py-0.5 rounded-full">Aktif</span>
              {:else}
                <span class="text-[10px] text-zinc-600 italic">Belum dikonfigurasi</span>
              {/if}
            </div>

            <!-- Edge TTS -->
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <div class="w-1.5 h-1.5 rounded-full bg-sky-400"></div>
                <span class="text-[11px] text-zinc-400">Edge TTS (Microsoft)</span>
              </div>
              <span class="text-[10px] text-sky-400 bg-sky-500/10 px-2 py-0.5 rounded-full">
                {ttsConfig.edge_tts_voice || 'id-ID-ArdiNeural'}
              </span>
            </div>

          </div>
          <a href="#" on:click|preventDefault class="text-[10px] text-indigo-400 hover:underline mt-2 block">
            Ubah di tab ⚙️ Pengaturan
          </a>
        </div>

        <!-- Speed slider -->
        <div class="flex flex-col gap-1.5">
          <label class="text-zinc-500 font-bold text-xs uppercase" for="speed">Kecepatan: {speed}x</label>
          <input type="range" id="speed" min="0.8" max="1.5" step="0.1" bind:value={speed} class="accent-indigo-500">
        </div>
      </div>

      <!-- Generate All Button -->
      <button 
        on:click={generateAllAudio}
        disabled={audioLoading.slide1 || audioLoading.slide2 || audioLoading.slide3}
        class="w-full mb-4 bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-500 hover:to-purple-500 text-white font-bold py-2.5 rounded-lg transition-all disabled:opacity-50 text-sm">
        {#if audioLoading.slide1 || audioLoading.slide2 || audioLoading.slide3}
          ⏳ Generating...
        {:else if allAudioReady}
          ✅ Semua Audio Sudah Di-generate
        {:else}
          🎙️ Generate Semua Audio Sekaligus
        {/if}
      </button>

      <!-- Per-slide audio controls -->
      <div class="space-y-3">
        {#each slideConfig as sc}
          <div class="p-3 rounded-lg border {audioPerSlide[sc.key] ? 'border-emerald-500/30 bg-emerald-950/10' : 'border-zinc-800 bg-zinc-900/50'}">
            <div class="flex items-center justify-between mb-2">
              <div class="flex items-center gap-2">
                <span class="text-xs font-bold text-zinc-400">{sc.label}</span>
                {#if manualAudioPerSlide[sc.key]}
                  <span class="text-[8px] bg-sky-500/20 text-sky-400 px-1.5 py-0.5 rounded-full font-bold">📁 Manual</span>
                {/if}
                {#if audioDurationPerSlide[sc.key] > 0}
                  <span class="text-[8px] text-zinc-500">{audioDurationPerSlide[sc.key].toFixed(1)}s</span>
                {/if}
              </div>
              <div class="flex items-center gap-1.5">
                <!-- Manual upload button -->
                <label
                  class="cursor-pointer text-[10px] bg-zinc-700 hover:bg-zinc-600 text-zinc-300 font-bold py-1 px-2.5 rounded-md transition-all flex items-center gap-1"
                  title="Upload audio manual (WAV/MP3)">
                  📁
                  <!-- svelte-ignore a11y-no-interactive-element-to-noninteractive-role -->
                  <input
                    type="file"
                    accept="audio/*"
                    class="hidden"
                    on:change={(e) => uploadManualAudio(sc.key, e)}
                  />
                </label>
                <!-- TTS generate button -->
                <button 
                  on:click={() => {
                    const SUBSCRIBE_CTA = 'Jangan lupa subscribe, like, dan share video ini ya!';
                    const text = sc.key === 'slide3'
                      ? aiData[sc.textKey] + ' ' + SUBSCRIBE_CTA
                      : aiData[sc.textKey];
                    generateSlideAudio(sc.key, text);
                  }}
                  disabled={audioLoading[sc.key]}
                  class="text-[10px] bg-indigo-600 hover:bg-indigo-500 text-white font-bold py-1 px-3 rounded-md transition-all disabled:opacity-50 flex items-center gap-1">
                  {#if audioLoading[sc.key]}
                    <span class="animate-pulse">⏳ Generating...</span>
                  {:else if audioPerSlide[sc.key]}
                    🔄 Regenerate
                  {:else}
                    🎙️ Generate
                  {/if}
                </button>
              </div>
            </div>
            <p class="text-[10px] text-zinc-500 mb-2 line-clamp-2">{aiData?.[sc.textKey] || '—'}</p>
            {#if sc.key === 'slide3'}
              <p class="text-[9px] text-amber-400/70 mb-2 flex items-center gap-1">
                <span>🔔</span> Otomatis ditambah: <span class="italic">"Jangan lupa subscribe, like, dan share video ini ya!"</span>
              </p>
            {/if}
            {#if audioPerSlide[sc.key]}
              <!-- svelte-ignore a11y-media-has-caption -->
              <audio controls src={audioPerSlide[sc.key]} class="w-full h-8 outline-none"></audio>
            {/if}
          </div>
        {/each}
      </div>
    </div>

    <!-- ═══ VIDEO BACKGROUNDS (Slide 2 & 3 only) ═══ -->
    <div class="p-5 border border-zinc-800 rounded-xl bg-zinc-950/50">
      <h3 class="text-sm font-bold text-pink-400 mb-4 flex items-center gap-2">
        🎞️ Video Background — Slide 2 & 3 (Pexels)
      </h3>
      <p class="text-[10px] text-zinc-500 mb-3">Video akan dipotong sesuai durasi audio masing-masing slide saat rendering.</p>

      <div class="flex gap-2 mb-4">
        <input 
          type="text" 
          bind:value={searchQuery} 
          placeholder="Keyword pencarian..."
          class="flex-1 bg-zinc-900 border border-zinc-800 px-3 py-2 rounded-lg text-white text-sm outline-none focus:border-pink-500"
        />
        <button 
          on:click={loadVideoBackgrounds}
          disabled={loadingVideos}
          class="bg-pink-600 hover:bg-pink-500 text-white font-bold py-2 px-4 rounded-lg transition-all disabled:opacity-50 text-sm whitespace-nowrap">
          {loadingVideos ? '⏳' : '🔍 Cari'}
        </button>
      </div>

      {#if pexelsResults.length > 0}
        <!-- SLIDE 2 Selection -->
        <div class="mb-4">
          <p class="text-[10px] font-bold text-zinc-500 uppercase mb-2">Pilih Video untuk Slide 2 ({pexelsResults.slice(0, 40).length} tersedia):</p>
          <div class="grid grid-cols-4 gap-2 max-h-80 overflow-y-auto p-1.5 bg-zinc-950/60 rounded-xl border border-zinc-850">
            {#each pexelsResults.slice(0, 40) as bg}
              <!-- svelte-ignore a11y-click-events-have-key-events -->
              <!-- svelte-ignore a11y-no-static-element-interactions -->
              <div 
                class="aspect-[9/16] bg-zinc-900 rounded-lg overflow-hidden relative border-2 cursor-pointer transition-all {selectedVideos.slide2 === bg && !localVideoSlide2 ? 'border-pink-500 shadow-lg shadow-pink-500/20' : 'border-zinc-800 hover:border-zinc-600'}"
                on:click={() => { selectVideoForSlide('slide2', bg); localVideoSlide2 = null; localVideoSlide2Name = ''; }}>
                <img src={bg.image} alt="bg" class="w-full h-full object-cover">
                <span class="absolute bottom-1 right-1 bg-black/70 text-[8px] px-1.5 py-0.5 rounded font-bold">{bg.duration}s</span>
                {#if selectedVideos.slide2 === bg && !localVideoSlide2}
                  <div class="absolute top-1 left-1 bg-pink-500 text-[8px] px-1.5 py-0.5 rounded font-bold">✓</div>
                {/if}
              </div>
            {/each}
          </div>

          <!-- Local upload for Slide 2 -->
          <div class="mt-3 p-3 bg-zinc-900/70 border border-dashed {localVideoSlide2 ? 'border-pink-500/60 bg-pink-500/5' : 'border-zinc-700'} rounded-lg">
            <p class="text-[10px] font-bold text-zinc-400 uppercase mb-2">📁 Atau Upload Video Lokal untuk Slide 2:</p>
            {#if localVideoSlide2}
              <div class="flex items-center gap-2 mb-2">
                <span class="text-[10px] text-pink-400 bg-pink-500/10 px-2 py-1 rounded font-bold">✓ Terpilih (Lokal)</span>
                <span class="text-[10px] text-zinc-400 truncate flex-1" title={localVideoSlide2Name}>{localVideoSlide2Name}</span>
                <button
                  class="text-[10px] text-red-400 hover:text-red-300 px-1.5 py-0.5 rounded border border-red-500/30 hover:border-red-400/50 transition-all"
                  on:click={() => { localVideoSlide2 = null; localVideoSlide2Name = ''; }}>
                  ✕ Hapus
                </button>
              </div>
            {/if}
            <label class="cursor-pointer flex items-center gap-2 w-fit">
              <span class="text-[10px] bg-pink-600 hover:bg-pink-500 text-white font-bold py-1.5 px-3 rounded-md transition-all flex items-center gap-1.5">
                {#if uploadingLocalVideo.slide2}
                  <span class="animate-pulse">⏳</span> Memuat...
                {:else}
                  📁 Pilih File Video
                {/if}
              </span>
              <span class="text-[10px] text-zinc-500">MP4, MOV, WebM, dll.</span>
              <!-- svelte-ignore a11y-no-interactive-element-to-noninteractive-role -->
              <input
                type="file"
                accept="video/*"
                class="hidden"
                on:change={(e) => uploadLocalVideo('slide2', e)}
              />
            </label>
          </div>
        </div>

        <!-- SLIDE 3 Selection -->
        <div>
          {#if pexelsResults.length > 0}
            {@const slide3Videos = pexelsResults.slice(40, 80).length > 0 ? pexelsResults.slice(40, 80) : pexelsResults.slice(0, 40)}
            <p class="text-[10px] font-bold text-zinc-500 uppercase mb-2">Pilih Video untuk Slide 3 ({slide3Videos.length} tersedia):</p>
            <div class="grid grid-cols-4 gap-2 max-h-80 overflow-y-auto p-1.5 bg-zinc-950/60 rounded-xl border border-zinc-850">
              {#each slide3Videos as bg}
                <!-- svelte-ignore a11y-click-events-have-key-events -->
                <!-- svelte-ignore a11y-no-static-element-interactions -->
                <div 
                  class="aspect-[9/16] bg-zinc-900 rounded-lg overflow-hidden relative border-2 cursor-pointer transition-all {selectedVideos.slide3 === bg && !localVideoSlide3 ? 'border-pink-500 shadow-lg shadow-pink-500/20' : 'border-zinc-800 hover:border-zinc-600'}"
                  on:click={() => { selectVideoForSlide('slide3', bg); localVideoSlide3 = null; localVideoSlide3Name = ''; }}>
                  <img src={bg.image} alt="bg" class="w-full h-full object-cover">
                  <span class="absolute bottom-1 right-1 bg-black/70 text-[8px] px-1.5 py-0.5 rounded font-bold">{bg.duration}s</span>
                  {#if selectedVideos.slide3 === bg && !localVideoSlide3}
                    <div class="absolute top-1 left-1 bg-pink-500 text-[8px] px-1.5 py-0.5 rounded font-bold">✓</div>
                  {/if}
                </div>
              {/each}
            </div>
          {/if}

          <!-- Local upload for Slide 3 -->
          <div class="mt-3 p-3 bg-zinc-900/70 border border-dashed {localVideoSlide3 ? 'border-pink-500/60 bg-pink-500/5' : 'border-zinc-700'} rounded-lg">
            <p class="text-[10px] font-bold text-zinc-400 uppercase mb-2">📁 Atau Upload Video Lokal untuk Slide 3:</p>
            {#if localVideoSlide3}
              <div class="flex items-center gap-2 mb-2">
                <span class="text-[10px] text-pink-400 bg-pink-500/10 px-2 py-1 rounded font-bold">✓ Terpilih (Lokal)</span>
                <span class="text-[10px] text-zinc-400 truncate flex-1" title={localVideoSlide3Name}>{localVideoSlide3Name}</span>
                <button
                  class="text-[10px] text-red-400 hover:text-red-300 px-1.5 py-0.5 rounded border border-red-500/30 hover:border-red-400/50 transition-all"
                  on:click={() => { localVideoSlide3 = null; localVideoSlide3Name = ''; }}>
                  ✕ Hapus
                </button>
              </div>
            {/if}
            <label class="cursor-pointer flex items-center gap-2 w-fit">
              <span class="text-[10px] bg-pink-600 hover:bg-pink-500 text-white font-bold py-1.5 px-3 rounded-md transition-all flex items-center gap-1.5">
                {#if uploadingLocalVideo.slide3}
                  <span class="animate-pulse">⏳</span> Memuat...
                {:else}
                  📁 Pilih File Video
                {/if}
              </span>
              <span class="text-[10px] text-zinc-500">MP4, MOV, WebM, dll.</span>
              <!-- svelte-ignore a11y-no-interactive-element-to-noninteractive-role -->
              <input
                type="file"
                accept="video/*"
                class="hidden"
                on:change={(e) => uploadLocalVideo('slide3', e)}
              />
            </label>
          </div>
        </div>
      {/if}
    </div>
  </div>

  <!-- ═══ BACKSOUND (Otomatis — File Lokal) ═══ -->
  <div class="mt-6 p-5 bg-zinc-950 border border-violet-500/20 rounded-xl">
    <h3 class="text-sm font-bold text-violet-400 mb-1 flex items-center gap-2">
      🎵 Backsound
      <span class="text-[10px] bg-violet-500/20 text-violet-300 px-2 py-0.5 rounded-full font-bold">✓ Otomatis</span>
    </h3>
    <p class="text-[10px] text-zinc-500 mb-4">Musik latar akan di-mix ke video final dengan volume <strong class="text-violet-400">{Math.round(backsoundVolume * 100)}%</strong> agar tidak menutupi TTS.</p>

    <!-- Fixed local path info -->
    <div class="flex items-center gap-3 p-3 bg-violet-500/5 border border-violet-500/30 rounded-lg mb-4">
      <span class="text-xl flex-shrink-0">🎵</span>
      <div class="flex-1 min-w-0">
        <p class="text-xs font-bold text-violet-300 mb-0.5">File Backsound Lokal</p>
        <p class="text-[10px] text-zinc-400 font-mono truncate" title={BACKSOUND_LOCAL_PATH}>{BACKSOUND_LOCAL_PATH}</p>
      </div>
      <span class="text-[10px] text-emerald-400 bg-emerald-500/10 px-2 py-1 rounded-full font-bold flex-shrink-0">✓ Siap</span>
    </div>

    <!-- Volume slider -->
    <div class="flex items-center gap-3">
      <span class="text-xs text-zinc-500 w-16">Volume:</span>
      <input type="range" min="0.1" max="1.5" step="0.01" bind:value={backsoundVolume}
        class="flex-1 accent-violet-500" />
      <span class="text-xs text-violet-400 w-12 font-bold">{Math.round(backsoundVolume * 100)}%</span>
    </div>
  </div>

  <!-- ═══ STATUS CHECKLIST ═══ -->
  <div class="mt-6 p-4 bg-zinc-950 border border-zinc-800 rounded-xl">
    <h3 class="text-xs font-bold text-zinc-400 uppercase tracking-wider mb-3">📋 Status Kelengkapan</h3>
    <div class="grid grid-cols-1 md:grid-cols-3 gap-3 text-xs">
      <div class="flex items-center gap-2 p-2 rounded-lg {slide1HasMedia ? 'bg-emerald-500/5 border border-emerald-500/20' : 'bg-red-500/5 border border-red-500/20'}">
        <span>{slide1HasMedia ? '✅' : '❌'}</span>
        <span class="{slide1HasMedia ? 'text-emerald-400' : 'text-red-400'}">Slide 1: Gambar {slide1HasMedia ? 'siap' : 'belum ada'}</span>
      </div>
      <div class="flex items-center gap-2 p-2 rounded-lg {allAudioReady ? 'bg-emerald-500/5 border border-emerald-500/20' : 'bg-amber-500/5 border border-amber-500/20'}">
        <span>{allAudioReady ? '✅' : '⏳'}</span>
        <span class="{allAudioReady ? 'text-emerald-400' : 'text-amber-400'}">Audio: {allAudioReady ? 'semua siap' : 'belum lengkap'}</span>
      </div>
      <div class="flex items-center gap-2 p-2 rounded-lg {pexelsResults.length > 0 ? 'bg-emerald-500/5 border border-emerald-500/20' : 'bg-amber-500/5 border border-amber-500/20'}">
        <span>{pexelsResults.length > 0 ? '✅' : '⏳'}</span>
        <span class="{pexelsResults.length > 0 ? 'text-emerald-400' : 'text-amber-400'}">Video Bg: {pexelsResults.length > 0 ? `${pexelsResults.length} tersedia` : 'belum dicari'}</span>
      </div>
    </div>
  </div>

  <div class="flex justify-between pt-6 mt-6 border-t border-zinc-800">
    <button 
      on:click={prevStep}
      class="border border-zinc-700 hover:bg-zinc-800 text-zinc-300 font-bold py-2.5 px-6 rounded-xl transition-all">
      ← Kembali
    </button>
    <button 
      disabled={!canProceed}
      on:click={nextStep}
      class="bg-emerald-600 hover:bg-emerald-500 disabled:bg-zinc-800 disabled:text-zinc-500 text-white font-bold py-2.5 px-6 rounded-xl shadow-lg transition-all flex items-center gap-2">
      {#if !slide1HasMedia}
        ⚠️ Pilih Gambar Slide 1
      {:else if !allAudioReady}
        ⚠️ Generate Audio Dulu
      {:else if pexelsResults.length === 0}
        ⚠️ Cari Video Dulu
      {:else}
        Lanjut ke Step 4 →
      {/if}
    </button>
  </div>
</div>
