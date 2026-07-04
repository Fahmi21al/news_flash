<script lang="ts">
  import Step1 from './components/Step1.svelte';
  import Step2 from './components/Step2.svelte';
  import Step3 from './components/Step3.svelte';
  import Step4 from './components/Step4.svelte';
  import YouTubeStatus from './components/YouTubeStatus.svelte';
  import SchedulerPage from './components/SchedulerPage.svelte';
  import MultiStep1 from './components/MultiStep1.svelte';
  import MultiStep2 from './components/MultiStep2.svelte';
  import MultiStep3 from './components/MultiStep3.svelte';
  import MultiStep4 from './components/MultiStep4.svelte';
  import MultiStep5 from './components/MultiStep5.svelte';
  import SettingsPage from './components/SettingsPage.svelte';
  import TrendDashboard from './components/TrendDashboard.svelte';
  import SosmedStep from './components/SosmedStep.svelte';
  import SportsStudioPage from './components/SportsStudioPage.svelte';
  import ContentCloner from './components/ContentCloner.svelte';
  import './app.css';

  let ytConnected = false;

  // ── Social Media Mode (intercepts Step 1 when sosmed URL detected) ──
  let isSocialMode = false;
  let socialUrl = '';
  let socialPlatform = '';

  function handleSocialMediaDetected(event) {
    socialUrl = event.detail.url;
    socialPlatform = event.detail.platform;
    isSocialMode = true;
    currentStep = 1; // stay at step 1 visually but show SosmedStep
  }

  function handleSocialBack() {
    isSocialMode = false;
    socialUrl = '';
    socialPlatform = '';
  }

  // ── Tab navigation ──
  let activeTab: 'manual' | 'scheduler' | 'multinews' | 'settings' | 'trends' | 'sports' | 'duplicator' = 'manual';

  // ── Manual Studio state ──
  let currentStep = 1;
  let projectData = {
    article: null,
    aiData: null,
    newsImageUrl: null,
    slides: [],
    sourceName: '',
    backsoundUrl: '',
    backsoundVolume: 0.33,
  };

  function handleNextStep1(event) {
    projectData.article = event.detail.article;
    projectData.newsImageUrl = event.detail.article?.image_url || null;
    projectData.sourceName = event.detail.article?.source_name || '';
    currentStep = 2;
  }

  function handleNextStep2(event) {
    projectData.aiData = event.detail.scriptData;
    projectData.newsImageUrl = event.detail.newsImageUrl;
    currentStep = 3;
  }

  function handleNextStep3(event) {
    projectData.slides = event.detail.slides;
    projectData.backsoundUrl = event.detail.backsoundUrl || '';
    projectData.backsoundVolume = event.detail.backsoundVolume ?? 0.33;
    currentStep = 4;
  }

  function handlePrevStep() {
    if (currentStep > 1) currentStep--;
  }

  function handleReset() {
    projectData = { article: null, aiData: null, newsImageUrl: null, slides: [], sourceName: '', backsoundUrl: '', backsoundVolume: 0.33 };
    currentStep = 1;
  }

  function handleSendToStudio(event) {
    projectData.aiData = event.detail.script;
    projectData.newsImageUrl = null;
    projectData.sourceName = 'Duplikasi Struktur';
    projectData.article = {
      title: event.detail.script.title,
      category: 'Nasional',
      source_name: 'Duplikasi Struktur',
      url: '',
      image_url: ''
    };
    currentStep = 3;
    activeTab = 'manual';
  }

  // ── Multi-Berita Flash News state ──
  let multiStep = 1;
  let multiSelectedArticles: any[] = [];
  let multiProcessedArticles: any[] = [];
  let multiRenderedArticles: any[] = [];

  function handleMultiStep1Next(event) {
    multiSelectedArticles = event.detail.articles;
    multiStep = 2;
  }

  function handleMultiStep2Next(event) {
    multiSelectedArticles = event.detail.articles;
    multiStep = 3;
  }

  function handleMultiStep3Next(event) {
    multiProcessedArticles = event.detail.processedArticles;
    multiStep = 4;
  }

  function handleMultiStep4Next(event) {
    multiRenderedArticles = event.detail.renderedArticles;
    multiStep = 5;
  }

  function handleMultiPrev() {
    if (multiStep > 1) multiStep--;
  }

  function handleMultiReset() {
    multiStep = 1;
    multiSelectedArticles = [];
    multiProcessedArticles = [];
    multiRenderedArticles = [];
  }
</script>

<main class="min-h-screen bg-zinc-950 text-zinc-100 font-sans selection:bg-indigo-500/30 p-4 md:p-8">
  <div class="max-w-5xl mx-auto">
    <header class="mb-6 flex items-center justify-between">
      <div class="flex items-center gap-3">
        <div class="w-10 h-10 bg-indigo-600 rounded-xl flex items-center justify-center shadow-lg">
          🎬
        </div>
        <div>
          <h1 class="font-bold text-lg md:text-xl tracking-tight">Flash News Video Production</h1>
          <p class="text-xs text-zinc-500 uppercase tracking-widest font-medium">Automated Shorts Generator</p>
        </div>
      </div>
      <div class="flex items-center gap-4">
        <YouTubeStatus bind:connected={ytConnected} />
        {#if activeTab === 'manual'}
          <div class="flex items-center gap-2 text-xs font-bold text-zinc-500">
            <div class="flex gap-1.5">
              {#each [1, 2, 3, 4] as step}
                <div class={`h-2 rounded-full ${currentStep >= step ? 'bg-indigo-500 w-6' : 'bg-zinc-800 w-2'} transition-all`}></div>
              {/each}
            </div>
            <span class="ml-2">Step {currentStep}/4</span>
          </div>
        {:else if activeTab === 'multinews'}
          <div class="flex items-center gap-2 text-xs font-bold text-zinc-500">
            <div class="flex gap-1.5">
              {#each [1, 2, 3, 4, 5] as step}
                <div class={`h-2 rounded-full ${multiStep >= step ? 'bg-rose-500 w-6' : 'bg-zinc-800 w-2'} transition-all`}></div>
              {/each}
            </div>
            <span class="ml-2">Step {multiStep}/5</span>
          </div>
        {/if}
      </div>
    </header>

    <!-- Tab Navigation -->
    <nav class="flex gap-1 mb-6 bg-zinc-900 border border-zinc-800 rounded-xl p-1 overflow-x-auto">
      <button
        on:click={() => activeTab = 'manual'}
        class="flex-1 min-w-max py-2.5 px-4 rounded-lg text-sm font-bold transition-all {activeTab === 'manual' ? 'bg-indigo-600 text-white shadow-lg shadow-indigo-500/20' : 'text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800'}">
        🎬 Manual Studio
      </button>
      <button
        on:click={() => activeTab = 'multinews'}
        class="flex-1 min-w-max py-2.5 px-4 rounded-lg text-sm font-bold transition-all {activeTab === 'multinews' ? 'bg-gradient-to-r from-rose-600 to-orange-600 text-white shadow-lg shadow-rose-500/20' : 'text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800'}">
        🗞️ Multi-Berita
      </button>
      <button
        on:click={() => activeTab = 'scheduler'}
        class="flex-1 min-w-max py-2.5 px-4 rounded-lg text-sm font-bold transition-all {activeTab === 'scheduler' ? 'bg-indigo-600 text-white shadow-lg shadow-indigo-500/20' : 'text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800'}">
        ⏰ Auto Scheduler
      </button>
      <button
        on:click={() => activeTab = 'trends'}
        class="flex-1 min-w-max py-2.5 px-4 rounded-lg text-sm font-bold transition-all {activeTab === 'trends' ? 'bg-gradient-to-r from-emerald-600 to-teal-600 text-white shadow-lg shadow-emerald-500/20' : 'text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800'}">
        📊 Trend Monitor
      </button>
      <button
        on:click={() => activeTab = 'sports'}
        class="flex-1 min-w-max py-2.5 px-4 rounded-lg text-sm font-bold transition-all {activeTab === 'sports' ? 'bg-gradient-to-r from-violet-600 to-fuchsia-600 text-white shadow-lg shadow-violet-500/20' : 'text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800'}">
        ⚽ Sports Studio
      </button>
      <button
        on:click={() => activeTab = 'duplicator'}
        class="flex-1 min-w-max py-2.5 px-4 rounded-lg text-sm font-bold transition-all {activeTab === 'duplicator' ? 'bg-gradient-to-r from-purple-600 to-indigo-600 text-white shadow-lg shadow-purple-500/20' : 'text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800'}">
        🧬 Clone Struktur
      </button>
      <button
        on:click={() => activeTab = 'settings'}
        class="py-2.5 px-4 rounded-lg text-sm font-bold transition-all {activeTab === 'settings' ? 'bg-zinc-700 text-white shadow-lg' : 'text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800'}">
        ⚙️
      </button>
    </nav>

    <!-- Content -->
    {#if activeTab === 'manual'}
      {#if isSocialMode}
        <!-- Social Media Video Mode — bypasses Step 2/3/4 AI flow -->
        <SosmedStep
          socialUrl={socialUrl}
          socialPlatform={socialPlatform}
          on:back={handleSocialBack}
        />
      {:else if currentStep === 1}
        <Step1
          on:next={handleNextStep1}
          on:social-media-detected={handleSocialMediaDetected}
          selectedArticle={projectData.article}
        />
      {/if}
      {#if currentStep === 2}
        <Step2 on:next={handleNextStep2} on:prev={handlePrevStep} article={projectData.article} />
      {/if}
      {#if currentStep === 3}
        <Step3 on:next={handleNextStep3} on:prev={handlePrevStep} article={projectData.article} aiData={projectData.aiData} newsImageUrl={projectData.newsImageUrl} />
      {/if}
      {#if currentStep === 4}
        <Step4 on:prev={handlePrevStep} on:reset={handleReset} aiData={projectData.aiData} slides={projectData.slides} sourceName={projectData.sourceName} article={projectData.article} {ytConnected} backsoundUrl={projectData.backsoundUrl} backsoundVolume={projectData.backsoundVolume} />
      {/if}

    {:else if activeTab === 'multinews'}
      {#if multiStep === 1}
        <MultiStep1 on:next={handleMultiStep1Next} />
      {/if}
      {#if multiStep === 2}
        <MultiStep2
          on:next={handleMultiStep2Next}
          on:prev={handleMultiPrev}
          articles={multiSelectedArticles}
        />
      {/if}
      {#if multiStep === 3}
        <MultiStep3
          on:next={handleMultiStep3Next}
          on:prev={handleMultiPrev}
          articles={multiSelectedArticles}
        />
      {/if}
      {#if multiStep === 4}
        <MultiStep4
          on:next={handleMultiStep4Next}
          on:prev={handleMultiPrev}
          processedArticles={multiProcessedArticles}
        />
      {/if}
      {#if multiStep === 5}
        <MultiStep5
          on:prev={handleMultiPrev}
          on:reset={handleMultiReset}
          renderedArticles={multiRenderedArticles}
          {ytConnected}
        />
      {/if}

    {:else if activeTab === 'scheduler'}
      <SchedulerPage />

    {:else if activeTab === 'trends'}
      <TrendDashboard />

    {:else if activeTab === 'sports'}
      <SportsStudioPage />

    {:else if activeTab === 'duplicator'}
      <ContentCloner on:sendToStudio={handleSendToStudio} />

    {:else if activeTab === 'settings'}
      <SettingsPage />
    {/if}
  </div>
</main>
