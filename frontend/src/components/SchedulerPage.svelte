<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { API_BASE } from '../lib/api';

  const API = API_BASE;
  const sources = ['Detik.com', 'CNN Indonesia', 'Okezone', 'NewsAPI - US', 'NewsAPI - UK', 'NewsAPI - AU', 'NewsAPI - SG'];
  const categories = ['Nasional', 'Ekonomi', 'Politik', 'Teknologi', 'Entertainment', 'Olahraga', 'Internasional'];

  let config = { schedules: [] };
  let status = { running: false, processing: false, next_run: '', last_check: '', published_today: 0, publish_limit: 10 };
  let history = [];
  let publishStats = { published_last_24h: 0, limit: 10, remaining: 10 };
  let keywords = { static_keywords: [], trending_keywords: [], updated_at: '' };
  let loading = true;
  let refreshingTrending = false;
  let savingKeywords = false;

  // New schedule form
  let newTime = '07:00';
  let newVideos = [{ source: 'Detik.com', category: 'Nasional', script_style: 'informal' }];
  let showForm = false;

  // Keyword input
  let newKeyword = '';

  let statusInterval;

  onMount(async () => {
    await Promise.all([loadConfig(), loadStatus(), loadHistory(), loadPublishStats(), loadKeywords()]);
    loading = false;
    statusInterval = setInterval(() => {
      loadStatus();
      loadPublishStats();
    }, 10000);
  });

  onDestroy(() => {
    if (statusInterval) clearInterval(statusInterval);
  });

  async function loadConfig() {
    try {
      const res = await fetch(`${API}/scheduler/config`);
      config = await res.json();
    } catch (e) { console.error('Config load failed:', e); }
  }

  async function loadStatus() {
    try {
      const res = await fetch(`${API}/scheduler/status`);
      status = await res.json();
    } catch (e) { /* ignore */ }
  }

  async function loadHistory() {
    try {
      const res = await fetch(`${API}/scheduler/history`);
      const json = await res.json();
      history = (json.entries || []).slice().reverse(); // newest first
    } catch (e) { console.error('History load failed:', e); }
  }

  async function loadPublishStats() {
    try {
      const res = await fetch(`${API}/scheduler/publish-stats`);
      publishStats = await res.json();
    } catch (e) { /* ignore */ }
  }

  async function loadKeywords() {
    try {
      const res = await fetch(`${API}/scheduler/keywords`);
      keywords = await res.json();
      if (!keywords.static_keywords) keywords.static_keywords = [];
      if (!keywords.trending_keywords) keywords.trending_keywords = [];
    } catch (e) { console.error('Keywords load failed:', e); }
  }

  async function saveKeywords() {
    savingKeywords = true;
    try {
      const res = await fetch(`${API}/scheduler/keywords`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(keywords)
      });
      keywords = await res.json();
    } catch (e) {
      alert('Gagal menyimpan keyword: ' + e.message);
    } finally {
      savingKeywords = false;
    }
  }

  function addStaticKeyword() {
    const kw = newKeyword.trim().toLowerCase();
    if (!kw) return;
    if (keywords.static_keywords.includes(kw)) { newKeyword = ''; return; }
    keywords.static_keywords = [...keywords.static_keywords, kw];
    newKeyword = '';
    saveKeywords();
  }

  function removeStaticKeyword(kw: string) {
    keywords.static_keywords = keywords.static_keywords.filter(k => k !== kw);
    saveKeywords();
  }

  async function refreshTrending() {
    refreshingTrending = true;
    try {
      const res = await fetch(`${API}/scheduler/keywords/refresh`, { method: 'POST' });
      const json = await res.json();
      if (json.error) throw new Error(json.error);
      keywords.trending_keywords = json.trending_keywords || [];
      alert(`✅ ${json.count} trending keyword berhasil diperbarui oleh AI!`);
    } catch (e) {
      alert('Gagal refresh trending: ' + e.message);
    } finally {
      refreshingTrending = false;
    }
  }

  function removeTrendingKeyword(kw: string) {
    keywords.trending_keywords = keywords.trending_keywords.filter(k => k !== kw);
    saveKeywords();
  }

  async function clearHistory() {
    if (!confirm('Hapus semua riwayat?')) return;
    try {
      await fetch(`${API}/scheduler/history`, { method: 'DELETE' });
      history = [];
    } catch (e) {
      alert('Gagal menghapus riwayat: ' + e.message);
    }
  }

  function addVideoSlot() {
    if (newVideos.length < 5) {
      newVideos = [...newVideos, { source: 'Detik.com', category: 'Nasional', script_style: 'informal' }];
    }
  }

  function removeVideoSlot(idx) {
    newVideos = newVideos.filter((_, i) => i !== idx);
  }

  async function addSchedule() {
    const payload = {
      time: newTime,
      video_count: newVideos.length,
      enabled: true,
      videos: newVideos
    };
    console.log('[DEBUG] addSchedule payload:', JSON.stringify(payload, null, 2));
    try {
      const res = await fetch(`${API}/scheduler/schedule`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      });
      const json = await res.json();
      console.log('[DEBUG] response:', JSON.stringify(json, null, 2));
      config = json;
      showForm = false;
      newTime = '07:00';
      newVideos = [{ source: 'Detik.com', category: 'Nasional', script_style: 'informal' }];
    } catch (e) {
      alert('Gagal menambah jadwal: ' + e.message);
    }
  }

  async function deleteSchedule(id) {
    if (!confirm('Hapus jadwal ini?')) return;
    try {
      const res = await fetch(`${API}/scheduler/schedule/${id}`, { method: 'DELETE' });
      config = await res.json();
    } catch (e) {
      alert('Gagal menghapus: ' + e.message);
    }
  }

  async function toggleSchedule(idx) {
    config.schedules[idx].enabled = !config.schedules[idx].enabled;
    try {
      const res = await fetch(`${API}/scheduler/config`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config)
      });
      config = await res.json();
    } catch (e) {
      alert('Gagal update: ' + e.message);
    }
  }

  async function runNow(scheduleId) {
    try {
      await fetch(`${API}/scheduler/run-now`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ schedule_id: scheduleId })
      });
      alert('✅ Jadwal di-trigger! Cek log untuk progress.');
      loadStatus();
      setTimeout(loadHistory, 3000);
    } catch (e) {
      alert('Gagal trigger: ' + e.message);
    }
  }

  function formatTime(iso: string) {
    if (!iso) return '';
    try {
      return new Date(iso).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit', second: '2-digit' });
    } catch { return iso; }
  }

  $: publishPct = Math.min(100, (publishStats.published_last_24h / publishStats.limit) * 100);
  $: publishColor = publishPct >= 100 ? 'bg-red-500' : publishPct >= 70 ? 'bg-amber-500' : 'bg-emerald-500';
</script>

<div class="border border-zinc-800 rounded-2xl bg-zinc-900/50 p-6 shadow-xl backdrop-blur-sm space-y-6">

  <!-- ─── Header ─── -->
  <div class="flex items-center justify-between">
    <div>
      <h2 class="text-xl font-bold text-zinc-100 uppercase tracking-widest">⏰ Auto-Publish Scheduler</h2>
      <p class="text-xs text-zinc-500 mt-1">Otomatis buat dan upload video ke YouTube sesuai jadwal</p>
    </div>
    <div class="flex items-center gap-3">
      <div class="flex items-center gap-2 bg-zinc-800 border border-zinc-700 rounded-lg px-3 py-1.5">
        <div class="w-2 h-2 rounded-full {status.running ? 'bg-emerald-400 animate-pulse' : 'bg-zinc-600'}"></div>
        <span class="text-[11px] font-bold {status.running ? 'text-emerald-400' : 'text-zinc-500'}">
          {status.running ? (status.processing ? '⚙️ Processing...' : '✅ Active') : '⏹ Stopped'}
        </span>
      </div>
      {#if status.next_run}
        <span class="text-[10px] text-zinc-500">Next: <span class="text-zinc-300 font-bold">{status.next_run}</span></span>
      {/if}
    </div>
  </div>

  {#if loading}
    <div class="text-center py-12 text-zinc-500">
      <span class="animate-pulse text-2xl">⏳</span>
      <p class="text-sm mt-2">Loading scheduler...</p>
    </div>
  {:else}

    <!-- ─── Publish Limit Bar ─── -->
    <div class="bg-zinc-800/60 border border-zinc-700 rounded-xl p-4">
      <div class="flex items-center justify-between mb-2">
        <div class="flex items-center gap-2">
          <span class="text-xs font-bold text-zinc-400">📊 Batas Publish 24 Jam Terakhir</span>
          {#if publishStats.source === 'youtube_api'}
            <span class="text-[9px] bg-red-600/20 text-red-400 border border-red-500/20 px-1.5 py-0.5 rounded-full font-bold">▶ YouTube API</span>
          {:else}
            <span class="text-[9px] bg-zinc-700 text-zinc-500 border border-zinc-600 px-1.5 py-0.5 rounded-full font-bold">📁 Local</span>
          {/if}
        </div>
        <span class="text-xs font-bold {publishStats.published_last_24h >= publishStats.limit ? 'text-red-400' : 'text-zinc-300'}">
          {publishStats.published_last_24h} / {publishStats.limit} video
        </span>
      </div>
      <div class="w-full bg-zinc-700 rounded-full h-2.5 overflow-hidden">
        <div class="{publishColor} h-2.5 rounded-full transition-all duration-500" style="width: {publishPct}%"></div>
      </div>
      <p class="text-[10px] text-zinc-500 mt-1.5">
        {publishStats.remaining > 0
          ? `${publishStats.remaining} video lagi dapat dipublish dalam 24 jam ini`
          : '🚫 Batas harian tercapai — publish akan dilanjutkan besok'}
      </p>
      {#if publishStats.yt_error}
        <p class="text-[9px] text-amber-500/70 mt-1">⚠️ YouTube API: {publishStats.yt_error}</p>
      {/if}
    </div>

    <!-- ─── Schedule List ─── -->
    <div class="space-y-3">
      <h3 class="text-xs font-bold text-zinc-500 uppercase tracking-widest">Jadwal Terdaftar</h3>
      {#if config.schedules.length === 0}
        <div class="text-center py-8 bg-zinc-800/50 rounded-xl border border-dashed border-zinc-700">
          <span class="text-3xl">📋</span>
          <p class="text-sm text-zinc-400 mt-2">Belum ada jadwal. Klik tombol di bawah untuk menambah.</p>
        </div>
      {:else}
        {#each config.schedules as schedule, idx}
          <div class="bg-zinc-800/50 border rounded-xl p-4 transition-all {schedule.enabled ? 'border-indigo-500/40' : 'border-zinc-700 opacity-60'}">
            <div class="flex items-start justify-between">
              <div class="flex items-center gap-3">
                <div class="bg-indigo-600 text-white font-bold text-lg px-3 py-1.5 rounded-lg shadow-lg min-w-[70px] text-center">
                  {schedule.time}
                </div>
                <div>
                  <span class="text-xs text-zinc-400">{schedule.videos.length} video</span>
                  <div class="flex flex-wrap gap-1.5 mt-1">
                    {#each schedule.videos as video}
                      <span class="bg-zinc-700 text-[10px] text-zinc-300 px-2 py-0.5 rounded-full">
                        {video.source} / {video.category}
                      </span>
                      {#if video.script_style === 'formal'}
                        <span class="bg-sky-600/20 text-sky-400 border border-sky-500/30 text-[9px] px-1.5 py-0.5 rounded-full font-bold">📺 Formal</span>
                      {:else}
                        <span class="bg-rose-600/20 text-rose-400 border border-rose-500/30 text-[9px] px-1.5 py-0.5 rounded-full font-bold">⚡ Viral</span>
                      {/if}
                    {/each}
                  </div>
                </div>
              </div>
              <div class="flex items-center gap-2">
                <button on:click={() => runNow(schedule.id)}
                  class="text-[10px] bg-emerald-600/20 hover:bg-emerald-600/40 text-emerald-400 px-2.5 py-1 rounded-md transition-all border border-emerald-500/30"
                  title="Jalankan sekarang">
                  ▶️ Run Now
                </button>
                <button on:click={() => toggleSchedule(idx)}
                  class="text-[10px] px-2.5 py-1 rounded-md transition-all border {schedule.enabled ? 'bg-indigo-600/20 border-indigo-500/30 text-indigo-400 hover:bg-indigo-600/40' : 'bg-zinc-700/50 border-zinc-600 text-zinc-500 hover:bg-zinc-700'}">
                  {schedule.enabled ? '✅ Aktif' : '⏸️ Nonaktif'}
                </button>
                <button on:click={() => deleteSchedule(schedule.id)}
                  class="text-[10px] bg-red-600/20 hover:bg-red-600/40 text-red-400 px-2.5 py-1 rounded-md transition-all border border-red-500/30">
                  🗑️
                </button>
              </div>
            </div>
          </div>
        {/each}
      {/if}
    </div>

    <!-- ─── Add Schedule Form ─── -->
    {#if showForm}
      <div class="bg-zinc-800/80 border border-indigo-500/30 rounded-xl p-5">
        <h3 class="text-sm font-bold text-indigo-400 mb-4">➕ Tambah Jadwal Baru</h3>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-4">
          <div>
            <label class="text-[10px] font-bold text-zinc-500 uppercase" for="sched-time">Waktu Publish</label>
            <input id="sched-time" type="time" bind:value={newTime}
              class="w-full bg-zinc-900 border border-zinc-700 px-3 py-2 rounded-lg text-white text-lg font-bold mt-1" />
          </div>
        </div>

        <div class="space-y-2 mb-4">
          <div class="flex items-center justify-between">
            <label class="text-[10px] font-bold text-zinc-500 uppercase">Video Settings</label>
            <button on:click={addVideoSlot}
              class="text-[10px] bg-indigo-600/20 text-indigo-400 px-2 py-0.5 rounded hover:bg-indigo-600/40 transition-all">
              + Tambah Video
            </button>
          </div>

          {#each newVideos as video, vi}
            <div class="bg-zinc-900 border border-zinc-700 rounded-lg p-3 space-y-2">
              <div class="flex items-center gap-2">
                <span class="text-[10px] text-zinc-500 font-bold w-8">#{vi+1}</span>
                <select bind:value={video.source}
                  class="bg-zinc-800 border border-zinc-600 text-white text-xs px-2 py-1.5 rounded-md flex-1">
                  {#each sources as s}
                    <option value={s}>{s}</option>
                  {/each}
                </select>
                <select bind:value={video.category}
                  class="bg-zinc-800 border border-zinc-600 text-white text-xs px-2 py-1.5 rounded-md flex-1">
                  {#each categories as cat}
                    <option value={cat}>{cat}</option>
                  {/each}
                </select>
                {#if newVideos.length > 1}
                  <button on:click={() => removeVideoSlot(vi)}
                    class="text-red-400 hover:text-red-300 text-sm">✕</button>
                {/if}
              </div>
              <!-- Gaya Skrip per-video -->
              <div class="flex items-center gap-2 pl-8">
                <span class="text-[9px] font-bold text-zinc-500 uppercase tracking-wider">Gaya Skrip:</span>
                <button
                  on:click={() => { newVideos[vi] = { ...newVideos[vi], script_style: 'informal' }; newVideos = [...newVideos]; }}
                  class="text-[10px] px-2.5 py-1 rounded-lg border-2 font-bold transition-all
                    {newVideos[vi].script_style !== 'formal'
                      ? 'border-rose-500 bg-rose-500/15 text-rose-400'
                      : 'border-zinc-700 text-zinc-500 hover:border-zinc-600'}">
                  ⚡ Informal / Viral
                </button>
                <button
                  on:click={() => { newVideos[vi] = { ...newVideos[vi], script_style: 'formal' }; newVideos = [...newVideos]; }}
                  class="text-[10px] px-2.5 py-1 rounded-lg border-2 font-bold transition-all
                    {newVideos[vi].script_style === 'formal'
                      ? 'border-sky-500 bg-sky-500/15 text-sky-400'
                      : 'border-zinc-700 text-zinc-500 hover:border-zinc-600'}">
                  📺 Formal / TV
                </button>
              </div>
            </div>
          {/each}
        </div>

        <div class="flex gap-2">
          <button on:click={addSchedule}
            class="bg-indigo-600 hover:bg-indigo-500 text-white font-bold py-2 px-6 rounded-lg transition-all text-sm">
            ✅ Simpan Jadwal
          </button>
          <button on:click={() => showForm = false}
            class="bg-zinc-700 hover:bg-zinc-600 text-zinc-300 font-bold py-2 px-6 rounded-lg transition-all text-sm">
            Batal
          </button>
        </div>
      </div>
    {:else}
      <button on:click={() => showForm = true}
        class="w-full border-2 border-dashed border-zinc-700 hover:border-indigo-500/50 text-zinc-400 hover:text-indigo-400 font-bold py-3 rounded-xl transition-all text-sm">
        ➕ Tambah Jadwal Baru
      </button>
    {/if}

    <!-- ─── Priority Keywords Panel ─── -->
    <div class="border border-zinc-700 rounded-xl p-4 bg-zinc-800/30">
      <div class="flex items-center justify-between mb-3">
        <div>
          <h3 class="text-sm font-bold text-zinc-200">🔑 Priority Keywords</h3>
          <p class="text-[10px] text-zinc-500 mt-0.5">Berita yang mengandung keyword ini akan diprioritaskan. Keyword juga digunakan untuk pencarian visual Pexels.</p>
        </div>
        <button on:click={refreshTrending} disabled={refreshingTrending}
          class="text-[10px] bg-amber-600/20 hover:bg-amber-600/30 text-amber-400 border border-amber-500/30 px-3 py-1.5 rounded-lg transition-all font-bold disabled:opacity-50">
          {refreshingTrending ? '⏳ AI thinking...' : '✨ Refresh Trending (AI)'}
        </button>
      </div>

      <!-- Static Keywords -->
      <div class="mb-3">
        <p class="text-[10px] font-bold text-zinc-500 uppercase mb-2">Custom Keywords (Klik untuk hapus)</p>
        <div class="flex flex-wrap gap-1.5 min-h-[32px]">
          {#each keywords.static_keywords as kw}
            <button
              on:click={() => removeStaticKeyword(kw)}
              class="bg-indigo-600/20 hover:bg-red-600/30 text-indigo-300 hover:text-red-300 border border-indigo-500/30 hover:border-red-500/30 text-[10px] px-2.5 py-1 rounded-full transition-all group"
              title="Klik untuk hapus">
              {kw} <span class="opacity-0 group-hover:opacity-100 ml-0.5">✕</span>
            </button>
          {/each}
          {#if keywords.static_keywords.length === 0}
            <span class="text-[10px] text-zinc-600 italic">Belum ada keyword custom</span>
          {/if}
        </div>
      </div>

      <!-- Add keyword input -->
      <div class="flex gap-2 mb-4">
        <input
          type="text"
          bind:value={newKeyword}
          placeholder="Tambah keyword baru... (contoh: pilkada)"
          on:keydown={(e) => e.key === 'Enter' && addStaticKeyword()}
          class="flex-1 bg-zinc-900 border border-zinc-700 text-white text-xs px-3 py-2 rounded-lg focus:outline-none focus:border-indigo-500"
        />
        <button on:click={addStaticKeyword}
          class="bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold px-4 py-2 rounded-lg transition-all">
          + Tambah
        </button>
      </div>

      <!-- Trending Keywords (AI-generated, deletable) -->
      {#if keywords.trending_keywords && keywords.trending_keywords.length > 0}
        <div>
          <p class="text-[10px] font-bold text-zinc-500 uppercase mb-2">
            🔥 Trending (AI-Generated)
            {#if keywords.updated_at}
              <span class="normal-case font-normal text-zinc-600 ml-1">— updated {formatTime(keywords.updated_at)}</span>
            {/if}
            <span class="normal-case font-normal text-zinc-600 ml-1 italic">(klik untuk hapus)</span>
          </p>
          <div class="flex flex-wrap gap-1.5">
            {#each keywords.trending_keywords as kw}
              <button
                on:click={() => removeTrendingKeyword(kw)}
                class="bg-amber-600/15 hover:bg-red-600/30 text-amber-300 hover:text-red-300 border border-amber-500/20 hover:border-red-500/30 text-[10px] px-2.5 py-1 rounded-full transition-all group"
                title="Klik untuk hapus">
                🔥 {kw} <span class="opacity-0 group-hover:opacity-100 ml-0.5">✕</span>
              </button>
            {/each}
          </div>
        </div>
      {:else}
        <div class="text-center py-3 border border-dashed border-zinc-700 rounded-lg">
          <p class="text-[11px] text-zinc-500">Belum ada trending keywords. Klik tombol <span class="text-amber-400">✨ Refresh Trending (AI)</span> di atas.</p>
        </div>
      {/if}
    </div>

    <!-- ─── History Log ─── -->
    {#if history.length > 0}
      <div class="border-t border-zinc-800 pt-4">
        <div class="flex items-center justify-between mb-3">
          <h3 class="text-sm font-bold text-zinc-400">📜 Riwayat Hari Ini</h3>
          <div class="flex gap-2">
            <button on:click={loadHistory} class="text-[10px] text-zinc-500 hover:text-zinc-300 transition-all">🔄 Refresh</button>
            <button on:click={clearHistory} class="text-[10px] text-red-500 hover:text-red-400 transition-all">🗑️ Clear</button>
          </div>
        </div>
        <div class="space-y-1.5 max-h-80 overflow-y-auto pr-1">
          {#each history as entry}
            <div class="bg-zinc-800/50 border {entry.status === 'success' ? 'border-emerald-500/20' : 'border-red-500/20'} rounded-lg px-3 py-2.5 text-xs">
              <div class="flex items-start justify-between gap-2">
                <div class="flex items-start gap-2 min-w-0">
                  <span class="text-base leading-none mt-0.5 shrink-0">
                    {entry.status === 'success' ? '✅' : '❌'}
                  </span>
                  <div class="min-w-0">
                    <div class="flex items-center gap-1.5 flex-wrap">
                      <span class="text-zinc-300 font-bold shrink-0">{entry.time}</span>
                      <span class="text-zinc-500 text-[10px]">{entry.source} / {entry.category}</span>
                      {#if entry.matched_keyword}
                        <span class="bg-indigo-600/20 text-indigo-300 border border-indigo-500/20 text-[9px] px-1.5 py-0.5 rounded-full shrink-0">
                          🔑 {entry.matched_keyword}
                        </span>
                      {/if}
                      {#if entry.duration}
                        <span class="text-zinc-600 text-[9px]">⏱ {entry.duration}</span>
                      {/if}
                    </div>
                    {#if entry.title}
                      <p class="text-zinc-400 text-[10px] mt-0.5 truncate" title="{entry.title}">{entry.title}</p>
                    {/if}
                    {#if entry.error}
                      <p class="text-red-400 text-[10px] mt-0.5 truncate" title="{entry.error}">⚠️ {entry.error}</p>
                    {/if}
                  </div>
                </div>
                <div class="flex items-center gap-2 shrink-0">
                  {#if entry.youtube_url}
                    <a href={entry.youtube_url} target="_blank"
                      class="text-indigo-400 hover:text-indigo-300 text-[10px] border border-indigo-500/30 bg-indigo-600/10 px-2 py-0.5 rounded transition-all">
                      ▶️ YT
                    </a>
                  {/if}
                  {#if entry.article_url}
                    <a href={entry.article_url} target="_blank"
                      class="text-zinc-500 hover:text-zinc-300 text-[10px] transition-all">
                      🔗
                    </a>
                  {/if}
                </div>
              </div>
            </div>
          {/each}
        </div>
      </div>
    {:else}
      <div class="border-t border-zinc-800 pt-4">
        <div class="flex items-center justify-between mb-2">
          <h3 class="text-sm font-bold text-zinc-400">📜 Riwayat Hari Ini</h3>
          <button on:click={loadHistory} class="text-[10px] text-zinc-500 hover:text-zinc-300 transition-all">🔄 Refresh</button>
        </div>
        <p class="text-xs text-zinc-600 text-center py-4">Belum ada riwayat untuk hari ini.</p>
      </div>
    {/if}

  {/if}
</div>
