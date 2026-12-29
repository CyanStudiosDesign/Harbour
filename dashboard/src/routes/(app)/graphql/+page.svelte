<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '$lib/components/Icon.svelte';
	import { api } from '$lib/api';
	import type { ProjectConfig } from '$lib/types';

	let config = $state<ProjectConfig | null>(null);
	let collections = $state<string[]>([]);
	let loading = $state(true);
	let saving = $state(false);
	let message = $state('');
	let error = $state('');

	onMount(async () => {
		try {
			const [value, tables] = await Promise.all([api.projectConfig(), api.getTables()]);
			config = value;
			collections = tables;
			for (const table of tables) config.api.collections[table] ??= { rest: true, graphql: false, fields: [] };
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unable to load GraphQL configuration';
		} finally {
			loading = false;
		}
	});

	async function save() {
		if (!config) return;
		saving = true;
		message = '';
		error = '';
		try {
			config = await api.saveProjectConfig(config);
			message = 'GraphQL configuration saved.';
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unable to save GraphQL configuration';
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>GraphQL API · Harbour</title></svelte:head>

<div class="page-container graphql-page">
	<header class="page-header">
		<div>
			<p class="eyebrow">External applications</p>
			<h1 class="page-title mt-2">GraphQL API</h1>
			<p class="page-description">Expose selected Harbour collections to your frontend apps through one typed endpoint.</p>
		</div>
		<Icon name="code" class="h-5 w-5 text-gray-500" />
	</header>

	{#if loading}
		<p class="empty">Loading GraphQL configuration…</p>
	{:else if error}
		<p class="notice error" role="alert">{error}</p>
	{:else if config}
		{#if message}<p class="notice success" role="status">{message}</p>{/if}
		<section class="panel setup-card">
			<div class="panel-heading"><div><h2>Endpoint</h2><p>Use this URL from your external frontend application.</p></div><span class:enabled={config.api.graphql.enabled} class="status">{config.api.graphql.enabled ? 'Enabled' : 'Disabled'}</span></div>
			<div class="endpoint-row"><code>{config.api.graphql.path || '/graphql'}</code><label><input type="checkbox" role="switch" bind:checked={config.api.graphql.enabled} /> Enable GraphQL</label></div>
			<pre>query Notes {`{`} notes {`{`} id title created_at {`}`}{`}`}</pre>
		</section>

		<section class="panel collection-card">
			<div class="panel-heading"><div><h2>Exposed collections</h2><p>Harbour permissions still control what each caller can read or change.</p></div><span class="badge">{collections.filter((name) => config?.api.collections[name]?.graphql).length} enabled</span></div>
			<div class="collection-list">{#each collections as name}<div class="collection-row"><div><strong>{name}</strong><span>GraphQL field: <code>{name}</code></span></div><label><input type="checkbox" bind:checked={config.api.collections[name].graphql} /> Expose</label></div>{/each}</div>
		</section>
		<div class="save-row"><span>{message}</span><button class="btn primary" disabled={saving} onclick={save}>{saving ? 'Saving…' : 'Save GraphQL Configuration'}</button></div>
	{/if}
</div>

<style>
	.graphql-page { max-width: 980px; }
	.setup-card, .collection-card { margin-bottom: 20px; }
	.panel-heading p { margin-top: 5px; color: var(--secondary); font-size: var(--text-xs); }
	.status { border-radius: 999px; background: var(--surface); color: var(--secondary); padding: 5px 10px; font-size: var(--text-xs); }
	.status.enabled { background: color-mix(in srgb, var(--success) 14%, transparent); color: var(--success); }
	.endpoint-row { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 20px 24px; border-top: 1px solid var(--separator); }
	.endpoint-row code, pre { font-family: var(--font-mono); font-size: var(--text-xs); }
	.endpoint-row code { padding: 9px 12px; border-radius: 8px; background: var(--canvas); }
	.endpoint-row label, .collection-row label { display: inline-flex; align-items: center; gap: 8px; font-size: var(--text-xs); }
	.setup-card pre { margin: 0 24px 24px; padding: 14px; overflow: auto; border-radius: 8px; background: #18181b; color: #f4f4f5; }
	.collection-list { margin-top: 16px; border-top: 1px solid var(--separator); }
	.collection-row { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 15px 24px; border-bottom: 1px solid var(--separator); }
	.collection-row strong, .collection-row span { display: block; }
	.collection-row span { margin-top: 4px; color: var(--secondary); font-size: var(--text-xs); }
	.collection-row code { font-family: var(--font-mono); }
	.save-row { display: flex; align-items: center; justify-content: space-between; gap: 16px; }
	.save-row span { color: var(--success); font-size: var(--text-xs); }
	.empty { padding: 24px; color: var(--secondary); }
	.notice { margin-bottom: 16px; }
	.notice.error { color: var(--danger); }
	.notice.success { color: var(--success); }
</style>
