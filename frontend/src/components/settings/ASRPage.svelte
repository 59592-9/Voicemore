<script lang="ts">
  import { Call } from '@wailsio/runtime'
  import { t } from '../../lib/i18n'
  import { asrEngine, asrModel } from '../../lib/stores/config'

  const engines = ['local', 'alibaba', 'volcengine', 'custom'] as const

  let selectedEngine = $state('local')
  let endpoint = $state('')
  let apiKey = $state('')
  let appKey = $state('')
  let region = $state('')
  let model = $state('')
  let testStatus = $state<'idle' | 'testing' | 'success' | 'failed'>('idle')
  let testMessage = $state('')

  const unsub = asrEngine.subscribe(v => { selectedEngine = v })

  const engineDefaults: Record<string, { endpoint: string; region?: string; model?: string }> = {
    volcengine: { endpoint: 'https://openspeech.bytedance.com', region: 'cn-beijing', model: 'volc.bigasr.auc' },
    alibaba: { endpoint: 'https://dashscope.aliyuncs.com', region: 'cn-beijing', model: 'qwen3-asr-flash' },
    custom: { endpoint: 'http://124.70.98.246:8108/yuque/v1/wave/asr', model: 'paraformer' },
  }

  async function loadConfig() {
    try {
      const eng: any = await Call.ByName('voicemore/services.ConfigService.GetASREngine')
      if (eng) {
        selectedEngine = eng
        asrEngine.set(eng)
      }
    } catch {}
    if (selectedEngine !== 'local') {
      await loadBackendConfig(selectedEngine)
    }
  }
  loadConfig()

  async function loadBackendConfig(name: string) {
    try {
      const cfg: any = await Call.ByName('voicemore/services.ConfigService.GetASRConfig', name)
      const defaults = engineDefaults[name]
      if (cfg) {
        endpoint = cfg.endpoint || defaults?.endpoint || ''
        apiKey = cfg.apiKey || ''
        appKey = cfg.appKey || ''
        region = cfg.region || defaults?.region || ''
        model = cfg.model || defaults?.model || ''
      } else {
        endpoint = defaults?.endpoint || ''
        apiKey = ''
        appKey = ''
        region = defaults?.region || ''
        model = defaults?.model || ''
      }
      asrModel.set(model)
    } catch {}
  }

  async function selectEngine(eng: string) {
    selectedEngine = eng
    testStatus = 'idle'
    testMessage = ''

    if (eng !== 'local') {
      await loadBackendConfig(eng)
      // Pre-fill default endpoint for custom
      const defaults = engineDefaults[eng]
      if (defaults) {
        if (!endpoint) endpoint = defaults.endpoint
        if (!region && defaults.region) region = defaults.region
        if (!model && defaults.model) model = defaults.model
      }
    }

    if (eng === 'local' || endpoint) {
      // Has config, switch immediately
      asrEngine.set(eng)
      try {
        await Call.ByName('voicemore/services.ConfigService.SetASREngine', eng)
      } catch {}
      if (eng !== 'local') {
        await saveConfig()
      }
    }
    // If cloud engine with no endpoint: only show form, don't switch yet
  }

  async function saveConfig() {
    try {
      await Call.ByName('voicemore/services.ConfigService.SetASRConfig', selectedEngine, {
        endpoint, apiKey, appKey, region, model,
      })
      // Once endpoint is configured, activate the engine
      if (endpoint) {
        asrEngine.set(selectedEngine)
        await Call.ByName('voicemore/services.ConfigService.SetASREngine', selectedEngine)
      }
    } catch {}
  }

  async function selectModel(m: string) {
    model = m
    asrModel.set(m)
    await saveConfig()
  }

  async function testConnection() {
    testStatus = 'testing'
    testMessage = ''
    await saveConfig()
    try {
      const result: any = await Call.ByName('voicemore/services.ConfigService.TestASRConnection', selectedEngine)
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
    <h1>{$t('asr.title')}</h1>
  </div>

  <div class="section">
    <div class="setting-row">
      <span class="setting-label">{$t('asr.engine')}</span>
    </div>
    <div class="engine-grid">
      {#each engines as eng}
        <button
          class="engine-card"
          class:active={selectedEngine === eng}
          onclick={() => selectEngine(eng)}
        >
          {$t(`asr.${eng}`)}
        </button>
      {/each}
    </div>
  </div>

  {#if selectedEngine !== 'local'}
  <div class="section">
    {#if selectedEngine !== 'local' && !endpoint}
    <div class="hint">{$t('asr.notConfigured')}</div>
    {/if}
    {#if selectedEngine === 'custom'}
    <div class="form-group">
      <label class="form-label">{$t('asr.model')}</label>
      <div class="model-grid">
        <button class="model-card" class:active={!model || model === 'paraformer'} onclick={() => selectModel('paraformer')}>
          {$t('asr.modelParaformer')}
        </button>
        <button class="model-card" class:active={model === 'qwen3asr'} onclick={() => selectModel('qwen3asr')}>
          {$t('asr.modelQwen3asr')}
        </button>
      </div>
    </div>
    {/if}
    <div class="form-group">
      <label class="form-label">{$t('asr.endpoint')}</label>
      <input class="form-input" type="text" bind:value={endpoint} onblur={saveConfig} placeholder="https://..." />
    </div>
    {#if selectedEngine !== 'custom'}
    <div class="form-group">
      <label class="form-label">{$t('asr.apiKey')}</label>
      <input class="form-input" type="password" bind:value={apiKey} onblur={saveConfig} placeholder="sk-..." />
    </div>
    {/if}
    {#if selectedEngine === 'alibaba' || selectedEngine === 'volcengine'}
    <div class="form-group">
      <label class="form-label">{$t('asr.region')}</label>
      <input class="form-input" type="text" bind:value={region} onblur={saveConfig} />
    </div>
    {/if}
    <div class="test-row">
      <button class="test-btn" class:success={testStatus === 'success'} class:failed={testStatus === 'failed'} onclick={testConnection} disabled={testStatus === 'testing'}>
        {#if testStatus === 'testing'}{$t('asr.testing')}{:else if testStatus === 'success'}{$t('asr.testSuccess')}{:else if testStatus === 'failed'}{$t('asr.testFailed')}{:else}{$t('asr.test')}{/if}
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
  .setting-row { margin-bottom: var(--spacing-md); }
  .setting-label { font-size: var(--font-size-base); font-weight: 500; }
  .engine-grid { display: grid; grid-template-columns: 1fr 1fr; gap: var(--spacing-sm); }
  .engine-card { padding: var(--spacing-md); border: 1.5px solid var(--color-separator); border-radius: var(--radius-sm); background: var(--color-bg-secondary); cursor: pointer; font-size: var(--font-size-sm); font-weight: 500; color: var(--color-label); transition: all var(--transition-fast); text-align: center; }
  .engine-card:hover { border-color: var(--color-blue); }
  .engine-card.active { border-color: var(--color-blue); background: rgba(0, 122, 255, 0.06); color: var(--color-blue); }
  .model-grid { display: grid; grid-template-columns: 1fr 1fr; gap: var(--spacing-sm); }
  .model-card { padding: 8px var(--spacing-md); border: 1.5px solid var(--color-separator); border-radius: var(--radius-sm); background: var(--color-bg-secondary); cursor: pointer; font-size: var(--font-size-xs); font-weight: 500; color: var(--color-label); transition: all var(--transition-fast); text-align: center; }
  .model-card:hover { border-color: var(--color-blue); }
  .model-card.active { border-color: var(--color-blue); background: rgba(0, 122, 255, 0.06); color: var(--color-blue); }
  .form-group { margin-bottom: var(--spacing-md); }
  .form-label { display: block; font-size: var(--font-size-sm); font-weight: 500; color: var(--color-secondary-label); margin-bottom: 4px; }
  .form-input { width: 100%; padding: 8px 12px; border: 1px solid var(--color-separator); border-radius: var(--radius-sm); background: var(--color-bg-secondary); font-size: var(--font-size-sm); color: var(--color-label); outline: none; box-sizing: border-box; }
  .form-input:focus { border-color: var(--color-blue); }
  .test-row { display: flex; align-items: center; gap: var(--spacing-sm); }
  .test-btn { padding: 8px 20px; border: none; border-radius: var(--radius-sm); background: var(--color-blue); color: white; font-size: var(--font-size-sm); font-weight: 500; cursor: pointer; transition: all var(--transition-fast); }
  .test-btn:hover { opacity: 0.85; }
  .test-btn:disabled { opacity: 0.5; cursor: not-allowed; }
  .test-btn.success { background: var(--color-green); }
  .test-btn.failed { background: var(--color-red); }
  .test-message { font-size: var(--font-size-xs); color: var(--color-secondary-label); max-width: 300px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .test-message.success { color: var(--color-green); }
  .test-message.failed { color: var(--color-red); }
  .hint { font-size: var(--font-size-xs); color: var(--color-orange, #e67e22); margin-bottom: var(--spacing-md); padding: 8px 12px; background: rgba(230, 126, 34, 0.08); border-radius: var(--radius-sm); }
</style>
