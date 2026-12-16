<script lang="ts">
  import { go } from '@codemirror/lang-go';
  import { Editor, FileTree, worstByFile, type GutterMark } from '@go-openapi/playground/components';
  import { usePlayground } from '../lib/store.svelte';
  import { spanFor } from '../lib/track';

  const playground = usePlayground();
  const current = $derived(playground.current);

  // The pane shows the tree or the file, never both - the terminal UI's left pane does the same, and
  // for the same reason: at a vendored module's scale a tree beside an editor leaves neither enough
  // width to read.
  let showing = $state<'file' | 'tree'>('file');

  const marks: GutterMark[] = $derived(
    playground.visibleDiagnostics
      .filter((d) => d.file === playground.selected && d.line)
      .map((d) => ({ line: d.line!, severity: d.severity, title: `${d.severity}: ${d.message}` })),
  );

  // Worst severity per file, so a package with nothing reported against it looks that way.
  const fileMarks = $derived(worstByFile(playground.visibleDiagnostics));

  // The source side is highlighted when the spec side asked a question of it.
  const highlight = $derived(
    playground.trackedSource?.file === playground.selected
      ? { from: playground.trackedSource.line, to: playground.trackedSource.line }
      : null,
  );

  // What the cursor is currently pointing at, named so the mode is legible rather than mysterious.
  const pointing = $derived.by(() => {
    if (!playground.trackedPointer) {
      return '';
    }

    return spanFor(playground.rendered.spans, playground.trackedPointer)
      ? playground.trackedPointer
      : `${playground.trackedPointer} (not in the document)`;
  });
</script>

<section class="pane">
  <header class="head">
    <span class="pg-label">Source</span>

    <button
      class="pg-btn-quiet crumb"
      aria-pressed={showing === 'tree'}
      onclick={() => (showing = showing === 'tree' ? 'file' : 'tree')}
      title="Browse the {playground.files.length} files in this module"
    >
      <span aria-hidden="true">{showing === 'tree' ? '▾' : '▸'}</span>
      <span class="path">{playground.selected || 'no file'}</span>
    </button>
  </header>

  {#if showing === 'tree'}
    <!-- vendor/ starts folded: it is scanned either way, and in a vendored module it is 95% of the rows. -->
    <FileTree
      paths={playground.files.map((f) => f.path)}
      selected={playground.selected}
      marks={fileMarks}
      folded={(dir) => dir.startsWith('vendor')}
      label="Files in this module"
      onPick={(path) => {
        playground.selected = path;
        showing = 'file';
      }}
    />
  {:else if current}
    <Editor
      text={current.text}
      language={go()}
      label="Source of {current.path}"
      {marks}
      {highlight}
      revealLine={playground.sourceReveal}
      onChange={(text) => playground.edit(current.path, text)}
      onCursorLine={(line) => playground.fromSource(line)}
    />
  {:else}
    <p class="empty pg-muted">No file selected.</p>
  {/if}

  {#if pointing}
    <p class="trail pg-mono pg-faint" title="The spec node this line produced">→ {pointing}</p>
  {/if}
</section>

<style>
  .pane {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    flex: 1;
  }

  .head {
    display: flex;
    align-items: center;
    gap: var(--pg-s2);
    flex: none;
    height: var(--pg-tab-h);
    padding: 0 var(--pg-s2) 0 var(--pg-s3);
    background: var(--pg-bg-sunken);
    border-bottom: 1px solid var(--pg-line);
  }

  .crumb {
    min-width: 0;
    flex: 1;
    justify-content: flex-start;
    font-family: var(--pg-font-mono);
    font-size: var(--pg-fs-sm);
  }

  .path {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .empty {
    padding: var(--pg-s4);
    font-size: var(--pg-fs-sm);
  }

  /* Says where the cursor points without moving anything, so the join is legible even when the
     other pane is scrolled away or collapsed. */
  .trail {
    flex: none;
    padding: var(--pg-s1) var(--pg-s3);
    font-size: var(--pg-fs-xs);
    border-top: 1px solid var(--pg-line);
    background: var(--pg-bg-sunken);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
</style>
