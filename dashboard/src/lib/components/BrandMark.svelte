<script lang="ts">
	let { class: className = 'brand-mark' } = $props<{ class?: string }>();
</script>

<svg viewBox="0 0 100 100" class={className} fill="none" aria-hidden="true">
	<defs>
		<linearGradient id="harbour-left" x1="18" y1="12" x2="38" y2="66" gradientUnits="userSpaceOnUse">
			<stop offset="0%" stop-color="#ffffff" />
			<stop offset="100%" stop-color="#d4d4d8" />
		</linearGradient>
		<linearGradient id="harbour-fold" x1="20" y1="54" x2="48" y2="66" gradientUnits="userSpaceOnUse">
			<stop offset="0%" stop-color="#27272a" />
			<stop offset="100%" stop-color="#a1a1aa" />
		</linearGradient>
		<linearGradient id="harbour-ribbon" x1="22" y1="64" x2="78" y2="34" gradientUnits="userSpaceOnUse">
			<stop offset="0%" stop-color="#52525b" />
			<stop offset="48%" stop-color="#f4f4f5" />
			<stop offset="100%" stop-color="#a1a1aa" />
		</linearGradient>
		<linearGradient id="harbour-right" x1="63" y1="42" x2="82" y2="88" gradientUnits="userSpaceOnUse">
			<stop offset="0%" stop-color="#d4d4d8" />
			<stop offset="100%" stop-color="#71717a" />
		</linearGradient>
	</defs>

	<path d="M18 32C18 26.5 21.5 22.5 26 18.5L37 9V55C26 57.5 18 59.5 18 52V32Z" fill="url(#harbour-left)" />
	<path d="M18 52C18 62.5 26.5 69.5 39 67L48 62L37 54C26 56.5 18 58 18 52Z" fill="url(#harbour-fold)" />
	<path d="M63 45C74 42.5 82 40.5 82 48V68C82 73.5 78.5 77.5 74 81.5L63 91V45Z" fill="url(#harbour-right)" />
	<path d="M18 52C18 62 27 68 38.5 65.5C47.5 63.5 54 55 61 48.5C68 42 75 41.5 82 48C82 37.5 73.5 31.5 62 34.5C52.5 37 46 46 39 52.5C32 58.5 24 58.5 18 52Z" fill="url(#harbour-ribbon)" />
</svg>
