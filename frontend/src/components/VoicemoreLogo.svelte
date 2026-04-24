<script lang="ts">
  import logo from '../lib/assets/voicemore-logo.png'

  type Props = {
    size?: number
    class?: string
  }
  let { size = 24, class: className = '' }: Props = $props()
</script>

<img
  src={logo}
  alt="Voicemore"
  width={size}
  height={size}
  class="voicemore-logo {className}"
  draggable={false}
/>

<style>
  .voicemore-logo {
    display: block;
    object-fit: contain;
    flex-shrink: 0;
  }
</style>
