<script lang="ts">
  import { Call } from '@wailsio/runtime'
  import ToggleSwitch from '../shared/ToggleSwitch.svelte'
  import { t } from '../../lib/i18n'
  import { correctionConfig, type CorrectionConfig } from '../../lib/stores/config'

  const providers = ['vllm', 'alibaba', 'volcengine'] as const

  const providerDefaults: Record<string, { endpoint: string; model: string }> = {
    vllm: { endpoint: 'http://124.70.98.246:30015/v1', model: 'qwen3-4b-correct' },
    alibaba: { endpoint: 'https://dashscope.aliyuncs.com/compatible-mode/v1', model: 'qwen-plus' },
    volcengine: { endpoint: 'https://ark.cn-beijing.volces.com/api/v3', model: 'doubao-1.5-pro-32k' },
  }

  let enabled = $state(false)
  let provider = $state<string>('vllm')
  let endpoint = $state(providerDefaults.vllm.endpoint)
  let apiKey = $state('')
  let model = $state(providerDefaults.vllm.model)
  let timeoutMs = $state(3000)
  let enableThinking = $state(false)
  let testStatus = $state<'idle' | 'testing' | 'success' | 'failed'>('idle')
  let testMessage = $state('')
  let providerApiKeys: Record<string, string> = {}

  async function loadConfig() {
    try {
      const cfg: any = await Call.ByName('voicemore/services.ConfigService.GetCorrection')
      if (cfg) {
        enabled = cfg.enabled || false
        provider = cfg.provider || 'vllm'
        endpoint = cfg.endpoint || providerDefaults[provider]?.endpoint || ''
        model = cfg.model || providerDefaults[provider]?.model || ''
        timeoutMs = cfg.timeoutMs || 3000
        enableThinking = cfg.enableThinking || false
        providerApiKeys = cfg.providerApiKeys || {}
        if (cfg.apiKey && !providerApiKeys[provider]) {
          providerApiKeys[provider] = cfg.apiKey
        }
        apiKey = providerApiKeys[provider] || ''
        correctionConfig.set(cfg)
      }
    } catch {}
  }
  loadConfig()

  async function saveConfig() {
    if (provider !== 'vllm') {
      providerApiKeys[provider] = apiKey
    }
    const cfg: CorrectionConfig = { enabled, provider, endpoint, apiKey, model, timeoutMs, enableThinking, providerApiKeys }
    correctionConfig.set(cfg)
    try {
      await Call.ByName('voicemore/services.ConfigService.SetCorrection', cfg)
    } catch {}
  }

  function onEnabledChange(checked: boolean) {
    enabled = checked
    saveConfig()
  }

  function onThinkingChange(checked: boolean) {
    enableThinking = checked
    saveConfig()
  }

  function selectProvider(p: string) {
    if (provider !== 'vllm') {
      providerApiKeys[provider] = apiKey
    }
    provider = p
    const defaults = providerDefaults[p]
    if (defaults) {
      endpoint = defaults.endpoint
      model = defaults.model
    }
    apiKey = providerApiKeys[p] || ''
    saveConfig()
  }

  async function testConnection() {
    testStatus = 'testing'
    testMessage = ''
    await saveConfig()
    try {
      const result: any = await Call.ByName('voicemore/services.ConfigService.TestCorrection')
      if (result && result.success) {
        testStatus = 'success'
        testMessage = result.text || ''
      } else {
        testStatus = 'failed'
        testMessage = result?.error || ''
      }
    } catch (e: any) {
      testStatus = 'failed'
      testMessage = e?.message || 'Unknown error'
    }
    setTimeout(() => { testStatus = 'idle'; testMessage = '' }, 4000)
  }
</script>

<div class="page">
  <div class="header">
    <h1>{$t('correction.title')}</h1>
  </div>

  <div class="section">
    <div class="setting-row">
      <div class="setting-info">
        <span class="setting-label">{$t('correction.enabled')}</span>
        <span class="setting-desc">{$t('correction.enabledDesc')}</span>
      </div>
      <ToggleSwitch checked={enabled} onchange={onEnabledChange} />
    </div>
  </div>

  {#if enabled}
  <div class="section">
    <div class="setting-row" style="margin-bottom: var(--spacing-md);">
      <span class="setting-label">{$t('correction.provider')}</span>
    </div>
    <div class="provider-grid">
      {#each providers as p}
        <button
          class="provider-card"
          class:active={provider === p}
          onclick={() => selectProvider(p)}
        >
          {$t(`correction.${p}`)}
        </button>
      {/each}
    </div>
  </div>

  <div class="section">
    <div class="form-group">
      <label class="form-label">{$t('correction.endpoint')}</label>
      <input class="form-input" type="text" bind:value={endpoint} onblur={saveConfig} placeholder={providerDefaults[provider]?.endpoint || 'https://...'} />
    </div>
    {#if provider !== 'vllm'}
    <div class="form-group">
      <label class="form-label">{$t('correction.apiKey')}</label>
      <input class="form-input" type="password" bind:value={apiKey} onblur={saveConfig} placeholder="sk-..." />
    </div>
    {/if}
    <div class="form-group">
      <label class="form-label">{$t('correction.model')}</label>
      <input class="form-input" type="text" bind:value={model} onblur={saveConfig} placeholder={providerDefaults[provider]?.model || ''} />
    </div>
    <div class="form-group">
      <label class="form-label">{$t('correction.timeout')}</label>
      <input class="form-input" type="number" bind:value={timeoutMs} onblur={saveConfig} min="500" max="30000" step="500" />
    </div>
    <div class="setting-row">
      <div class="setting-info">
        <span class="setting-label">{$t('correction.enableThinking')}</span>
        <span class="setting-desc">{$t('correction.enableThinkingDesc')}</span>
      </div>
      <ToggleSwitch checked={enableThinking} onchange={onThinkingChange} />
    </div>
    <div class="test-row">
      <button class="test-btn" class:success={testStatus === 'success'} class:failed={testStatus === 'failed'} onclick={testConnection} disabled={testStatus === 'testing'}>
        {#if testStatus === 'testing'}{$t('correction.testing')}{:else if testStatus === 'success'}{$t('correction.testSuccess')}{:else if testStatus === 'failed'}{$t('correction.testFailed')}{:else}{$t('correction.test')}{/if}
      </button>
      {#if testMessage}
      <span class="test-message" class:success={testStatus === 'success'} class:failed={testStatus === 'failed'}>{testMessage}</span>
      {/if}
    </div>
  </div>
  {/if}
</div>

<style>
  .header { margin-bottom: var(--spacing-xl); }
  .header h1 { font-size: 22px; font-weight: 700; }
  .section { background: var(--color-bg-grouped-secondary); border-radius: var(--radius-md); padding: var(--spacing-lg); margin-bottom: var(--spacing-md); }
  .setting-row { display: flex; align-items: center; justify-content: space-between; padding: var(--spacing-xs) 0; }
  .setting-info { display: flex; flex-direction: column; gap: 2px; }
  .setting-label { font-size: var(--font-size-base); font-weight: 500; }
  .setting-desc { font-size: var(--font-size-xs); color: var(--color-tertiary-label); }
  .provider-grid { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: var(--spacing-sm); }
  .provider-card { padding: var(--spacing-md); border: 1.5px solid var(--color-separator); border-radius: var(--radius-sm); background: var(--color-bg-secondary); cursor: pointer; font-size: var(--font-size-sm); font-weight: 500; color: var(--color-label); transition: all var(--transition-fast); text-align: center; }
  .provider-card:hover { border-color: var(--color-blue); }
  .provider-card.active { border-color: var(--color-blue); background: rgba(0, 122, 255, 0.06); color: var(--color-blue); }
  .form-group { margin-bottom: var(--spacing-md); }
  .form-label { display: block; font-size: var(--font-size-sm); font-weight: 500; color: var(--color-secondary-label); margin-bottom: 4px; }
  .form-input { width: 100%; padding: 8px 12px; border: 1px solid var(--color-separator); border-radius: var(--radius-sm); background: var(--color-bg-secondary); font-size: var(--font-size-sm); color: var(--color-label); outline: none; box-sizing: border-box; }
  .form-input:focus { border-color: var(--color-blue); }
  .test-row { display: flex; align-items: center; gap: var(--spacing-sm); margin-top: var(--spacing-md); }
  .test-btn { padding: 8px 20px; border: none; border-radius: var(--radius-sm); background: var(--color-blue); color: white; font-size: var(--font-size-sm); font-weight: 500; cursor: pointer; transition: all var(--transition-fast); }
  .test-btn:hover { opacity: 0.85; }
  .test-btn:disabled { opacity: 0.5; cursor: not-allowed; }
  .test-btn.success { background: var(--color-green); }
  .test-btn.failed { background: var(--color-red); }
  .test-message { font-size: var(--font-size-xs); color: var(--color-secondary-label); max-width: 300px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .test-message.success { color: var(--color-green); }
  .test-message.failed { color: var(--color-red); }
</style>
