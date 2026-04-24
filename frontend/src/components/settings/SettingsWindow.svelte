<script lang="ts">
  import { currentPage } from '../../lib/stores/app'
  import { t } from '../../lib/i18n'
  import GeneralPage from './GeneralPage.svelte'
  import HistoryPage from './HistoryPage.svelte'
  import AboutPage from './AboutPage.svelte'
  import ASRPage from './ASRPage.svelte'
  import CorrectionPage from './CorrectionPage.svelte'
  import VoicemoreLogo from '../VoicemoreLogo.svelte'

  const navIds = ['general', 'asr', 'correction', 'history', 'about'] as const
  const navLabelKeys: Record<string, string> = {
    general: 'nav.home',
    asr: 'nav.asr',
    correction: 'nav.correction',
    history: 'nav.history',
    about: 'nav.about',
  }

  let page = $state('general')
  const unsubPage = currentPage.subscribe(p => { page = p })

  function navigate(id: string) {
    currentPage.set(id)
  }
</script>

<div class="settings-layout">
  <!-- Sidebar -->
  <nav class="sidebar">
    <div class="sidebar-header">
      <span class="sidebar-mark">
        <VoicemoreLogo size={24} />
      </span>
      <span class="app-name">{$t('app.sidebarBrand')}</span>
    </div>

    <div class="nav-items">
      {#each navIds as id}
        <button
          class="nav-item"
          class:active={page === id}
          onclick={() => navigate(id)}
        >
          <span class="nav-icon">
            {#if id === 'general'}
              <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round">
                <path d="M2.5 7.5L8 3l5.5 4.5"/>
                <path d="M4 6.5V13h3v-3.5h2V13h3V6.5"/>
              </svg>
            {:else if id === 'history'}
              <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round">
                <circle cx="8" cy="8" r="6"/>
                <polyline points="8,4.5 8,8 10.5,9.5"/>
              </svg>
            {:else if id === 'about'}
              <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round">
                <circle cx="8" cy="8" r="6"/>
                <path d="M8 7.5V11"/>
                <circle cx="8" cy="5.5" r="0.6" fill="currentColor" stroke="none"/>
              </svg>
            {:else if id === 'asr'}
              <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round">
                <path d="M8 1v6"/>
                <path d="M5.5 3.5C5.5 2.12 6.62 1 8 1s2.5 1.12 2.5 2.5v4c0 1.38-1.12 2.5-2.5 2.5S5.5 8.88 5.5 7.5"/>
                <path d="M3.5 6.5v1a4.5 4.5 0 009 0v-1"/>
                <path d="M8 12v3"/>
              </svg>
            {:else if id === 'correction'}
              <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round">
                <path d="M2 13h12"/>
                <path d="M4 3l4 10"/>
                <path d="M12 3L8 13"/>
                <path d="M5.5 7h5"/>
              </svg>
            {/if}
          </span>
          <span class="nav-label">{$t(navLabelKeys[id])}</span>
        </button>
      {/each}
    </div>
  </nav>

  <!-- Content -->
  <main class="content">
    {#if page === 'general'}
      <GeneralPage />
    {:else if page === 'asr'}
      <ASRPage />
    {:else if page === 'correction'}
      <CorrectionPage />
    {:else if page === 'history'}
      <HistoryPage />
    {:else if page === 'about'}
      <AboutPage />
    {/if}
  </main>
</div>

<style>
  .settings-layout {
    display: flex;
    height: 100vh;
    overflow: hidden;
  }

  .sidebar {
    width: var(--sidebar-width);
    display: flex;
    flex-direction: column;
    padding: var(--spacing-lg);
    padding-top: 40px;
    border-right: 1px solid var(--color-separator);
    -webkit-app-region: drag;
  }

  .sidebar-header {
    display: flex;
    align-items: center;
    gap: var(--spacing-sm);
    margin-bottom: var(--spacing-xl);
    -webkit-app-region: no-drag;
  }

  .sidebar-mark :global(img) {
    border-radius: 6px;
  }

  .app-name {
    font-weight: 600;
    font-size: var(--font-size-lg);
  }

  .nav-items {
    display: flex;
    flex-direction: column;
    gap: 2px;
    -webkit-app-region: no-drag;
  }

  .nav-item {
    display: flex;
    align-items: center;
    gap: var(--spacing-sm);
    padding: var(--spacing-sm) var(--spacing-md);
    border-radius: var(--radius-sm);
    border: none;
    background: transparent;
    cursor: pointer;
    font-size: var(--font-size-base);
    color: var(--color-secondary-label);
    transition: all var(--transition-fast);
    text-align: left;
    width: 100%;
    position: relative;
  }

  .nav-item:hover {
    background: rgba(0, 0, 0, 0.04);
    color: var(--color-label);
  }

  .nav-item.active {
    background: rgba(0, 122, 255, 0.08);
    color: var(--color-blue);
  }

  .nav-item.active::before {
    content: '';
    position: absolute;
    left: 0;
    top: 6px;
    bottom: 6px;
    width: 3px;
    border-radius: 2px;
    background: var(--color-blue);
  }

  .nav-icon {
    width: 20px;
    height: 16px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .nav-label {
    font-weight: 500;
  }

  .content {
    flex: 1;
    overflow-y: auto;
    padding: 20px;
  }
</style>
