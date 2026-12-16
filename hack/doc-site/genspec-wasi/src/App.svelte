<script lang="ts">
  import { onDestroy, untrack } from 'svelte';
  import { humanBytes } from '@go-openapi/playground/core';
  import { createTheme, type MountProps } from '@go-openapi/playground/svelte';
  import {
    DiagnosticsDrawer, Examples, Notice, SplitPane, StatusBar, ThemeToggle, Toolbar,
    type DiagnosticRow,
  } from '@go-openapi/playground/components';
  import { providePlayground } from './lib/store.svelte';
  import { examples } from './lib/examples';
  import type { Diagnostic } from './lib/types';
  import FilePicker from './components/FilePicker.svelte';
  import ScanHelp from './components/ScanHelp.svelte';
  import ScanOptions from './components/ScanOptions.svelte';
  import SourcePane from './components/SourcePane.svelte';
  import SpecPane from './components/SpecPane.svelte';

  // The shell owns the store and hands it down through context, so mounting a second playground on
  // the same page gives it its own tree.
  //
  // Where the artifact lives is the page's business: the standalone page and a doc-site page serve
  // it from different places. Read once: the mount point does not change its mind.
  let { wasmUrl }: MountProps = $props();

  const playground = providePlayground();
  const theme = createTheme({ storageKey: 'codescan-playground-theme' });

  const supplied = untrack(() => wasmUrl);
  if (supplied) {
    playground.wasmUrl = supplied;
  }

  // Scan on arrival. The first frame a visitor sees should be a specification beside the source that
  // produced it, and the artifact has to be fetched either way.
  $effect(() => playground.run());
  onDestroy(() => playground.dispose());

  let showOptions = $state(false);

  const entries = examples.map((e) => ({ id: e.id, label: e.title, description: e.blurb }));

  const rows = $derived(playground.diagnostics.map((d, i): DiagnosticRow => ({
    severity: d.severity,
    message: d.message,
    code: d.code,
    location: d.file ? (d.line ? `${d.file}:${d.line}` : d.file) : undefined,
    key: `${d.code} ${i}`,
    data: d,
  })));

  // Enter on a diagnostic always goes to its line; arrowing through the list follows only with
  // Track on, so a reader who turned it off is not dragged around.
  function pick(row: DiagnosticRow) {
    const d = row.data as Diagnostic;
    if (d.file && d.line) {
      playground.reveal(d.file, d.line);
    }
  }

  const counts = $derived(playground.counts);
  const bytes = $derived(playground.files.reduce((n, f) => n + f.text.length, 0));
  const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`;

  // Measured on the shell: embedded in a doc-site article the app may be half the width of the
  // window, and our own box decides whether two panes fit.
  let width = $state(0);
  const stacked = $derived(width > 0 && width < 720);
</script>

<div class="pg-root shell" data-theme={theme.resolved} bind:clientWidth={width}>
  <Toolbar brand="codescan" tag="playground">
    {#snippet end()}
      <Examples {entries} current={playground.example || null} onOpen={(id) => playground.openExample(id)} />
      <FilePicker />
      <button class="pg-btn" onclick={() => playground.reset()} title="Go back to the bundled example">Reset</button>
      <button
        class="pg-btn"
        class:pg-on={playground.tracking}
        aria-pressed={playground.tracking}
        onclick={() => {
          playground.tracking = !playground.tracking;
          if (!playground.tracking) {
            playground.clearTracking();
          }
        }}
        title="Follow the cursor between the two panes: a source line to the spec node it produced, and back"
      >Track</button>
      <button
        class="pg-btn"
        class:pg-on={showOptions}
        aria-expanded={showOptions}
        onclick={() => (showOptions = !showOptions)}
      >Options</button>
      <ScanHelp />
      <ThemeToggle {theme} />
      <button class="pg-btn-primary" onclick={() => playground.run()} disabled={playground.running}>
        {playground.running ? 'Scanning…' : 'Scan'}
      </button>
    {/snippet}
  </Toolbar>

  {#if showOptions}
    <ScanOptions />
  {/if}

  {#if playground.vendorAdvice}
    <Notice tone="advice">{playground.vendorAdvice}</Notice>
  {/if}

  {#if playground.notice}
    <Notice ondismiss={() => (playground.notice = '')}>{playground.notice}</Notice>
  {/if}

  <SplitPane startLabel="the source pane" {stacked}>
    {#snippet start()}<SourcePane />{/snippet}
    {#snippet end()}<SpecPane />{/snippet}
  </SplitPane>

  <DiagnosticsDrawer
    {rows}
    settled={playground.scanned}
    bind:shown={playground.shown}
    onPick={pick}
    onBrowse={(row) => playground.tracking && pick(row)}
  />

  <StatusBar
    session={playground.session}
    guest={playground.session.result}
    program="the scanner"
    labels={{ running: 'Scanning' }}
    idle="not scanned yet"
    failed="scan failed"
    done="ready in"
  >
    {#snippet start()}
      <span>{plural(playground.files.length, 'file')}</span>
      <span class="pg-faint">{humanBytes(bytes)}</span>
    {/snippet}
    {#snippet end()}
      <span>{plural(counts.paths, 'path')} · {plural(counts.definitions, 'definition')}</span>
    {/snippet}
  </StatusBar>
</div>

<style>
  .shell {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    overflow: hidden;
  }
</style>
