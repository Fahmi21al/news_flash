<script lang="ts">
  import { onMount, createEventDispatcher } from 'svelte';
  import { API_BASE } from '../lib/api';
  
  const dispatch = createEventDispatcher();
  
  let ytStatus = { configured: false, authenticated: false, channels: [] };
  let loading = true;
  let connecting = false;

  export let connected = false;
  let showDropdown = false;

  onMount(async () => {
    await checkYouTubeStatus();
  });

  async function checkYouTubeStatus() {
    loading = true;
    try {
      const res = await fetch(`${API_BASE}/youtube/status`);
      ytStatus = await res.json();
      connected = ytStatus.authenticated && ytStatus.channels?.length > 0;
      dispatch('statusChange', { connected });
    } catch (e) {
      console.log('YouTube status check failed:', e);
    } finally {
      loading = false;
    }
  }

  async function connectYouTube() {
    connecting = true;
    try {
      const res = await fetch(`${API_BASE}/youtube/auth-url`);
      const json = await res.json();
      if (json.url) {
        window.open(json.url, '_blank', 'width=600,height=700');
        // Poll for connection status
        let initialChannelsCount = ytStatus.channels?.length || 0;
        const pollInterval = setInterval(async () => {
          const statusRes = await fetch(`${API_BASE}/youtube/status`);
          const status = await statusRes.json();
          if (status.channels?.length > initialChannelsCount || status.authenticated) {
            clearInterval(pollInterval);
            await checkYouTubeStatus();
            connecting = false;
          }
        }, 2000);

        // Stop polling after 5 minutes
        setTimeout(() => {
          clearInterval(pollInterval);
          connecting = false;
        }, 300000);
      }
    } catch (e: any) {
      alert('Gagal connect YouTube: ' + e.message);
      connecting = false;
    }
  }

  async function disconnectChannel(channelId: string, name: string) {
    if (!confirm(`Putuskan koneksi channel YouTube "${name}"?`)) return;
    try {
      await fetch(`${API_BASE}/youtube/disconnect?channel_id=${channelId}`, { method: 'DELETE' });
      await checkYouTubeStatus();
    } catch (e: any) {
      alert('Gagal disconnect: ' + e.message);
    }
  }

  function formatSubs(count: number) {
    if (!count) return '0';
    if (count >= 1000000) return `${(count / 1000000).toFixed(1)}M`;
    if (count >= 1000) return `${(count / 1000).toFixed(1)}K`;
    return count.toString();
  }
</script>

<div class="relative">
  {#if loading}
    <div class="flex items-center gap-2 text-xs text-zinc-500">
      <span class="animate-pulse">⏳</span>
    </div>
  {:else if ytStatus.channels && ytStatus.channels.length > 0}
    <!-- Connected Channels Badge / Trigger -->
    <!-- svelte-ignore a11y-click-events-have-key-events -->
    <!-- svelte-ignore a11y-no-static-element-interactions -->
    <div 
      class="flex items-center gap-2 bg-zinc-900/90 border border-zinc-800 hover:border-red-500/50 rounded-xl px-3 py-1.5 cursor-pointer transition-all shadow-md"
      on:click={() => showDropdown = !showDropdown}
    >
      <div class="flex -space-x-2 overflow-hidden">
        {#each ytStatus.channels.slice(0, 3) as ch}
          {#if ch.thumbnail}
            <img 
              src={ch.thumbnail} 
              alt={ch.name}
              class="inline-block h-6 w-6 rounded-full ring-2 ring-zinc-950 object-cover"
            />
          {:else}
            <div class="inline-block h-6 w-6 rounded-full bg-red-600 ring-2 ring-zinc-950 flex items-center justify-center text-[8px] font-bold">
              ▶️
            </div>
          {/if}
        {/each}
      </div>

      <div class="flex flex-col">
        <span class="text-[11px] font-bold text-zinc-200 leading-none">
          {ytStatus.channels.length} YouTube Akun
        </span>
        <span class="text-[9px] text-zinc-500 leading-none mt-0.5">
          {formatSubs(ytStatus.channels.reduce((acc, c) => acc + (c.subscribers || 0), 0))} subs total
        </span>
      </div>
      <span class="text-[10px] text-zinc-500">▼</span>
    </div>

    <!-- Dropdown Menu -->
    {#if showDropdown}
      <!-- svelte-ignore a11y-click-events-have-key-events -->
      <!-- svelte-ignore a11y-no-static-element-interactions -->
      <div 
        class="absolute right-0 top-full mt-2 bg-zinc-900 border border-zinc-850 rounded-2xl shadow-2xl p-3.5 z-50 min-w-[280px] space-y-3"
        on:click|stopPropagation
      >
        <div class="flex items-center justify-between border-b border-zinc-800 pb-2">
          <span class="text-[10px] font-bold text-zinc-500 uppercase tracking-widest">Akun Terhubung ({ytStatus.channels.length})</span>
          <button class="text-[10px] text-zinc-400 hover:text-zinc-200" on:click={() => showDropdown = false}>✕</button>
        </div>

        <div class="space-y-2 max-h-52 overflow-y-auto pr-1">
          {#each ytStatus.channels as ch}
            <div class="flex items-center justify-between gap-3 p-2 bg-zinc-950/40 rounded-lg border border-zinc-800/80 hover:border-zinc-700 transition-colors">
              <div class="flex items-center gap-2.5 min-w-0">
                {#if ch.thumbnail}
                  <img src={ch.thumbnail} alt="" class="w-8 h-8 rounded-full object-cover ring-1 ring-zinc-800" />
                {:else}
                  <div class="w-8 h-8 rounded-full bg-red-600 flex items-center justify-center text-xs">▶️</div>
                {/if}
                <div class="flex flex-col min-w-0">
                  <span class="text-[11px] font-bold text-zinc-200 truncate leading-tight">{ch.name}</span>
                  <span class="text-[9px] text-zinc-500 mt-0.5">{formatSubs(ch.subscribers)} subscribers</span>
                </div>
              </div>
              <button 
                on:click={() => disconnectChannel(ch.channel_id, ch.name)}
                class="text-[9px] text-red-400 hover:bg-red-500/10 px-2 py-1 rounded transition-colors"
                title="Disconnect channel"
              >
                ✕
              </button>
            </div>
          {/each}
        </div>

        <button
          on:click={connectYouTube}
          disabled={connecting}
          class="w-full flex items-center justify-center gap-1.5 bg-zinc-800 hover:bg-zinc-700 text-zinc-200 text-xs font-bold py-2 rounded-xl border border-zinc-700/60 transition-all disabled:opacity-50"
        >
          ➕ Hubungkan Akun Lain
        </button>
      </div>
    {/if}
  {:else if ytStatus.configured}
    <!-- Not Connected -->
    <button
      on:click={connectYouTube}
      disabled={connecting}
      class="flex items-center gap-1.5 bg-red-600/10 border border-red-500/30 hover:bg-red-600/20 text-red-400 text-xs font-bold px-3.5 py-2 rounded-xl transition-all disabled:opacity-50"
    >
      {#if connecting}
        <span class="animate-pulse">⏳ Connecting...</span>
      {:else}
        ▶️ Hubungkan YouTube
      {/if}
    </button>
  {:else}
    <!-- Not Configured -->
    <span class="text-[10px] text-zinc-650" title="Set YOUTUBE_CLIENT_ID dan YOUTUBE_CLIENT_SECRET di .env">
      ▶️ YT not configured
    </span>
  {/if}
</div>
