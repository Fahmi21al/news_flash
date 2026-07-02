<script lang="ts">
  import { createEventDispatcher } from 'svelte';

  const dispatch = createEventDispatcher();

  export let articles: any[] = [];

  // Local copy for reordering
  let ordered: any[] = [...articles];

  $: ordered = [...articles];

  function moveUp(i: number) {
    if (i === 0) return;
    [ordered[i - 1], ordered[i]] = [ordered[i], ordered[i - 1]];
    ordered = ordered;
  }

  function moveDown(i: number) {
    if (i === ordered.length - 1) return;
    [ordered[i + 1], ordered[i]] = [ordered[i], ordered[i + 1]];
    ordered = ordered;
  }

  function removeArticle(i: number) {
    ordered = ordered.filter((_, idx) => idx !== i);
  }

  function nextStep() {
    dispatch('next', { articles: ordered });
  }

  function prevStep() {
    dispatch('prev');
  }
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl backdrop-blur-sm">
  <!-- Header -->
  <div class="border-b border-zinc-800 pb-4 mb-6">
    <div class="flex items-center gap-3 mb-1">
      <div class="w-8 h-8 bg-gradient-to-br from-rose-500 to-orange-500 rounded-lg flex items-center justify-center text-sm shadow-lg shadow-rose-500/20">
        🗞️
      </div>
      <h2 class="text-xl font-bold text-zinc-100 uppercase tracking-widest">Step 2 — Preview & Urutan Berita</h2>
    </div>
    <p class="text-xs text-zinc-500 ml-11">Review semua berita terpilih dan atur urutannya sebelum diproses AI.</p>
  </div>

  <!-- Info bar -->
  <div class="flex items-center justify-between mb-5 p-3 bg-zinc-950 border border-zinc-800 rounded-xl">
    <div class="flex items-center gap-2">
      <span class="text-xs font-bold text-rose-400">{ordered.length} berita terpilih</span>
      <span class="text-zinc-700">•</span>
      <span class="text-xs text-zinc-500">Urutan ini menentukan urutan clip dalam video final</span>
    </div>
    <div class="flex items-center gap-1">
      {#each ordered as _, i}
        <div class="w-1.5 h-1.5 rounded-full bg-rose-500 opacity-{(100 - i * 10)}"></div>
      {/each}
    </div>
  </div>

  <!-- Article cards -->
  <div class="space-y-3 mb-6">
    {#each ordered as art, i}
      <div class="border border-zinc-800 rounded-xl bg-zinc-950 overflow-hidden transition-all hover:border-zinc-700 group">
        <div class="flex items-start gap-4 p-4">
          <!-- Order number -->
          <div class="flex-shrink-0 flex flex-col items-center gap-1">
            <div class="w-8 h-8 rounded-lg bg-gradient-to-br from-rose-600 to-orange-600 flex items-center justify-center text-white font-bold text-sm shadow-md shadow-rose-500/20">
              {i + 1}
            </div>
            <!-- Move buttons -->
            <div class="flex flex-col gap-0.5">
              <button on:click={() => moveUp(i)} disabled={i === 0}
                class="w-6 h-5 flex items-center justify-center rounded text-zinc-600 hover:text-zinc-300 hover:bg-zinc-800 disabled:opacity-20 transition-all text-[10px]">
                ▲
              </button>
              <button on:click={() => moveDown(i)} disabled={i === ordered.length - 1}
                class="w-6 h-5 flex items-center justify-center rounded text-zinc-600 hover:text-zinc-300 hover:bg-zinc-800 disabled:opacity-20 transition-all text-[10px]">
                ▼
              </button>
            </div>
          </div>

          <!-- Article image -->
          <div class="w-24 h-24 flex-shrink-0 rounded-xl overflow-hidden bg-zinc-800 border border-zinc-700/50">
            {#if art.image_url}
              <img src={art.image_url} alt={art.title} class="w-full h-full object-cover" />
            {:else}
              <div class="w-full h-full flex flex-col items-center justify-center gap-1">
                <span class="text-2xl opacity-30">📰</span>
                <span class="text-[8px] text-zinc-600 font-bold">NO IMAGE</span>
              </div>
            {/if}
          </div>

          <!-- Article info -->
          <div class="flex-1 min-w-0">
            <div class="flex items-start justify-between gap-3">
              <div class="flex-1 min-w-0">
                <p class="font-bold text-zinc-100 text-sm leading-snug line-clamp-2">{art.title}</p>
                <div class="flex items-center gap-2 mt-1.5 flex-wrap">
                  <span class="text-[10px] font-bold text-rose-400">{art.source_name}</span>
                  <span class="text-zinc-700 text-[10px]">•</span>
                  <span class="text-[10px] font-semibold text-emerald-400">{art.category}</span>
                  {#if art.image_url}
                    <span class="text-[10px] text-sky-400">📷 Gambar tersedia</span>
                  {:else}
                    <span class="text-[10px] text-amber-500">⚠️ Tidak ada gambar</span>
                  {/if}
                </div>
                {#if art.content}
                  <p class="text-[11px] text-zinc-400 mt-2 line-clamp-2 leading-relaxed">{art.content?.slice(0, 140)}...</p>
                {/if}
              </div>

              <!-- Remove button -->
              <button on:click={() => removeArticle(i)}
                class="flex-shrink-0 opacity-0 group-hover:opacity-100 w-7 h-7 flex items-center justify-center rounded-lg bg-red-500/10 hover:bg-red-500/30 text-red-400 transition-all">
                <svg class="w-3.5 h-3.5" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd"/>
                </svg>
              </button>
            </div>
          </div>
        </div>

        <!-- Bottom bar -->
        <div class="px-4 py-2 bg-zinc-900/50 border-t border-zinc-800/50 flex items-center justify-between">
          <span class="text-[10px] text-zinc-600 font-mono">{art.url ? art.url.substring(0, 60) + '...' : 'No URL'}</span>
          <span class="text-[10px] text-zinc-600">Clip #{i + 1}</span>
        </div>
      </div>
    {/each}
  </div>

  {#if ordered.length < 2}
    <div class="p-4 bg-amber-500/10 border border-amber-500/30 rounded-xl text-center mb-6">
      <p class="text-amber-400 text-sm font-bold">⚠️ Minimal 2 berita diperlukan</p>
      <p class="text-xs text-amber-500/70 mt-1">Kembali ke Step 1 dan tambahkan lebih banyak berita.</p>
    </div>
  {/if}

  <!-- Navigation -->
  <div class="flex justify-between pt-4 border-t border-zinc-800">
    <button on:click={prevStep}
      class="border border-zinc-700 hover:bg-zinc-800 text-zinc-300 font-bold py-2.5 px-6 rounded-xl transition-all text-sm flex items-center gap-2">
      ← Kembali
    </button>
    <button on:click={nextStep} disabled={ordered.length < 2}
      class="bg-gradient-to-r from-rose-600 to-orange-600 hover:from-rose-500 hover:to-orange-500 disabled:from-zinc-800 disabled:to-zinc-800 disabled:text-zinc-500 text-white font-bold py-2.5 px-8 rounded-xl shadow-lg shadow-rose-500/20 transition-all text-sm flex items-center gap-2">
      Proses AI → ({ordered.length} berita)
    </button>
  </div>
</div>
