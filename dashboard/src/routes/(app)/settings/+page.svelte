<script lang="ts">
	import ThemeToggle from '$lib/components/ThemeToggle.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import type { ProjectConfig, ProjectSettings } from '$lib/types';
	let settings = $state<ProjectSettings | null>(null),
		runtime = $state<Record<string, unknown>>({}),
		registered = $state<string[]>([]),
		extensions = $state('{}'),
		error = $state(''),
		message = $state(''),
		busy = $state(false);
	let projectConfig = $state<ProjectConfig | null>(null), collections = $state<string[]>([]), configBusy = $state(false), configMessage = $state('');
	async function load() {
		try {
			const [data, config, tables] = await Promise.all([api.projectSettings(), api.projectConfig(), api.getTables()]);
			settings = data.settings;
			runtime = data.runtime;
			registered = data.registered_extensions;
			extensions = JSON.stringify(settings.extensions, null, 2);
			projectConfig = config;
			collections = tables;
			for (const table of tables) projectConfig.api.collections[table] ??= { rest: true, graphql: false, fields: [] };
		} catch (e) {
			error = e instanceof Error ? e.message : 'Load failed';
		}
	}
	async function saveProjectConfig() {
		if (!projectConfig) return;
		configBusy = true;
		configMessage = '';
		try { projectConfig = await api.saveProjectConfig(projectConfig); configMessage = 'API configuration saved.'; }
		catch (e) { error = e instanceof Error ? e.message : 'API configuration save failed'; }
		finally { configBusy = false; }
	}
	onMount(() => {
		load();
	});
	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (!settings) return;
		busy = true;
		message = '';
		error = '';
		try {
			const configuration = JSON.parse(extensions);
			await api.saveProjectSettings({ ...settings, extensions: configuration });
			message = 'Settings saved. Extension configuration and maintenance mode apply immediately.';
		} catch (e) {
			error = e instanceof Error ? e.message : 'Save failed';
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Settings · Cyan</title></svelte:head>
<div class="page-container settings-page">
	<header class="page-header">
		<div>
			<p class="eyebrow">Configuration</p>
			<h1 class="page-title mt-2">Project Settings</h1>
			<p class="page-description">A few details that make this workspace yours.</p>
		</div>
	</header>
	{#if error}<p class="notice mb-5" role="alert">{error}</p>{/if}
	{#if settings}<form onsubmit={save}>
			<section class="panel">
				<div class="panel-heading">
					<h2>General</h2>
					<Icon name="gear" class="h-4 w-4 text-gray-500" />
				</div>
				<div class="settings-row">
					<label for="project-name"
						><strong>Project Name</strong><span>The name displayed in your workspace.</span></label
					><input id="project-name" bind:value={settings.name} required maxlength="100" />
				</div>
				<div class="settings-row">
					<span
						><strong>Display Appearance</strong><span>Switch between dark and light themes.</span
						></span
					><ThemeToggle />
				</div>
				<label class="settings-row"
					><span
						><strong>Maintenance Mode</strong><span
							>Pause app data access while you make changes. Admin access stays available.</span
						></span
					><input
						type="checkbox"
						role="switch"
						class="switch"
						bind:checked={settings.maintenance_mode}
					/></label
				>
			</section>
			<section class="panel mt-6">
				<div class="panel-heading">
					<div>
						<h2>Extensions</h2>
						<p class="mt-1 text-xs text-gray-500">Configure custom features in this backend.</p>
					</div>
					<span class="badge">{registered.length} registered</span>
				</div>
				<div class="settings-section-body">
					{#if registered.length}<div class="extension-labels">
							{#each registered as extension}<span class="badge"
									><Icon name="code" class="h-3 w-3" />{extension}</span
								>{/each}
						</div>{:else}<p class="text-sm text-gray-500">
							No custom extensions in this build.
						</p>{/if}
					<details class="mt-3">
						<summary>Edit Extension Configuration</summary><label
							for="extension-config"
							class="sr-only">Extension configuration JSON</label
						><textarea
							id="extension-config"
							bind:value={extensions}
							rows="9"
							class="configuration-editor"></textarea>
						<p class="mt-3 text-xs text-gray-500">
							Each extension accepts an enabled flag and a config object. Keep credentials in
							environment variables.
						</p>
					</details>
				</div>
			</section>
			<div class="settings-save">
				<span aria-live="polite">{message ? 'Changes saved.' : ''}</span><button
					disabled={busy}
					class="btn primary">{busy ? 'Saving…' : 'Save Changes'}</button
				>
			</div>
		</form>{/if}
	{#if projectConfig}<section class="panel mt-6">
		<div class="panel-heading"><div><h2>API exposure</h2><p class="mt-1 text-xs text-gray-500">Choose which collections Harbour exposes to external applications. Existing permissions still apply.</p></div><Icon name="code" class="h-4 w-4 text-gray-500" /></div>
		<div class="settings-section-body">
			<div class="settings-row compact"><span><strong>GraphQL API</strong><span>Serve configured collections at {projectConfig.api.graphql.path || '/graphql'}.</span></span><input aria-label="Enable GraphQL API" type="checkbox" role="switch" class="switch" bind:checked={projectConfig.api.graphql.enabled} /></div>
			<div class="settings-row compact"><span><strong>REST API</strong><span>Enable generated REST routes by default.</span></span><input aria-label="Enable REST API" type="checkbox" role="switch" class="switch" bind:checked={projectConfig.api.rest.enabled} /></div>
			<div class="exposure-list">{#each collections as table}<div class="exposure-row"><code>{table}</code><label><input type="checkbox" bind:checked={projectConfig.api.collections[table].rest} /> REST</label><label><input type="checkbox" bind:checked={projectConfig.api.collections[table].graphql} /> GraphQL</label></div>{/each}</div>
			<div class="settings-save"><span aria-live="polite">{configMessage}</span><button type="button" disabled={configBusy} class="btn primary" onclick={saveProjectConfig}>{configBusy ? 'Saving…' : 'Save API Configuration'}</button></div>
		</div>
	</section>{/if}
	<section class="panel mt-7">
		<div class="panel-heading">
			<div>
				<h2>Runtime</h2>
				<p class="mt-1 text-xs text-gray-500">
					Managed through your CLI environment settings. Restart to apply changes.
				</p>
			</div>
			<Icon name="activity" class="h-4 w-4 text-gray-500" />
		</div>
		{#each Object.entries(runtime) as [key, value]}<div class="runtime-row">
				<span>{key.replaceAll('_', ' ')}</span><code>{String(value)}</code>
			</div>{/each}
	</section>
</div>

<style>
	.settings-page {
		max-width: 960px;
	}
	.settings-row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 24px;
		padding: 24px;
		border-bottom: 1px solid var(--separator);
	}
	.settings-row:last-child {
		border-bottom: 0;
	}
	.settings-row strong {
		display: block;
		font-size: var(--text-sm);
		font-weight: 550;
	}
	.settings-row label > span,
	.settings-row > span > span {
		display: block;
		font-size: var(--text-xs);
		color: var(--secondary);
		margin-top: 5px;
		max-width: 390px;
		line-height: 1.6;
	}
	.settings-row input:not([type='checkbox']) {
		padding: 8px 11px;
		width: 230px;
	}
	.settings-row.compact { padding: 16px 0; border-bottom: 1px solid var(--separator); }
	.exposure-list { margin-top: 16px; border: 1px solid var(--separator); border-radius: 10px; overflow: hidden; }
	.exposure-row { display: flex; align-items: center; gap: 20px; padding: 12px 14px; border-bottom: 1px solid var(--separator); font-size: var(--text-xs); }
	.exposure-row:last-child { border-bottom: 0; }
	.exposure-row code { flex: 1; font-family: var(--font-mono); }
	.settings-section-body {
		padding: 20px 24px;
	}
	.extension-labels {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.configuration-editor {
		width: 100%;
		padding: 14px;
		font-family: var(--font-mono);
		font-size: var(--text-xs);
		line-height: 1.8;
		background: var(--canvas);
		resize: vertical;
	}
	.settings-save {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
		padding-top: 22px;
	}
	.settings-save > span {
		font-size: var(--text-xs);
		color: var(--success);
	}
	.runtime-row {
		display: flex;
		justify-content: space-between;
		padding: 14px 24px;
		border-bottom: 1px solid var(--separator);
		font-size: var(--text-xs);
	}
	.runtime-row > span {
		color: var(--secondary);
		text-transform: capitalize;
	}
	.runtime-row:last-child {
		border-bottom: 0;
	}
	@media (max-width: 760px) {
		.settings-row {
			padding: 20px;
			align-items: flex-start;
			gap: 16px;
		}
		.settings-row:has(input:not([type='checkbox'])) {
			flex-direction: column;
		}
		.settings-row input:not([type='checkbox']) {
			width: 100%;
		}
		.settings-section-body {
			padding: 20px;
		}
		.runtime-row {
			padding: 14px 20px;
			gap: 20px;
		}
		.runtime-row > span {
			max-width: 60%;
		}
		.runtime-row code {
			text-align: right;
		}
	}
</style>
