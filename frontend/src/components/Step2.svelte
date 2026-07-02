<script lang="ts">
  import { createEventDispatcher } from 'svelte';
  import { API_BASE } from '../lib/api';
  
  const dispatch = createEventDispatcher();
  
  export let article = null;
  
  let loading = false;
  let scriptData = null;
  let regenerating = { 1: false, 2: false, 3: false };
  let newsImageUrl = '';

  // ── Gaya pembahasan (style selector) ──
  type ScriptStyle = 'informal' | 'formal';
  let scriptStyle: ScriptStyle = 'informal';

  const styleConfig = {
    informal: {
      label: '⚡ Informal / Viral',
      badge: 'VIRAL',
      badgeColor: 'bg-rose-500',
      borderActive: 'border-rose-500 bg-rose-500/10 shadow-rose-500/10',
      titleColor: 'text-rose-400',
      desc: 'Bahasa gaul, provokatif, hook yang bikin stop-scroll. Cocok untuk konten viral & shorts.',
      example: '"🚨 BARU SAJA: Gunung meletus—tapi yang bikin kaget itu bukan laharnya…"',
      buttonColor: 'bg-indigo-600 hover:bg-indigo-500',
      accentColor: 'indigo',
    },
    formal: {
      label: '📺 Formal / Berita TV',
      badge: 'FORMAL',
      badgeColor: 'bg-sky-500',
      borderActive: 'border-sky-500 bg-sky-500/10 shadow-sky-500/10',
      titleColor: 'text-sky-400',
      desc: 'Bahasa baku, informatif, gaya anchor TV profesional. 5W+1H yang netral dan kredibel.',
      example: '"Terbaru, Gunung Lewotobi Laki-Laki kembali erupsi dan melontarkan abu vulkanik setinggi 1,8 kilometer."',
      buttonColor: 'bg-sky-600 hover:bg-sky-500',
      accentColor: 'sky',
    },
  };

  $: cfg = styleConfig[scriptStyle];

  $: if (article && article.image_url) {
    newsImageUrl = article.image_url;
  }
  
  async function generateScript() {
    if (!article || !article.content) return;
    
    loading = true;
    // Reset previous result when generating new one
    scriptData = null;
    try {
      const res = await fetch(`${API_BASE}/generate-script`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ content: article.content, style: scriptStyle })
      });
      
      const json = await res.json();
      if (json.data) {
        scriptData = json.data;
      } else {
        alert('Gagal generate: ' + (json.error || 'Unknown error'));
      }
    } catch (e) {
      console.error(e);
      alert('Koneksi ke backend gagal');
    } finally {
      loading = false;
    }
  }

  async function regenerateSlide(slideNum) {
    regenerating[slideNum] = true;
    const types = { 1: 'konteks', 2: 'dampak', 3: 'penutup' };
    try {
      const res = await fetch(`${API_BASE}/regenerate-slide`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          content: article.content,
          slide_num: slideNum,
          slide_type: types[slideNum]
        })
      });
      const json = await res.json();
      if (json.text) {
        if (slideNum === 1) scriptData.slide_1_text = json.text;
        if (slideNum === 2) scriptData.slide_2_text = json.text;
        if (slideNum === 3) scriptData.slide_3_text = json.text;
        scriptData = scriptData; // trigger reactivity
      }
    } catch (e) {
      alert('Gagal regenerate slide');
    } finally {
      regenerating[slideNum] = false;
    }
  }

  function nextStep() {
    dispatch('next', { scriptData, newsImageUrl });
  }

  function prevStep() {
    dispatch('prev');
  }

  function onStyleChange() {
    // Clear previous result so user re-generates with the new style
    scriptData = null;
  }
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl backdrop-blur-sm">
  <h2 class="text-xl font-bold mb-6 text-zinc-100 uppercase tracking-widest border-b border-zinc-800 pb-3">
    Step 2: AI Content Generation
  </h2>

  {#if article}
    <div class="mb-6 p-4 bg-zinc-950 border border-zinc-800 rounded-xl flex gap-4">
      {#if article.image_url}
        <img src={article.image_url} alt="news" class="w-24 h-24 object-cover rounded-lg flex-shrink-0 border border-zinc-700" />
      {/if}
      <div class="flex-1 min-w-0">
        <h3 class="text-xs font-bold text-zinc-500 uppercase tracking-wider mb-1">Berita Terpilih:</h3>
        <p class="font-bold text-zinc-200 line-clamp-2">📰 "{article.title}"</p>
        <p class="text-xs text-zinc-500 mt-1">Sumber: {article.source_name} | Kategori: {article.category}</p>
      </div>
    </div>

    <!-- News Image for Slide 1 -->
    {#if article.image_url}
      <div class="mb-6 p-4 bg-zinc-950 border border-zinc-800 rounded-xl">
        <h3 class="text-xs font-bold text-emerald-400 uppercase tracking-wider mb-2">📷 Gambar Berita (Slide 1)</h3>
        <div class="aspect-video bg-zinc-900 rounded-lg overflow-hidden max-w-sm">
          <img src={article.image_url} alt="news visual" class="w-full h-full object-cover" />
        </div>
        <p class="text-[10px] text-zinc-500 mt-2">Gambar ini akan digunakan sebagai background Slide 1</p>
      </div>
    {/if}
  {/if}

  <!-- ── Gaya Pembahasan Selector ── -->
  <div class="mb-5 p-4 bg-zinc-950 border border-zinc-800 rounded-xl">
    <p class="text-[10px] font-bold text-zinc-500 uppercase tracking-widest mb-3">🎭 Pilih Gaya Pembahasan</p>
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">

      <!-- Informal / Viral -->
      <button
        id="style-informal"
        on:click={() => { scriptStyle = 'informal'; onStyleChange(); }}
        class="relative text-left p-3.5 rounded-xl border-2 transition-all shadow-lg
          {scriptStyle === 'informal'
            ? 'border-rose-500 bg-rose-500/10 shadow-rose-500/10'
            : 'border-zinc-800 hover:border-zinc-700 hover:bg-zinc-900 shadow-transparent'}">
        <div class="flex items-center gap-2 mb-1.5">
          <span class="text-base">⚡</span>
          <span class="text-sm font-bold {scriptStyle === 'informal' ? 'text-rose-400' : 'text-zinc-300'}">Informal / Viral</span>
          {#if scriptStyle === 'informal'}
            <span class="ml-auto text-[9px] font-bold bg-rose-500 text-white px-1.5 py-0.5 rounded-full">AKTIF</span>
          {/if}
        </div>
        <p class="text-[10px] text-zinc-500 leading-relaxed">Bahasa gaul, provokatif, pattern interrupt & hook. Cocok untuk konten viral dan YouTube Shorts yang catchy.</p>
        <div class="mt-2 text-[9px] text-zinc-600 font-mono bg-zinc-900 rounded px-2 py-1 italic leading-relaxed">
          "🚨 BARU SAJA: Gunung meletus—tapi yang bikin kaget itu bukan laharnya…"
        </div>
      </button>

      <!-- Formal / Berita TV -->
      <button
        id="style-formal"
        on:click={() => { scriptStyle = 'formal'; onStyleChange(); }}
        class="relative text-left p-3.5 rounded-xl border-2 transition-all shadow-lg
          {scriptStyle === 'formal'
            ? 'border-sky-500 bg-sky-500/10 shadow-sky-500/10'
            : 'border-zinc-800 hover:border-zinc-700 hover:bg-zinc-900 shadow-transparent'}">
        <div class="flex items-center gap-2 mb-1.5">
          <span class="text-base">📺</span>
          <span class="text-sm font-bold {scriptStyle === 'formal' ? 'text-sky-400' : 'text-zinc-300'}">Formal / Berita TV</span>
          {#if scriptStyle === 'formal'}
            <span class="ml-auto text-[9px] font-bold bg-sky-500 text-white px-1.5 py-0.5 rounded-full">AKTIF</span>
          {/if}
        </div>
        <p class="text-[10px] text-zinc-500 leading-relaxed">Bahasa baku, informatif, gaya anchor TV profesional. 5W+1H yang netral, kredibel, tanpa emoji.</p>
        <div class="mt-2 text-[9px] text-zinc-600 font-mono bg-zinc-900 rounded px-2 py-1 italic leading-relaxed">
          "Terbaru, Gunung Lewotobi kembali erupsi melontarkan abu vulkanik setinggi 1,8 kilometer di atas puncak."
        </div>
      </button>
    </div>
  </div>

  <div class="flex gap-4 items-center">
    <button 
      on:click={generateScript} 
      disabled={loading}
      class="flex-1 text-white font-bold py-3 px-4 rounded-xl shadow-lg transition-all disabled:opacity-50 flex justify-center items-center gap-2
        {scriptStyle === 'formal'
          ? 'bg-sky-600 hover:bg-sky-500 shadow-sky-500/20 disabled:bg-zinc-800'
          : 'bg-indigo-600 hover:bg-indigo-500 shadow-indigo-500/20 disabled:bg-zinc-800'}">
      {#if loading}
        <span class="animate-spin">⏳</span> Memproses AI...
      {:else}
        {scriptStyle === 'formal' ? '📺' : '⚡'} Generate Script ({scriptStyle === 'formal' ? 'Formal' : 'Viral'})
      {/if}
    </button>
  </div>

  {#if scriptData}
    <div class="mt-8 p-6 border rounded-xl space-y-4
      {scriptStyle === 'formal'
        ? 'border-sky-500/30 bg-sky-950/20'
        : 'border-indigo-500/30 bg-indigo-950/20'}">

      <!-- Style badge -->
      <div class="flex items-center gap-2 mb-1">
        <span class="text-[10px] font-bold px-2 py-0.5 rounded-full
          {scriptStyle === 'formal' ? 'bg-sky-500/20 text-sky-400' : 'bg-rose-500/20 text-rose-400'}">
          {scriptStyle === 'formal' ? '📺 Gaya Formal' : '⚡ Gaya Viral'}
        </span>
      </div>

      <div class="space-y-1">
        <label class="text-[10px] font-bold uppercase tracking-widest
          {scriptStyle === 'formal' ? 'text-sky-400' : 'text-indigo-400'}">
          {scriptStyle === 'formal' ? 'Judul Informatif:' : 'Judul Provokatif:'}
        </label>
        <input type="text" bind:value={scriptData.title} class="w-full bg-zinc-950 border border-zinc-700 px-3 py-2 rounded-lg text-white font-bold text-lg" />
      </div>
      <hr class="{scriptStyle === 'formal' ? 'border-sky-500/20' : 'border-indigo-500/20'}" />
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        {#each [
          { num: 1, label: scriptStyle === 'formal' ? 'Slide 1 — Pembuka Konteks' : 'Slide 1 Konteks', key: 'slide_1_text' },
          { num: 2, label: scriptStyle === 'formal' ? 'Slide 2 — Detail & Dampak' : 'Slide 2 Dampak', key: 'slide_2_text' },
          { num: 3, label: scriptStyle === 'formal' ? 'Slide 3 — Penutup' : 'Slide 3 Penutup', key: 'slide_3_text' }
        ] as slide}
          <div class="p-4 bg-zinc-950/50 rounded-lg border border-zinc-800">
            <div class="flex items-center justify-between mb-2">
              <label class="text-[10px] font-bold text-zinc-500 uppercase tracking-widest">{slide.label}:</label>
              <button 
                on:click={() => regenerateSlide(slide.num)}
                disabled={regenerating[slide.num]}
                class="text-[10px] font-bold flex items-center gap-1 disabled:opacity-50
                  {scriptStyle === 'formal' ? 'text-sky-400 hover:text-sky-300' : 'text-indigo-400 hover:text-indigo-300'}">
                {regenerating[slide.num] ? '⏳' : '🔄'} Regenerate
              </button>
            </div>
            <textarea 
              bind:value={scriptData[slide.key]}
              rows="3"
              class="w-full bg-zinc-900 border border-zinc-700 px-2 py-1.5 rounded text-sm text-zinc-300 resize-none focus:outline-none focus:ring-1
                {scriptStyle === 'formal' ? 'focus:ring-sky-500' : 'focus:ring-indigo-500'}"
            ></textarea>
            {#if scriptData[slide.key]}
              <p class="text-[9px] text-zinc-700 mt-1">
                {scriptData[slide.key].split(' ').length} kata
              </p>
            {/if}
          </div>
        {/each}
      </div>
    </div>
  {/if}

  <div class="flex justify-between pt-6 mt-6 border-t border-zinc-800">
    <button 
      on:click={prevStep}
      class="border border-zinc-700 hover:bg-zinc-800 text-zinc-300 font-bold py-2.5 px-6 rounded-xl transition-all">
      ← Kembali
    </button>
    <button 
      disabled={!scriptData}
      on:click={nextStep}
      class="disabled:bg-zinc-800 disabled:text-zinc-500 text-white font-bold py-2.5 px-6 rounded-xl shadow-lg transition-all
        {scriptStyle === 'formal'
          ? 'bg-sky-600 hover:bg-sky-500 shadow-sky-500/20'
          : 'bg-emerald-600 hover:bg-emerald-500 shadow-emerald-500/20'}">
      Lanjut ke Step 3 →
    </button>
  </div>
</div>
