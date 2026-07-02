<script lang="ts">
  import { createEventDispatcher } from 'svelte';
  import { API_BASE } from '../lib/api';

  const dispatch = createEventDispatcher();

  // processedArticles: { article, flashText, audioBase64 }[]
  export let processedArticles: any[] = [];

  type RenderState = {
    status: 'idle' | 'rendering' | 'done' | 'error';
    videoPath: string;
    duration: number;
    error: string;
  };

  let renderStates: RenderState[] = processedArticles.map(() => ({
    status: 'idle',
    videoPath: '',
    duration: 0,
    error: '',
  }));

  let renderingAll = false;

  async function renderArticle(index: number) {
    const pa = processedArticles[index];
    const rs = renderStates[index];
    rs.status = 'rendering';
    rs.error = '';
    renderStates = renderStates;

    try {
      const res = await fetch(`${API_BASE}/multi-news/render-article`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          article_index: index,
          article_image_url: pa.article.image_url || '',
          flash_text: pa.flashText,
          audio_base64: pa.audioBase64 || '',
          source_name: pa.article.source_name || 'Flash News',
        }),
      });

      const json = await res.json();
      if (json.output_path) {
        rs.status = 'done';
        rs.videoPath = json.output_path;
        rs.duration = json.duration || 0;
      } else {
        rs.error = json.error || 'Render gagal';
        rs.status = 'error';
      }
    } catch (e) {
      rs.error = e.message;
      rs.status = 'error';
    }
    renderStates = renderStates;
  }

  async function renderAll() {
    renderingAll = true;
    for (let i = 0; i < processedArticles.length; i++) {
      if (renderStates[i].status !== 'done') {
        await renderArticle(i);
      }
    }
    renderingAll = false;
  }

  $: doneCount = renderStates.filter(r => r.status === 'done').length;
  $: allDone = doneCount === processedArticles.length;
  $: isAnyRendering = renderStates.some(r => r.status === 'rendering');

  function getPreviewUrl(path: string): string {
    return `${API_BASE}/preview-video?path=${encodeURIComponent(path)}`;
  }

  function nextStep() {
    const renderedArticles = processedArticles.map((pa, i) => ({
      ...pa,
      videoPath: renderStates[i].videoPath,
      duration: renderStates[i].duration,
    }));
    dispatch('next', { renderedArticles });
  }

  function prevStep() {
    dispatch('prev');
  }

  const statusConfig = {
    idle: { label: 'Belum', color: 'text-zinc-500', bg: 'bg-zinc-800', dot: 'bg-zinc-600' },
    rendering: { label: 'Rendering...', color: 'text-amber-400 animate-pulse', bg: 'bg-amber-500/20', dot: 'bg-amber-400 animate-ping' },
    done: { label: 'Selesai', color: 'text-emerald-400', bg: 'bg-emerald-500/20', dot: 'bg-emerald-400' },
    error: { label: 'Error', color: 'text-red-400', bg: 'bg-red-500/20', dot: 'bg-red-400' },
  };
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl backdrop-blur-sm">
  <!-- Header -->
  <div class="border-b border-zinc-800 pb-4 mb-6">
    <div class="flex items-center gap-3 mb-1">
      <div class="w-8 h-8 bg-gradient-to-br from-emerald-500 to-teal-500 rounded-lg flex items-center justify-center text-sm shadow-lg shadow-emerald-500/20">
        🎬
      </div>
      <h2 class="text-xl font-bold text-zinc-100 uppercase tracking-widest">Step 4 — Render Clip per Berita</h2>
    </div>
    <p class="text-xs text-zinc-500 ml-11">Setiap berita dirender menjadi 1 video clip pendek menggunakan gambar artikel.</p>
  </div>

  <!-- Controls bar -->
  <div class="flex items-center justify-between p-4 bg-zinc-950 border border-zinc-800 rounded-xl mb-6">
    <div>
      <h3 class="text-sm font-bold text-zinc-200">🎥 Render {processedArticles.length} Clip</h3>
      <p class="text-[10px] text-zinc-500 mt-0.5">Setiap clip ~5–10 detik · Gambar artikel sebagai background</p>
    </div>
    <div class="flex items-center gap-4">
      <!-- Progress counter -->
      <div class="text-right">
        <p class="text-xl font-bold {allDone ? 'text-emerald-400' : 'text-zinc-300'}">
          {doneCount}<span class="text-sm text-zinc-600">/{processedArticles.length}</span>
        </p>
        <p class="text-[10px] text-zinc-500">clip selesai</p>
      </div>

      <button on:click={renderAll} disabled={renderingAll || allDone}
        class="bg-gradient-to-r from-emerald-600 to-teal-600 hover:from-emerald-500 hover:to-teal-500 disabled:opacity-50 text-white font-bold py-2.5 px-5 rounded-xl transition-all text-sm flex items-center gap-2 whitespace-nowrap shadow-lg shadow-emerald-500/20">
        {#if renderingAll}
          <span class="animate-spin text-base">⏳</span> Rendering...
        {:else if allDone}
          ✅ Semua Selesai
        {:else}
          🎬 Render Semua
        {/if}
      </button>
    </div>
  </div>

  <!-- Progress bar -->
  <div class="mb-6">
    <div class="h-2 bg-zinc-800 rounded-full overflow-hidden">
      <div class="h-full bg-gradient-to-r from-emerald-500 to-teal-500 rounded-full transition-all duration-700"
        style="width: {(doneCount / processedArticles.length) * 100}%"></div>
    </div>
    <div class="flex justify-between mt-1">
      <span class="text-[10px] text-zinc-600">0%</span>
      <span class="text-[10px] text-emerald-400 font-bold">{Math.round((doneCount / processedArticles.length) * 100)}%</span>
      <span class="text-[10px] text-zinc-600">100%</span>
    </div>
  </div>

  <!-- Per-article render cards -->
  <div class="space-y-3 mb-6">
    {#each processedArticles as pa, i}
      {@const rs = renderStates[i]}
      {@const cfg = statusConfig[rs.status]}

      <div class="border rounded-xl overflow-hidden transition-all
        {rs.status === 'done' ? 'border-emerald-500/40 bg-emerald-950/10' : rs.status === 'error' ? 'border-red-500/40' : 'border-zinc-800 bg-zinc-950'}">

        <div class="flex items-start gap-4 p-4">
          <!-- Clip number -->
          <div class="flex-shrink-0">
            <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-600 to-teal-600 flex items-center justify-center text-white font-bold text-sm shadow-md">
              #{i + 1}
            </div>
          </div>

          <!-- Thumbnail + info -->
          <div class="flex-1 min-w-0">
            <div class="flex items-start gap-3">
              {#if pa.article.image_url}
                <img src={pa.article.image_url} alt="" class="w-14 h-14 rounded-lg object-cover flex-shrink-0 border border-zinc-700" />
              {:else}
                <div class="w-14 h-14 rounded-lg bg-zinc-800 flex-shrink-0 flex items-center justify-center border border-zinc-700">
                  <span class="text-xs text-zinc-600">NO IMG</span>
                </div>
              {/if}
              <div class="flex-1 min-w-0">
                <p class="text-sm font-bold text-zinc-200 line-clamp-1">{pa.article.title}</p>
                <p class="text-[10px] text-zinc-500 mt-0.5 mb-2">{pa.article.source_name} · {pa.article.category}</p>
                <!-- Flash text preview -->
                <p class="text-xs text-zinc-400 bg-zinc-900 rounded-lg px-2.5 py-1.5 border border-zinc-800 line-clamp-1">
                  ⚡ {pa.flashText}
                </p>
              </div>
            </div>
          </div>

          <!-- Status + action -->
          <div class="flex-shrink-0 flex flex-col items-end gap-2">
            <!-- Status badge -->
            <span class="text-[10px] font-bold px-2.5 py-1 rounded-full {cfg.bg} {cfg.color} flex items-center gap-1.5">
              <span class="w-1.5 h-1.5 rounded-full {cfg.dot}"></span>
              {cfg.label}
              {#if rs.status === 'done'} ({rs.duration.toFixed(1)}s){/if}
            </span>

            <!-- TTS badge -->
            {#if pa.audioBase64}
              <span class="text-[9px] font-bold px-2 py-0.5 rounded-full bg-violet-500/10 text-violet-400">🎙️ TTS</span>
            {:else}
              <span class="text-[9px] font-bold px-2 py-0.5 rounded-full bg-zinc-800 text-zinc-600">🔇 Silent</span>
            {/if}

            <!-- Render button -->
            <button on:click={() => renderArticle(i)} disabled={rs.status === 'rendering'}
              class="text-xs font-bold py-1.5 px-3 rounded-lg transition-all disabled:opacity-50
                {rs.status === 'done'
                  ? 'bg-zinc-800 hover:bg-zinc-700 text-zinc-400 border border-zinc-700'
                  : 'bg-emerald-600 hover:bg-emerald-500 text-white shadow-sm shadow-emerald-500/20'}">
              {rs.status === 'rendering' ? '⏳ Rendering...' : rs.status === 'done' ? '🔄 Re-render' : '🎬 Render'}
            </button>
          </div>
        </div>

        <!-- Error message -->
        {#if rs.error}
          <div class="px-4 pb-3">
            <p class="text-[10px] text-red-400 bg-red-500/10 border border-red-500/20 rounded-lg px-3 py-2">
              ❌ {rs.error}
            </p>
          </div>
        {/if}

        <!-- Video preview (when done) -->
        {#if rs.status === 'done' && rs.videoPath}
          <div class="px-4 pb-4">
            <div class="flex items-center gap-2 mb-2">
              <span class="text-[10px] font-bold text-emerald-400 uppercase tracking-wider">Preview Clip:</span>
              <span class="text-[10px] text-zinc-500">{rs.duration.toFixed(2)}s · 1080×1920</span>
            </div>
            <div class="max-w-[120px]">
              <!-- svelte-ignore a11y-media-has-caption -->
              <video controls class="w-full rounded-lg border border-emerald-500/30 shadow-lg"
                src={getPreviewUrl(rs.videoPath)}>
              </video>
            </div>
          </div>
        {/if}
      </div>
    {/each}
  </div>

  <!-- Navigation -->
  <div class="flex justify-between pt-4 border-t border-zinc-800">
    <button on:click={prevStep} disabled={isAnyRendering}
      class="border border-zinc-700 hover:bg-zinc-800 disabled:opacity-50 text-zinc-300 font-bold py-2.5 px-6 rounded-xl transition-all text-sm">
      ← Kembali
    </button>
    <button on:click={nextStep} disabled={!allDone}
      class="bg-gradient-to-r from-emerald-600 to-teal-600 hover:from-emerald-500 hover:to-teal-500 disabled:from-zinc-800 disabled:to-zinc-800 disabled:text-zinc-500 text-white font-bold py-2.5 px-8 rounded-xl shadow-lg shadow-emerald-500/20 transition-all text-sm">
      {allDone ? `Lanjut ke Gabung → (${doneCount} clip)` : `Render dulu (${doneCount}/${processedArticles.length})`}
    </button>
  </div>
</div>
