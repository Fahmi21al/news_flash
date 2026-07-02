<script lang="ts">
  import { onMount } from 'svelte';
  import { API_BASE } from '../lib/api';

  // ── State ──
  let config = {
    gemini_voice: 'Kore',
    mistral_voice_id: '',
    edge_tts_voice: 'id-ID-ArdiNeural',
  };

  let mistralVoices: any[] = [];
  let edgeTTSVoices: any[] = [];
  let loadingMistral = false;
  let saving = false;
  let saved = false;
  let errorMsg = '';

  const geminiVoices = [
    { value: 'Kore',   label: 'Kore — Pria tegas (default)' },
    { value: 'Puck',   label: 'Puck — Wanita ekspresif' },
    { value: 'Charon', label: 'Charon — Pria dalam' },
    { value: 'Aoede',  label: 'Aoede — Wanita halus' },
    { value: 'Fenrir', label: 'Fenrir — Pria berkarakter' },
    { value: 'Leda',   label: 'Leda — Wanita profesional' },
  ];

  // ── TTS Testing State ──
  let testText = 'Hari ini, pemerintah mengumumkan kebijakan baru yang berdampak besar bagi masyarakat luas. Mari kita simak perkembangannya.';
  let testResults: Record<string, { loading: boolean; audio: string | null; error: string | null }> = {
    gemini: { loading: false, audio: null, error: null },
    mistral: { loading: false, audio: null, error: null },
    'edge-tts': { loading: false, audio: null, error: null },
  };
  let testingAll = false;

  onMount(async () => {
    await loadConfig();
    await loadMistralVoices();
    await loadEdgeVoices();
  });

  async function loadConfig() {
    try {
      const res = await fetch(`${API_BASE}/tts/config`);
      const json = await res.json();
      config = { ...config, ...json };
    } catch (e) {
      console.error('Gagal load TTS config', e);
    }
  }

  async function loadMistralVoices() {
    loadingMistral = true;
    try {
      const res = await fetch(`${API_BASE}/tts/mistral-voices`);
      const json = await res.json();
      if (json.voices) mistralVoices = json.voices;
    } catch (e) {
      console.error('Gagal load Mistral voices', e);
    } finally {
      loadingMistral = false;
    }
  }

  async function loadEdgeVoices() {
    try {
      const res = await fetch(`${API_BASE}/tts/edge-voices`);
      const json = await res.json();
      if (json.voices) edgeTTSVoices = json.voices;
    } catch (e) {
      console.error('Gagal load Edge TTS voices', e);
    }
  }

  async function saveConfig() {
    saving = true;
    errorMsg = '';
    saved = false;
    try {
      const res = await fetch(`${API_BASE}/tts/config`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config),
      });
      if (!res.ok) {
        const j = await res.json();
        errorMsg = j.error || 'Gagal menyimpan';
        return;
      }
      const j = await res.json();
      config = j;
      saved = true;
      setTimeout(() => saved = false, 3000);
    } catch (e) {
      errorMsg = String(e);
    } finally {
      saving = false;
    }
  }

  function getMistralVoiceLabel(voice: any) {
    const tags = voice.tags?.join(', ') || '';
    const lang = voice.languages?.join(', ') || '';
    return `${voice.name} — ${voice.gender} (${lang})${tags ? ' · ' + tags : ''}`;
  }

  // ── TTS Testing ──
  async function testProvider(provider: string) {
    if (!testText.trim()) return;
    testResults[provider] = { loading: true, audio: null, error: null };
    testResults = testResults;

    try {
      const voiceToSend = provider === 'gemini' ? config.gemini_voice : config.edge_tts_voice;
      const res = await fetch(`${API_BASE}/tts/test-provider`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ text: testText, provider, voice: voiceToSend }),
      });
      const json = await res.json();

      if (!res.ok || json.error) {
        testResults[provider] = { loading: false, audio: null, error: json.error || 'Provider gagal' };
      } else {
        // Determine MIME type by provider
        const mimeType = provider === 'gemini' ? 'audio/wav' : 'audio/mpeg';
        testResults[provider] = { loading: false, audio: `data:${mimeType};base64,${json.audioBase64}`, error: null };
      }
    } catch (e: any) {
      testResults[provider] = { loading: false, audio: null, error: e.message || String(e) };
    }
    testResults = testResults;
  }

  async function testAllProviders() {
    testingAll = true;
    for (const p of ['gemini', 'mistral', 'edge-tts']) {
      await testProvider(p);
    }
    testingAll = false;
  }

  const providerTestConfig = [
    { key: 'gemini', label: 'Gemini TTS', color: 'indigo', icon: '🔵' },
    { key: 'mistral', label: 'Mistral Voxtral', color: 'violet', icon: '🟣' },
    { key: 'edge-tts', label: 'Edge TTS', color: 'sky', icon: '🔷' },
  ];
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl">
  <div class="flex items-center justify-between mb-6 pb-4 border-b border-zinc-800">
    <div>
      <h2 class="text-xl font-bold text-zinc-100 uppercase tracking-widest">⚙️ Pengaturan</h2>
      <p class="text-xs text-zinc-500 mt-1">Konfigurasi voice untuk setiap provider TTS</p>
    </div>
    <div class="flex items-center gap-3">
      {#if saved}
        <span class="text-xs font-bold text-emerald-400 flex items-center gap-1.5 animate-pulse">
          ✅ Tersimpan!
        </span>
      {/if}
      <button
        id="save-tts-settings"
        on:click={saveConfig}
        disabled={saving}
        class="bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-white font-bold py-2 px-5 rounded-xl transition-all text-sm"
      >
        {saving ? '⏳ Menyimpan...' : '💾 Simpan Pengaturan'}
      </button>
    </div>
  </div>

  {#if errorMsg}
    <div class="mb-4 p-3 bg-red-500/10 border border-red-500/30 rounded-xl text-red-400 text-sm">
      ❌ {errorMsg}
    </div>
  {/if}

  <!-- TTS Cascade Info -->
  <div class="mb-6 p-4 bg-zinc-950 border border-zinc-800 rounded-xl">
    <h3 class="text-xs font-bold text-zinc-400 uppercase tracking-wider mb-3">🔄 Urutan Cascade TTS (Otomatis)</h3>
    <div class="flex items-center gap-2 flex-wrap">
      {#each [
        { label: '1. Gemini', color: 'indigo' },
        { label: '→', color: 'zinc' },
        { label: '2. Mistral', color: 'violet' },
        { label: '→', color: 'zinc' },
        { label: '3. Edge TTS', color: 'sky' },
      ] as item}
        <span class="text-xs font-bold px-2.5 py-1 rounded-full
          {item.color === 'indigo' ? 'bg-indigo-500/15 text-indigo-300 border border-indigo-500/30' :
           item.color === 'violet' ? 'bg-violet-500/15 text-violet-300 border border-violet-500/30' :
           item.color === 'sky' ? 'bg-sky-500/15 text-sky-300 border border-sky-500/30' :
           'text-zinc-600'}">
          {item.label}
        </span>
      {/each}
    </div>
    <p class="text-[10px] text-zinc-600 mt-2">Jika provider pertama rate-limited atau gagal, sistem otomatis lanjut ke provider berikutnya.</p>
  </div>

  <div class="space-y-5">

    <!-- ── Gemini ── -->
    <div class="p-5 bg-zinc-950 border border-indigo-500/20 rounded-xl">
      <div class="flex items-center gap-2 mb-4">
        <div class="w-2 h-2 rounded-full bg-indigo-500"></div>
        <h3 class="text-sm font-bold text-indigo-400">Provider 1 — Gemini TTS</h3>
        <span class="ml-auto text-[10px] bg-indigo-500/10 text-indigo-400 border border-indigo-500/20 px-2 py-0.5 rounded-full">API Keys tersedia</span>
      </div>
      <div>
        <label class="text-xs font-bold text-zinc-500 uppercase block mb-2" for="gemini-voice">Pilihan Suara</label>
        <select
          id="gemini-voice"
          bind:value={config.gemini_voice}
          class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2.5 rounded-lg text-white text-sm outline-none focus:border-indigo-500 transition-colors"
        >
          {#each geminiVoices as v}
            <option value={v.value}>{v.label}</option>
          {/each}
        </select>
        <p class="text-[10px] text-zinc-600 mt-1.5">Voice ini digunakan sebagai default saat Generate Audio di Step 3.</p>
      </div>
    </div>

    <!-- ── Mistral ── -->
    <div class="p-5 bg-zinc-950 border border-violet-500/20 rounded-xl">
      <div class="flex items-center gap-2 mb-4">
        <div class="w-2 h-2 rounded-full bg-violet-500"></div>
        <h3 class="text-sm font-bold text-violet-400">Provider 2 — Mistral Voxtral TTS</h3>
        <span class="ml-auto text-[10px] bg-violet-500/10 text-violet-400 border border-violet-500/20 px-2 py-0.5 rounded-full">2 API Keys</span>
      </div>
      <div>
        <label class="text-xs font-bold text-zinc-500 uppercase block mb-2" for="mistral-voice">
          Pilihan Suara (Preset)
          {#if loadingMistral}
            <span class="text-violet-400 animate-pulse">— Memuat...</span>
          {/if}
        </label>

        {#if mistralVoices.length > 0}
          <select
            id="mistral-voice"
            bind:value={config.mistral_voice_id}
            class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2.5 rounded-lg text-white text-sm outline-none focus:border-violet-500 transition-colors"
          >
            <option value="">— Tidak digunakan (skip ke Edge TTS) —</option>
            {#each mistralVoices as v}
              <option value={v.id}>{getMistralVoiceLabel(v)}</option>
            {/each}
          </select>
        {:else if !loadingMistral}
          <div class="p-3 bg-amber-500/5 border border-amber-500/20 rounded-lg mb-2">
            <p class="text-xs text-amber-400">⚠️ Gagal memuat daftar voice. Pastikan MISTRAL_API_KEYS terkonfigurasi.</p>
          </div>
          <input
            type="text"
            bind:value={config.mistral_voice_id}
            placeholder="Masukkan Voice ID manual..."
            class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2.5 rounded-lg text-white text-sm outline-none focus:border-violet-500"
          />
        {:else}
          <div class="h-10 bg-zinc-900 rounded-lg animate-pulse border border-zinc-800"></div>
        {/if}

        <p class="text-[10px] text-zinc-600 mt-1.5">
          Kosongkan untuk melewati Mistral dan langsung ke Edge TTS.
          Mistral Voxtral mendukung cross-lingual — voice Inggris bisa membacakan teks Indonesia.
        </p>
      </div>
    </div>

    <!-- ── Edge TTS ── -->
    <div class="p-5 bg-zinc-950 border border-sky-500/20 rounded-xl">
      <div class="flex items-center gap-2 mb-4">
        <div class="w-2 h-2 rounded-full bg-sky-500"></div>
        <h3 class="text-sm font-bold text-sky-400">Provider 3 — Microsoft Edge TTS</h3>
        <span class="ml-auto text-[10px] bg-sky-500/10 text-sky-400 border border-sky-500/20 px-2 py-0.5 rounded-full">Gratis · No API Key</span>
      </div>
      <div>
        <label class="text-xs font-bold text-zinc-500 uppercase block mb-2" for="edge-tts-voice">Pilihan Suara</label>
        {#if edgeTTSVoices.length > 0}
          <select
            id="edge-tts-voice"
            bind:value={config.edge_tts_voice}
            class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2.5 rounded-lg text-white text-sm outline-none focus:border-sky-500 transition-colors"
          >
            {#each edgeTTSVoices as v}
              <option value={v.Name}>{v.Label}</option>
            {/each}
          </select>
        {:else}
          <input
            id="edge-tts-voice"
            type="text"
            bind:value={config.edge_tts_voice}
            placeholder="Contoh: id-ID-ArdiNeural"
            class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2.5 rounded-lg text-white text-sm font-mono outline-none focus:border-sky-500 transition-colors"
          />
        {/if}
        <div class="mt-2 p-2.5 bg-sky-500/5 border border-sky-500/15 rounded-lg">
          <p class="text-[10px] text-sky-400/80">
            ✅ Menggunakan Microsoft Edge TTS — tidak memerlukan API key, bebas biaya, mendukung Bahasa Indonesia secara native.
            Memerlukan Node.js terinstall di server.
          </p>
        </div>
      </div>
    </div>

  </div>

  <!-- ══════════════════════════════════════════ -->
  <!-- TTS TESTING SECTION -->
  <!-- ══════════════════════════════════════════ -->
  <div class="mt-8 p-5 bg-zinc-950 border border-zinc-700 rounded-xl">
    <div class="flex items-center justify-between mb-4">
      <div>
        <h3 class="text-sm font-bold text-zinc-200 flex items-center gap-2">
          🎙️ Test TTS Provider
        </h3>
        <p class="text-[10px] text-zinc-500 mt-0.5">Uji setiap provider secara langsung tanpa perlu generate video</p>
      </div>
      <button
        id="test-all-providers"
        on:click={testAllProviders}
        disabled={testingAll || !testText.trim()}
        class="text-xs font-bold bg-zinc-700 hover:bg-zinc-600 disabled:opacity-40 text-white px-4 py-2 rounded-lg transition-all flex items-center gap-2"
      >
        {#if testingAll}
          <span class="animate-spin">⏳</span> Testing Semua...
        {:else}
          🔊 Test Semua Provider
        {/if}
      </button>
    </div>

    <!-- Test text input -->
    <div class="mb-4">
      <label class="text-[10px] font-bold text-zinc-500 uppercase block mb-1.5" for="test-text-input">Teks Uji</label>
      <textarea
        id="test-text-input"
        bind:value={testText}
        rows="3"
        placeholder="Masukkan teks untuk diuji..."
        class="w-full bg-zinc-900 border border-zinc-800 px-3 py-2.5 rounded-lg text-white text-sm outline-none focus:border-zinc-600 transition-colors resize-none leading-relaxed"
      ></textarea>
    </div>

    <!-- Per-provider test cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
      {#each providerTestConfig as p}
        {@const result = testResults[p.key]}
        <div class="p-3.5 rounded-xl border {result.audio ? 'border-emerald-500/30 bg-emerald-950/10' : result.error ? 'border-red-500/20 bg-red-950/10' : 'border-zinc-800 bg-zinc-900/50'}">
          <div class="flex items-center justify-between mb-2.5">
            <span class="text-xs font-bold {p.color === 'indigo' ? 'text-indigo-400' : p.color === 'violet' ? 'text-violet-400' : 'text-sky-400'} flex items-center gap-1.5">
              {p.icon} {p.label}
            </span>
            {#if result.audio}
              <span class="text-[9px] bg-emerald-500/20 text-emerald-400 px-1.5 py-0.5 rounded-full font-bold">✓ OK</span>
            {:else if result.error}
              <span class="text-[9px] bg-red-500/20 text-red-400 px-1.5 py-0.5 rounded-full font-bold">✗ Gagal</span>
            {/if}
          </div>

          <button
            id="test-provider-{p.key}"
            on:click={() => testProvider(p.key)}
            disabled={result.loading || !testText.trim()}
            class="w-full mb-2.5 text-[11px] font-bold py-1.5 rounded-lg transition-all disabled:opacity-40
              {p.color === 'indigo' ? 'bg-indigo-600/80 hover:bg-indigo-500 text-white' :
               p.color === 'violet' ? 'bg-violet-600/80 hover:bg-violet-500 text-white' :
               'bg-sky-600/80 hover:bg-sky-500 text-white'}"
          >
            {#if result.loading}
              <span class="animate-pulse">⏳ Generating...</span>
            {:else if result.audio}
              🔄 Coba Lagi
            {:else}
              ▶ Test {p.label}
            {/if}
          </button>

          {#if result.error}
            <div class="p-2 bg-red-500/10 rounded-lg mb-2">
              <p class="text-[9px] text-red-400 leading-relaxed break-all">{result.error}</p>
            </div>
          {/if}

          {#if result.audio}
            <!-- svelte-ignore a11y-media-has-caption -->
            <audio controls src={result.audio} class="w-full h-8 outline-none"></audio>
          {/if}
        </div>
      {/each}
    </div>
  </div>

  <!-- Save button bottom -->
  <div class="pt-5 mt-5 border-t border-zinc-800 flex items-center justify-between">
    <p class="text-xs text-zinc-600">Pengaturan disimpan ke <code class="text-zinc-500">data/tts_config.json</code> dan langsung aktif tanpa restart.</p>
    <button
      on:click={saveConfig}
      disabled={saving}
      class="bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-white font-bold py-2.5 px-6 rounded-xl transition-all text-sm"
    >
      {saving ? '⏳ Menyimpan...' : '💾 Simpan'}
    </button>
  </div>
</div>
