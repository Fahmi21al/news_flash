<script lang="ts">
  import { createEventDispatcher } from 'svelte';
  import { API_BASE } from '../lib/api';

  const dispatch = createEventDispatcher();

  // Inputs
  let referenceContent = '';
  let newTopic = '';

  // Outputs
  let generatedTitle = '';
  let generatedSlide1 = '';
  let generatedSlide2 = '';
  let generatedSlide3 = '';

  let loading = false;
  let errorMsg = '';
  let successMsg = '';

  async function handleClone() {
    if (!referenceContent.trim() || !newTopic.trim()) {
      errorMsg = 'Harap isi struktur referensi dan topik baru terlebih dahulu!';
      return;
    }

    loading = true;
    errorMsg = '';
    successMsg = '';

    try {
      const res = await fetch(`${API_BASE}/duplicate-structure`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          reference_content: referenceContent,
          new_topic: newTopic,
        }),
      });

      const json = await res.json();
      if (!res.ok) {
        throw new Error(json.error || 'Terjadi kesalahan pada AI');
      }

      if (json.data) {
        generatedTitle = json.data.title || '';
        generatedSlide1 = json.data.slide_1_text || '';
        generatedSlide2 = json.data.slide_2_text || '';
        generatedSlide3 = json.data.slide_3_text || '';
        successMsg = '✅ Skrip berhasil diduplikasi & dibuat!';
      }
    } catch (e: any) {
      errorMsg = e.message || 'Koneksi gagal saat menghubungi AI cloner';
    } finally {
      loading = false;
    }
  }

  function sendToManualStudio() {
    dispatch('sendToStudio', {
      script: {
        title: generatedTitle,
        slide_1_text: generatedSlide1,
        slide_2_text: generatedSlide2,
        slide_3_text: generatedSlide3,
      }
    });
  }

  function clearForm() {
    referenceContent = '';
    newTopic = '';
    generatedTitle = '';
    generatedSlide1 = '';
    generatedSlide2 = '';
    generatedSlide3 = '';
    errorMsg = '';
    successMsg = '';
  }
</script>

<div class="space-y-6">
  <!-- ═══ HEADER ═══ -->
  <div class="border border-zinc-800 rounded-2xl bg-gradient-to-br from-zinc-900/80 to-purple-950/20 p-6 shadow-xl backdrop-blur-sm">
    <h2 class="text-xl font-bold text-zinc-100 flex items-center gap-2">
      🧬 Clone Struktur Konten
      {#if loading}
        <span class="w-4 h-4 border-2 border-purple-500 border-t-transparent rounded-full animate-spin inline-block"></span>
      {/if}
    </h2>
    <p class="text-xs text-zinc-500 mt-1">
      Duplikasi ritme, pola hook, dan format video viral mana pun. Cukup masukkan contoh script referensi dan topik baru Anda.
    </p>
  </div>

  <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
    <!-- INPUT COLUMN -->
    <div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-5 shadow-xl space-y-4">
      <h3 class="text-sm font-bold text-purple-400 uppercase tracking-wider flex items-center gap-2">
        📥 Input Cloner
      </h3>

      <div class="flex flex-col gap-1.5">
        <label class="text-zinc-400 font-bold text-[11px] uppercase" for="ref-script">📋 Script Referensi (Copywriting Target)</label>
        <textarea
          id="ref-script"
          bind:value={referenceContent}
          placeholder="Tempel contoh skrip video yang viral atau yang Anda sukai di sini... (Contoh: 'Rahasia sukses brand X yang gak banyak orang tahu! Pertama, mereka...')"
          rows="8"
          class="w-full bg-zinc-950 border border-zinc-800 p-3 rounded-xl text-zinc-200 text-sm outline-none focus:border-purple-500 transition-colors resize-none placeholder:text-zinc-600"
        ></textarea>
      </div>

      <div class="flex flex-col gap-1.5">
        <label class="text-zinc-400 font-bold text-[11px] uppercase" for="new-topic">🎯 Topik Konten Baru</label>
        <textarea
          id="new-topic"
          bind:value={newTopic}
          placeholder="Masukkan topik atau informasi baru yang ingin ditulis menggunakan struktur di atas... (Contoh: 'Peluncuran kacamata AR terbaru dari Google')"
          rows="4"
          class="w-full bg-zinc-950 border border-zinc-800 p-3 rounded-xl text-zinc-200 text-sm outline-none focus:border-purple-500 transition-colors resize-none placeholder:text-zinc-600"
        ></textarea>
      </div>

      {#if errorMsg}
        <div class="p-3 bg-red-500/10 border border-red-500/30 rounded-xl text-red-400 text-xs">
          ⚠️ {errorMsg}
        </div>
      {/if}

      <div class="flex gap-3 pt-2">
        <button
          on:click={handleClone}
          disabled={loading}
          class="flex-1 bg-gradient-to-r from-purple-600 to-indigo-600 hover:from-purple-500 hover:to-indigo-500 text-white font-bold py-3 px-6 rounded-xl transition-all disabled:opacity-50 text-sm flex items-center justify-center gap-2 shadow-lg shadow-purple-500/10"
        >
          {loading ? '⏳ Menganalisis & Menulis...' : '🧬 Clone & Generate Skrip'}
        </button>
        <button
          on:click={clearForm}
          class="border border-zinc-800 hover:bg-zinc-800 text-zinc-400 font-bold py-3 px-4 rounded-xl transition-colors text-sm"
        >
          Reset
        </button>
      </div>
    </div>

    <!-- OUTPUT COLUMN -->
    <div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-5 shadow-xl space-y-4 flex flex-col justify-between">
      <div class="space-y-4">
        <h3 class="text-sm font-bold text-emerald-400 uppercase tracking-wider flex items-center gap-2">
          ✨ Hasil Skrip Baru
        </h3>

        {#if successMsg}
          <div class="p-3 bg-emerald-500/10 border border-emerald-500/30 rounded-xl text-emerald-400 text-xs font-semibold">
            {successMsg}
          </div>
        {/if}

        {#if generatedTitle || generatedSlide1 || generatedSlide2 || generatedSlide3}
          <div class="space-y-3.5">
            <!-- Judul -->
            <div class="flex flex-col gap-1">
              <label class="text-[10px] font-bold text-zinc-500 uppercase tracking-wider" for="gen-title">Judul Video (9:16)</label>
              <input
                id="gen-title"
                type="text"
                bind:value={generatedTitle}
                class="bg-zinc-950 border border-zinc-800 p-2.5 rounded-lg text-zinc-100 text-sm outline-none focus:border-emerald-500 transition-colors font-semibold"
              />
            </div>

            <!-- Slide 1 -->
            <div class="flex flex-col gap-1">
              <label class="text-[10px] font-bold text-purple-400 uppercase tracking-wider" for="gen-s1">Slide 1 — Hook & Konteks</label>
              <textarea
                id="gen-s1"
                bind:value={generatedSlide1}
                rows="2"
                class="bg-zinc-950 border border-zinc-800 p-2.5 rounded-lg text-zinc-300 text-xs outline-none focus:border-emerald-500 transition-colors resize-none leading-relaxed"
              ></textarea>
            </div>

            <!-- Slide 2 -->
            <div class="flex flex-col gap-1">
              <label class="text-[10px] font-bold text-indigo-400 uppercase tracking-wider" for="gen-s2">Slide 2 — Dampak & Detail</label>
              <textarea
                id="gen-s2"
                bind:value={generatedSlide2}
                rows="2"
                class="bg-zinc-950 border border-zinc-800 p-2.5 rounded-lg text-zinc-300 text-xs outline-none focus:border-emerald-500 transition-colors resize-none leading-relaxed"
              ></textarea>
            </div>

            <!-- Slide 3 -->
            <div class="flex flex-col gap-1">
              <label class="text-[10px] font-bold text-pink-400 uppercase tracking-wider" for="gen-s3">Slide 3 — Call to Action</label>
              <textarea
                id="gen-s3"
                bind:value={generatedSlide3}
                rows="2"
                class="bg-zinc-950 border border-zinc-800 p-2.5 rounded-lg text-zinc-300 text-xs outline-none focus:border-emerald-500 transition-colors resize-none leading-relaxed"
              ></textarea>
            </div>
          </div>
        {:else}
          <div class="h-64 flex flex-col items-center justify-center border border-dashed border-zinc-800 rounded-xl bg-zinc-950/20 text-center p-6">
            <span class="text-3xl mb-2">🧬</span>
            <p class="text-zinc-400 text-xs font-semibold">Belum Ada Skrip Terbuat</p>
            <p class="text-zinc-600 text-[10px] max-w-xs mt-1 leading-relaxed">
              Isi data di sebelah kiri dan klik tombol generate untuk memproduksi skrip baru dengan struktur yang sama.
            </p>
          </div>
        {/if}
      </div>

      {#if generatedTitle || generatedSlide1 || generatedSlide2 || generatedSlide3}
        <button
          on:click={sendToManualStudio}
          class="w-full mt-4 bg-emerald-600 hover:bg-emerald-500 text-white font-bold py-3 px-6 rounded-xl transition-all shadow-lg shadow-emerald-500/10 flex items-center justify-center gap-2 text-sm"
        >
          🎬 Kirim ke Manual Studio & Buat Video →
        </button>
      {/if}
    </div>
  </div>
</div>
