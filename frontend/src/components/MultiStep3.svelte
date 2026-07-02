<script lang="ts">
  import { createEventDispatcher } from 'svelte';
  import { API_BASE } from '../lib/api';

  const dispatch = createEventDispatcher();

  export let articles: any[] = [];

  // ── Gaya narasi AI ──
  type NarasiStyle = 'flash' | 'formal';
  let narasiStyle: NarasiStyle = 'formal';

  const styleConfig = {
    flash: {
      endpoint: '/multi-news/generate-flash-text',
      label: '⚡ Flash Viral',
      desc: 'Kalimat provokatif, slang, emoji (20-30 kata)',
      color: 'rose',
      textLabel: '⚡ Teks Flash News',
      placeholder: 'AI akan generate kalimat flash viral...',
    },
    formal: {
      endpoint: '/multi-news/generate-news-narration',
      label: '📺 Narasi Formal',
      desc: 'Bahasa baku, informatif, gaya anchor TV (30-45 kata)',
      color: 'sky',
      textLabel: '📺 Narasi Berita',
      placeholder: 'AI akan generate narasi formal seperti anchor TV...',
    },
  };

  // Per-article processing state
  type ArticleState = {
    article: any;
    flashText: string;
    audioBase64: string;
    aiStatus: 'idle' | 'loading' | 'done' | 'error';
    ttsStatus: 'idle' | 'loading' | 'done' | 'error';
    aiError: string;
    ttsError: string;
  };

  let states: ArticleState[] = articles.map(art => ({
    article: art,
    flashText: '',
    audioBase64: '',
    aiStatus: 'idle',
    ttsStatus: 'idle',
    aiError: '',
    ttsError: '',
  }));

  // TTS settings
  let voiceName = 'id-ID-Wavenet-C';
  let speakingRate = 1.0;
  const voiceOptions = [
    { value: 'id-ID-Wavenet-C', label: '🎙️ Wanita (Wavenet C)' },
    { value: 'id-ID-Wavenet-B', label: '🎙️ Pria (Wavenet B)' },
    { value: 'id-ID-Wavenet-A', label: '🎙️ Pria (Wavenet A)' },
    { value: 'id-ID-Standard-C', label: '📢 Wanita (Standard C)' },
    { value: 'id-ID-Standard-A', label: '📢 Pria (Standard A)' },
  ];

  let processingAll = false;

  // ─── AI narasi generation ───

  async function generateNarasi(index: number) {
    const st = states[index];
    st.aiStatus = 'loading';
    st.aiError = '';
    states = states;

    const cfg = styleConfig[narasiStyle];

    try {
      const res = await fetch(`${API_BASE}${cfg.endpoint}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          title: st.article.title,
          content: st.article.content || st.article.title,
        }),
      });
      const json = await res.json();
      if (json.text) {
        st.flashText = json.text;
        st.aiStatus = 'done';
      } else {
        st.aiError = json.error || 'AI gagal menghasilkan narasi';
        st.aiStatus = 'error';
      }
    } catch (e) {
      st.aiError = e.message;
      st.aiStatus = 'error';
    }
    states = states;
  }

  // ─── TTS generation ───

  async function generateTTS(index: number) {
    const st = states[index];
    if (!st.flashText.trim()) return;
    st.ttsStatus = 'loading';
    st.ttsError = '';
    states = states;

    try {
      const res = await fetch(`${API_BASE}/generate-tts`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          text: st.flashText,
          voice_name: voiceName,
          speaking_rate: speakingRate,
        }),
      });
      const json = await res.json();
      if (json.audioBase64) {
        st.audioBase64 = json.audioBase64;
        st.ttsStatus = 'done';
      } else {
        st.ttsError = json.error || 'TTS gagal';
        st.ttsStatus = 'error';
      }
    } catch (e) {
      st.ttsError = e.message;
      st.ttsStatus = 'error';
    }
    states = states;
  }

  // ─── Process all sequentially ───

  async function processAll() {
    processingAll = true;
    for (let i = 0; i < states.length; i++) {
      if (states[i].aiStatus !== 'done') {
        await generateNarasi(i);
      }
      if (states[i].aiStatus === 'done' && states[i].ttsStatus !== 'done') {
        await generateTTS(i);
      }
    }
    processingAll = false;
  }

  // Reset AI status when style changes so user re-generates with new style
  function onStyleChange() {
    states = states.map(s => ({
      ...s,
      flashText: '',
      aiStatus: 'idle',
      aiError: '',
    }));
  }

  $: allDone = states.every(s => s.aiStatus === 'done');
  $: doneCount = states.filter(s => s.aiStatus === 'done').length;
  $: ttsDoneCount = states.filter(s => s.ttsStatus === 'done').length;

  function getAudioSrc(audioBase64: string): string {
    if (!audioBase64) return '';
    if (audioBase64.startsWith('data:')) return audioBase64;
    return `data:audio/wav;base64,${audioBase64}`;
  }

  function nextStep() {
    const processedArticles = states.map(s => ({
      article: s.article,
      flashText: s.flashText || s.article.title,
      audioBase64: s.audioBase64,
    }));
    dispatch('next', { processedArticles });
  }

  function prevStep() { dispatch('prev'); }

  const statusLabel = {
    idle: '—', loading: '⏳', done: '✅', error: '❌',
  };

  $: cfg = styleConfig[narasiStyle];
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl backdrop-blur-sm">
  <!-- Header -->
  <div class="border-b border-zinc-800 pb-4 mb-6">
    <div class="flex items-center gap-3 mb-1">
      <div class="w-8 h-8 bg-gradient-to-br from-violet-500 to-indigo-500 rounded-lg flex items-center justify-center text-sm shadow-lg shadow-violet-500/20">
        🤖
      </div>
      <h2 class="text-xl font-bold text-zinc-100 uppercase tracking-widest">Step 3 — AI Narasi & TTS</h2>
    </div>
    <p class="text-xs text-zinc-500 ml-11">Pilih gaya narasi, lalu AI membuat teks untuk setiap berita.</p>
  </div>

  <!-- ── Gaya Narasi Selector ── -->
  <div class="mb-6 p-4 bg-zinc-950 border border-zinc-800 rounded-xl">
    <p class="text-[10px] font-bold text-zinc-500 uppercase tracking-widest mb-3">🎭 Pilih Gaya Narasi AI</p>
    <div class="grid grid-cols-2 gap-3">

      <!-- Flash Viral -->
      <button
        on:click={() => { narasiStyle = 'flash'; onStyleChange(); }}
        class="relative text-left p-3.5 rounded-xl border-2 transition-all
          {narasiStyle === 'flash'
            ? 'border-rose-500 bg-rose-500/10 shadow-lg shadow-rose-500/10'
            : 'border-zinc-800 hover:border-zinc-700 hover:bg-zinc-900'}">
        <div class="flex items-center gap-2 mb-1.5">
          <span class="text-base">⚡</span>
          <span class="text-sm font-bold {narasiStyle === 'flash' ? 'text-rose-400' : 'text-zinc-300'}">Flash Viral</span>
          {#if narasiStyle === 'flash'}
            <span class="ml-auto text-[9px] font-bold bg-rose-500 text-white px-1.5 py-0.5 rounded-full">AKTIF</span>
          {/if}
        </div>
        <p class="text-[10px] text-zinc-500 leading-relaxed">Kalimat provokatif, bahasa gaul, emoji. Cocok untuk konten viral & shorts yang catchy.</p>
        <div class="mt-2 text-[9px] text-zinc-600 font-mono bg-zinc-900 rounded px-2 py-1 italic">
          "🔴 FLASH: Banjir 1,75 meter rendam ratusan rumah warga Jaktim, ribuan orang terpaksa mengungsi!"
        </div>
      </button>

      <!-- Narasi Formal -->
      <button
        on:click={() => { narasiStyle = 'formal'; onStyleChange(); }}
        class="relative text-left p-3.5 rounded-xl border-2 transition-all
          {narasiStyle === 'formal'
            ? 'border-sky-500 bg-sky-500/10 shadow-lg shadow-sky-500/10'
            : 'border-zinc-800 hover:border-zinc-700 hover:bg-zinc-900'}">
        <div class="flex items-center gap-2 mb-1.5">
          <span class="text-base">📺</span>
          <span class="text-sm font-bold {narasiStyle === 'formal' ? 'text-sky-400' : 'text-zinc-300'}">Narasi Formal</span>
          {#if narasiStyle === 'formal'}
            <span class="ml-auto text-[9px] font-bold bg-sky-500 text-white px-1.5 py-0.5 rounded-full">AKTIF</span>
          {/if}
        </div>
        <p class="text-[10px] text-zinc-500 leading-relaxed">Bahasa baku, informatif, gaya anchor TV. 5W+1H lengkap, netral dan kredibel.</p>
        <div class="mt-2 text-[9px] text-zinc-600 font-mono bg-zinc-900 rounded px-2 py-1 italic">
          "Terbaru, banjir setinggi 1,75 meter merendam kawasan Kampung Melayu, Jakarta Timur, memaksa ribuan warga mengungsi ke lokasi evakuasi yang disiapkan pemerintah daerah."
        </div>
      </button>
    </div>
  </div>

  <!-- Controls bar -->
  <div class="flex flex-col sm:flex-row gap-3 mb-6 p-4 bg-zinc-950 border border-zinc-800 rounded-xl">
    <!-- Voice + rate -->
    <div class="flex-1 grid grid-cols-2 gap-3">
      <div class="flex flex-col gap-1">
        <label class="text-[10px] font-bold text-zinc-500 uppercase" for="mn-voice">Suara TTS</label>
        <select id="mn-voice" bind:value={voiceName}
          class="bg-zinc-900 border border-zinc-700 px-2.5 py-2 rounded-lg text-white text-xs focus:outline-none focus:ring-1 focus:ring-violet-500">
          {#each voiceOptions as opt}
            <option value={opt.value}>{opt.label}</option>
          {/each}
        </select>
      </div>
      <div class="flex flex-col gap-1">
        <label class="text-[10px] font-bold text-zinc-500 uppercase" for="mn-rate">
          Kecepatan: <span class="{narasiStyle === 'formal' ? 'text-sky-400' : 'text-rose-400'}">{speakingRate}x</span>
        </label>
        <input id="mn-rate" type="range" min="0.8" max="1.4" step="0.05" bind:value={speakingRate}
          class="{narasiStyle === 'formal' ? 'accent-sky-500' : 'accent-rose-500'}" />
      </div>
    </div>

    <!-- Process all -->
    <div class="flex flex-col gap-1 justify-end">
      <button on:click={processAll} disabled={processingAll}
        class="disabled:opacity-50 text-white font-bold py-2.5 px-5 rounded-xl transition-all flex items-center gap-2 text-sm whitespace-nowrap shadow-lg
          {narasiStyle === 'formal'
            ? 'bg-gradient-to-r from-sky-600 to-blue-600 hover:from-sky-500 hover:to-blue-500 shadow-sky-500/20'
            : 'bg-gradient-to-r from-rose-600 to-orange-600 hover:from-rose-500 hover:to-orange-500 shadow-rose-500/20'}">
        {#if processingAll}
          <span class="animate-spin">⏳</span> Memproses...
        {:else}
          🚀 Proses Semua ({articles.length})
        {/if}
      </button>
      <p class="text-[10px] text-zinc-600 text-center">
        AI: {doneCount}/{articles.length} • TTS: {ttsDoneCount}/{articles.length}
      </p>
    </div>
  </div>

  <!-- Progress bar -->
  <div class="mb-6">
    <div class="flex items-center justify-between mb-1">
      <span class="text-xs text-zinc-500">Progress keseluruhan</span>
      <span class="text-xs font-bold {narasiStyle === 'formal' ? 'text-sky-400' : 'text-rose-400'}">
        {doneCount + ttsDoneCount}/{articles.length * 2}
      </span>
    </div>
    <div class="h-1.5 bg-zinc-800 rounded-full overflow-hidden">
      <div class="h-full rounded-full transition-all duration-500
          {narasiStyle === 'formal' ? 'bg-gradient-to-r from-sky-500 to-blue-500' : 'bg-gradient-to-r from-rose-500 to-orange-500'}"
        style="width: {((doneCount + ttsDoneCount) / (articles.length * 2)) * 100}%"></div>
    </div>
  </div>

  <!-- Per-article cards -->
  <div class="space-y-4 mb-6">
    {#each states as st, i}
      <div class="border border-zinc-800 rounded-xl overflow-hidden bg-zinc-950
        {st.aiStatus === 'done' && st.ttsStatus === 'done'
          ? (narasiStyle === 'formal' ? 'border-sky-500/40' : 'border-rose-500/40')
          : ''}
        transition-all">

        <!-- Article header -->
        <div class="flex items-start gap-3 p-4 bg-zinc-900/40">
          <div class="w-7 h-7 rounded-lg flex items-center justify-center text-white font-bold text-xs flex-shrink-0 mt-0.5
            {narasiStyle === 'formal' ? 'bg-gradient-to-br from-sky-600 to-blue-600' : 'bg-gradient-to-br from-rose-600 to-orange-600'}">
            {i + 1}
          </div>
          {#if st.article.image_url}
            <img src={st.article.image_url} alt="" class="w-12 h-12 rounded-lg object-cover flex-shrink-0 border border-zinc-700" />
          {/if}
          <div class="flex-1 min-w-0">
            <p class="text-sm font-bold text-zinc-200 line-clamp-1">{st.article.title}</p>
            <p class="text-[10px] text-zinc-500 mt-0.5">{st.article.source_name} · {st.article.category}</p>
          </div>
          <div class="flex items-center gap-2 flex-shrink-0">
            <span class="text-[10px] font-bold px-2 py-0.5 rounded-full
              {st.aiStatus === 'done'
                ? (narasiStyle === 'formal' ? 'bg-sky-500/20 text-sky-400' : 'bg-rose-500/20 text-rose-400')
                : st.aiStatus === 'loading' ? 'bg-amber-500/20 text-amber-400 animate-pulse'
                : st.aiStatus === 'error' ? 'bg-red-500/20 text-red-400'
                : 'bg-zinc-800 text-zinc-500'}">
              AI: {statusLabel[st.aiStatus]}
            </span>
            <span class="text-[10px] font-bold px-2 py-0.5 rounded-full
              {st.ttsStatus === 'done' ? 'bg-emerald-500/20 text-emerald-400' : st.ttsStatus === 'loading' ? 'bg-amber-500/20 text-amber-400 animate-pulse' : st.ttsStatus === 'error' ? 'bg-red-500/20 text-red-400' : 'bg-zinc-800 text-zinc-500'}">
              TTS: {statusLabel[st.ttsStatus]}
            </span>
          </div>
        </div>

        <!-- Narasi text area -->
        <div class="p-4 border-t border-zinc-800">
          <div class="flex items-center justify-between mb-2">
            <label class="text-[10px] font-bold uppercase tracking-wider
              {narasiStyle === 'formal' ? 'text-sky-400' : 'text-rose-400'}">
              {cfg.textLabel}:
            </label>
            <button on:click={() => generateNarasi(i)} disabled={st.aiStatus === 'loading'}
              class="text-[10px] px-2.5 py-1 rounded-lg font-bold transition-all disabled:opacity-50 flex items-center gap-1
                {narasiStyle === 'formal'
                  ? 'bg-sky-600/20 hover:bg-sky-600/40 text-sky-400'
                  : 'bg-rose-600/20 hover:bg-rose-600/40 text-rose-400'}">
              {st.aiStatus === 'loading' ? '⏳ AI...' : '🤖 Generate'}
            </button>
          </div>
          {#if st.aiError}
            <p class="text-[10px] text-red-400 mb-2">❌ {st.aiError}</p>
          {/if}
          <textarea
            bind:value={st.flashText}
            rows="2"
            placeholder={cfg.placeholder}
            class="w-full bg-zinc-900 border px-3 py-2 rounded-lg text-zinc-200 text-sm resize-none focus:outline-none focus:ring-1 placeholder-zinc-600
              {narasiStyle === 'formal'
                ? 'border-zinc-700 focus:ring-sky-500'
                : 'border-zinc-700 focus:ring-rose-500'}"
          ></textarea>
          {#if st.flashText && narasiStyle === 'formal'}
            <p class="text-[10px] text-zinc-600 mt-1">
              📏 {st.flashText.split(' ').length} kata · ~{Math.ceil(st.flashText.split(' ').length / 2.5)}s bacaan
            </p>
          {/if}

          <!-- TTS section -->
          <div class="mt-3 flex items-center gap-3">
            <button on:click={() => generateTTS(i)}
              disabled={st.ttsStatus === 'loading' || !st.flashText.trim()}
              class="text-[10px] px-3 py-1.5 rounded-lg bg-emerald-600/20 hover:bg-emerald-600/40 text-emerald-400 font-bold transition-all disabled:opacity-50 flex items-center gap-1">
              {st.ttsStatus === 'loading' ? '⏳ TTS...' : '🎙️ Generate TTS'}
            </button>
            {#if st.ttsError}
              <span class="text-[10px] text-red-400">❌ {st.ttsError}</span>
            {/if}
            {#if st.ttsStatus === 'done' && st.audioBase64}
              <div class="flex-1">
                <!-- svelte-ignore a11y-media-has-caption -->
                <audio controls src={getAudioSrc(st.audioBase64)} class="w-full h-7 outline-none"></audio>
              </div>
            {:else if st.ttsStatus === 'idle' && st.audioBase64 === ''}
              <span class="text-[10px] text-zinc-600 italic">TTS belum di-generate (opsional)</span>
            {/if}
          </div>
        </div>
      </div>
    {/each}
  </div>

  <!-- Navigation -->
  <div class="flex justify-between pt-4 border-t border-zinc-800">
    <button on:click={prevStep}
      class="border border-zinc-700 hover:bg-zinc-800 text-zinc-300 font-bold py-2.5 px-6 rounded-xl transition-all text-sm">
      ← Kembali
    </button>
    <button on:click={nextStep} disabled={!allDone}
      class="text-white font-bold py-2.5 px-8 rounded-xl shadow-lg transition-all text-sm
        {narasiStyle === 'formal'
          ? 'bg-gradient-to-r from-sky-600 to-blue-600 hover:from-sky-500 hover:to-blue-500 shadow-sky-500/20 disabled:from-zinc-800 disabled:to-zinc-800 disabled:text-zinc-500'
          : 'bg-gradient-to-r from-rose-600 to-orange-600 hover:from-rose-500 hover:to-orange-500 shadow-rose-500/20 disabled:from-zinc-800 disabled:to-zinc-800 disabled:text-zinc-500'}">
      {allDone ? 'Lanjut ke Render →' : `AI: ${doneCount}/${articles.length} selesai`}
    </button>
  </div>
</div>
