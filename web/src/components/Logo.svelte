<!-- Logo Spool : un disque vert, un bouton lecture et une bobine dont le fil s'enroule (trois arcs). -->
<script>
  let { size = 32 } = $props();
</script>

<svg viewBox="0 0 128 128" width={size} height={size} role="img" aria-label="Spool">
  <defs>
    <mask id="spool-icon-mask">
      <rect width="128" height="128" fill="white" />
      <circle cx="64" cy="64" r="38" fill="none" stroke="black" stroke-width="11" stroke-linecap="round" stroke-dasharray="34 45.59" transform="rotate(34 64 64)" />
      <polygon points="56,50 56,78 80,64" fill="black" stroke="black" stroke-width="4" stroke-linejoin="round" />
    </mask>
  </defs>
  <circle cx="64" cy="64" r="60" fill="#1ed760" mask="url(#spool-icon-mask)" />
</svg>
