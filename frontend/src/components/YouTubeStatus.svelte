<script lang="ts">
  import { onMount, createEventDispatcher } from 'svelte';
  import { API_BASE } from '../lib/api';
  
  const dispatch = createEventDispatcher();
  
  let ytStatus = { configured: false, authenticated: false };
  let channelInfo = null;
  let loading = true;
  let connecting = false;

  export let connected = false;

  onMount(async () => {
    await checkYouTubeStatus();
  });

  async function checkYouTubeStatus() {
    loading = true;
    try {
      const res = await fetch(`${API_BASE}/youtube/status`);
      ytStatus = await res.json();

      if (ytStatus.authenticated) {
        // Fetch channel info
        try {
          const chRes = await fetch(`${API_BASE}/youtube/channel-info`);
          if (chRes.ok) {
            channelInfo = await chRes.json();
            connected = true;
            dispatch('statusChange', { connected: true });
          }
        } catch (e) {
          console.log('Channel info fetch failed:', e);
        }
      }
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
        const pollInterval = setInterval(async () => {
          const statusRes = await fetch(`${API_BASE}/youtube/status`);
          const status = await statusRes.json();
          if (status.authenticated) {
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
    } catch (e) {
      alert('Gagal connect YouTube: ' + e.message);
      connecting = false;
    }
  }

  async function disconnectYouTube() {
    if (!confirm('Disconnect YouTube account?')) return;
    try {
      await fetch(`${API_BASE}/youtube/disconnect`, { method: 'DELETE' });
      channelInfo = null;
      ytStatus.authenticated = false;
      connected = false;
      dispatch('statusChange', { connected: false });
    } catch (e) {
      alert('Gagal disconnect: ' + e.message);
    }
  }

  function formatSubs(count) {
    if (!count) return '';
    if (count >= 1000000) return `${(count / 1000000).toFixed(1)}M`;
    if (count >= 1000) return `${(count / 1000).toFixed(1)}K`;
    return count.toString();
  }
</script>

<div class="yt-status">
  {#if loading}
    <div class="flex items-center gap-2 text-xs text-zinc-500">
      <span class="animate-pulse">⏳</span>
    </div>
  {:else if channelInfo}
    <!-- Connected State -->
    <div class="flex items-center gap-2">
      <div class="relative group">
        <div class="flex items-center gap-2 bg-zinc-800/80 border border-zinc-700 rounded-lg px-3 py-1.5 cursor-pointer hover:border-red-500/50 transition-all">
          {#if channelInfo.thumbnail}
            <img 
              src={channelInfo.thumbnail} 
              alt={channelInfo.name}
              class="w-6 h-6 rounded-full ring-2 ring-red-500/50"
            />
          {:else}
            <div class="w-6 h-6 rounded-full bg-red-600 flex items-center justify-center text-[10px] font-bold">
              ▶️
            </div>
          {/if}
          <div class="flex flex-col">
            <span class="text-[11px] font-bold text-zinc-200 leading-none">{channelInfo.name}</span>
            {#if channelInfo.subscribers}
              <span class="text-[9px] text-zinc-500 leading-none mt-0.5">{formatSubs(channelInfo.subscribers)} subscribers</span>
            {/if}
          </div>
          <div class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse" title="Connected"></div>
        </div>

        <!-- Dropdown on hover -->
        <div class="absolute right-0 top-full mt-1 bg-zinc-900 border border-zinc-700 rounded-lg shadow-xl p-2 opacity-0 invisible group-hover:opacity-100 group-hover:visible transition-all z-50 min-w-[160px]">
          <button 
            on:click={disconnectYouTube}
            class="w-full text-left text-xs text-red-400 hover:bg-red-500/10 px-3 py-1.5 rounded-md transition-colors">
            🔌 Disconnect
          </button>
        </div>
      </div>
    </div>
  {:else if ytStatus.configured}
    <!-- Not Connected -->
    <button
      on:click={connectYouTube}
      disabled={connecting}
      class="flex items-center gap-1.5 bg-red-600/20 border border-red-500/40 hover:bg-red-600/30 text-red-400 text-[11px] font-bold px-3 py-1.5 rounded-lg transition-all disabled:opacity-50">
      {#if connecting}
        <span class="animate-pulse">⏳ Connecting...</span>
      {:else}
        ▶️ Connect YouTube
      {/if}
    </button>
  {:else}
    <!-- Not Configured -->
    <span class="text-[10px] text-zinc-600" title="Set YOUTUBE_CLIENT_ID dan YOUTUBE_CLIENT_SECRET di .env">
      ▶️ YT not configured
    </span>
  {/if}
</div>
