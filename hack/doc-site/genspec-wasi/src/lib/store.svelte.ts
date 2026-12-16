import { getContext, setContext } from 'svelte';
import { TreeSync } from '@go-openapi/playground/core';
import { WasiSession } from '@go-openapi/playground/svelte';
import type { CursorRequest, GutterMark } from '@go-openapi/playground/components';
import {
  defaultOptions,
  type Anchor,
  type Diagnostic,
  type Envelope,
  type ScanOptions,
  type ScanRequest,
  type Severity,
  type SourceFile,
} from './types';
import { exampleById, firstExample, sampleFiles } from './examples';
import { needsVendoring, reroot } from './tree';
import { render, type Format, type Rendered } from './render';
import { AnchorIndex, pointerAt, spanFor } from './track';
import { findMatches, nearestMatch, stepIndex } from './search';

// The playground's whole state.
//
// A factory rather than a module-level singleton. One instance per page is the shape the doc site
// wants today - the playground replaces a whole example box rather than sitting beside another one -
// but a singleton makes a second mount silently share the first one's tree, and that is a bug nobody
// would think to look for. Cheap here; invasive once every component imports the instance directly.
export class Playground {
  files = $state<SourceFile[]>(sampleFiles());
  selected = $state<string>(sampleFiles()[1]?.path ?? '');
  options = $state<ScanOptions>({ ...defaultOptions });

  // notice is something worth saying that is not a failure: a tree big enough to be slow, say.
  // Separate from error because the two want opposite treatments - one interrupts, one informs.
  notice = $state('');

  /** Where the artifact is served from. Set by whoever mounts the app; see src/main.ts. */
  wasmUrl = $state(new URL(`${import.meta.env.BASE_URL}genspec-wasi.wasm`, location.href).href);

  format = $state<Format>('json');

  /** Which bundled example is loaded, or '' once the reader opens something of their own. */
  example = $state<string>(firstExample);

  // Which severities are being looked at. In the store rather than in the drawer because the gutters
  // read it too: hiding hints from the list while leaving their dots in the margin is half a filter.
  shown = $state<Record<Severity, boolean>>({ error: true, warning: true, hint: true });

  // Tracking is a mode rather than always-on. Following every cursor movement across the pane is
  // startling when you are reading rather than asking, and the terminal UI makes the same choice.
  tracking = $state(true);

  /** The spec node the source cursor produced. */
  trackedPointer = $state<string | null>(null);
  /** The source position the spec cursor came from. */
  trackedSource = $state<{ file: string; line: number } | null>(null);

  // A reveal is a request, not a position: the same line asked for twice has to scroll twice, so it
  // carries a nonce the pane can react to.
  specReveal = $state<{ line: number; nonce: number } | null>(null);
  specCursor = $state<CursorRequest | null>(null);
  sourceReveal = $state<{ line: number; nonce: number } | null>(null);
  #nonce = 0;

  // Rendering walks the whole document, so it is computed once per (spec, format) rather than on
  // each read - a spec with 200 definitions is not something to re-render per keystroke.
  rendered: Rendered = $derived(render(this.spec ?? {}, this.format));
  anchors: AnchorIndex = $derived(new AnchorIndex(this.provenance));

  // Searching the rendered document. Line-based and case-insensitive, as in the terminal UI.
  // Declared after `rendered`, which it reads: a class field cannot derive from one below it.
  query = $state('');
  matchIndex = $state(0);
  /** The last line the reader was on in the spec, so a fresh search starts near it. */
  specLine = $state(1);

  matches: number[] = $derived(findMatches(this.rendered.text, this.query));

  // What the worker currently holds, so a rescan can ship a patch instead of the whole tree.
  // Forgotten whenever the worker's copy is not to be trusted: a new tree, or a scan that failed.
  readonly #tree = new TreeSync();

  /**
   * The scans: one at a time, 700 ms after the last edit, and once more when the tree changed during
   * a scan. A failed scan keeps the last document on screen.
   */
  readonly session = new WasiSession<ScanRequest, Envelope>({
    spawn: () => new Worker(new URL('../worker/scan-worker.ts', import.meta.url), { type: 'module' }),
    request: () => ({ ...this.#tree.delta(this.files), options: this.options, wasm: this.wasmUrl }),
    keepResultOnError: true,
    // The worker may have died before applying the patch, so what it holds is no longer known.
    onReply: (reply) => {
      if (!reply.ok) {
        this.#tree.forget();
      }
    },
  });

  /** The last document the scanner wrote, or null before the first scan. */
  get spec(): unknown {
    return this.session.result?.spec ?? null;
  }

  get diagnostics(): Diagnostic[] {
    return this.session.result?.diagnostics ?? [];
  }

  get provenance(): Anchor[] {
    return this.session.result?.provenance ?? [];
  }

  /** A failure of the scan itself: the artifact did not load, or the scanner refused the input. */
  get error(): string {
    return this.session.error;
  }

  get running(): boolean {
    return this.session.running;
  }

  /** False until a scan has finished. Tells "nothing to show yet" from "the scan found nothing". */
  get scanned(): boolean {
    return this.session.settled;
  }

  get current(): SourceFile | undefined {
    return this.files.find((f) => f.path === this.selected);
  }

  // counts is what the status line reads. Derived rather than carried in the envelope: the document
  // already answers it, and a second copy is a second thing to keep true.
  get visibleDiagnostics(): Diagnostic[] {
    return this.diagnostics.filter((d) => this.shown[d.severity]);
  }

  get counts(): { definitions: number; paths: number; errors: number; warnings: number; hints: number } {
    const doc = this.spec as { definitions?: object; paths?: object } | null;
    const by = (s: Diagnostic['severity']) => this.diagnostics.filter((d) => d.severity === s).length;

    return {
      definitions: Object.keys(doc?.definitions ?? {}).length,
      paths: Object.keys(doc?.paths ?? {}).length,
      errors: by('error'),
      warnings: by('warning'),
      hints: by('hint'),
    };
  }

  edit(path: string, text: string) {
    const file = this.files.find((f) => f.path === path);
    if (!file || file.text === text) {
      return;
    }
    file.text = text;

    // Edit and see it: the loop the whole thing exists for. Debounced because a scan is real work,
    // and re-armed on every keystroke so a burst of typing costs one scan.
    this.session.schedule();
  }

  // ---- tracking ----------------------------------------------------------

  // fromSource answers "what did this line produce", and is the inexact direction: an anchor is a
  // point, so a cursor that is not on one is attributed to the nearest. See AnchorIndex.forLine.
  fromSource(line: number) {
    if (!this.tracking || !this.selected) {
      return;
    }
    const anchor = this.anchors.forLine(this.selected, line);
    this.trackedPointer = anchor?.pointer ?? null;
    this.trackedSource = null;

    const span = anchor ? spanFor(this.rendered.spans, anchor.pointer) : null;
    if (span) {
      this.specReveal = { line: span.from, nonce: ++this.#nonce };
    }
  }

  // fromSpec answers "where did this come from". Exact on the spec side - spans are ranges - and
  // then climbs to the nearest anchored ancestor, since only code-detail nodes carry provenance.
  fromSpec(line: number) {
    this.specLine = line;
    if (!this.tracking) {
      return;
    }
    const pointer = pointerAt(this.rendered.spans, line);
    const anchor = pointer ? this.anchors.anchorFor(pointer) : null;

    // Mark the node that answered, not the line that was clicked. A cursor on `"type": "object"`
    // resolves to the whole definition, and showing that span is what explains the answer.
    this.trackedPointer = anchor?.pointer ?? null;

    if (!anchor?.file || !anchor.line) {
      this.trackedSource = null;

      return;
    }
    this.openSource(anchor.file, anchor.line);
  }

  // reveal is the diagnostic's jump, and points BOTH panes.
  //
  // The other two directions each start from a cursor, so the pane it sits in already shows where you
  // are and only the far side needs marking. A diagnostic sits in neither: it is a third place
  // talking about the other two, so both have to be told, and both have to be scrolled.
  reveal(file: string, line: number) {
    if (!this.openSource(file, line)) {
      return;
    }

    const anchor = this.anchors.forLine(file, line);
    const span = anchor ? spanFor(this.rendered.spans, anchor.pointer) : null;
    this.trackedPointer = anchor?.pointer ?? null;
    if (span) {
      this.specReveal = { line: span.from, nonce: ++this.#nonce };
    }
  }

  // openSource selects a file and points the source pane at a line, reporting whether it could.
  //
  // A position outside the scanned tree - a type in GOROOT reached through a $ref - is not a file we
  // hold, so it is reported rather than silently doing nothing.
  openSource(file: string, line: number): boolean {
    if (!this.files.some((f) => f.path === file)) {
      this.notice = `${file}:${line} is outside the module you opened, so there is nothing to show.`;

      return false;
    }

    this.selected = file;
    this.trackedSource = { file, line };
    this.sourceReveal = { line, nonce: ++this.#nonce };

    return true;
  }

  // specMarks puts the scanner's complaints on the SPEC side.
  //
  // A diagnostic names a source position, so reaching the document means going the inexact way - the
  // nearest anchor to that line, then where its pointer is written. Worth it: without this the spec
  // pane has a gutter and nothing to put in it, and a reader looking at a node has no way to see that
  // something was said about it.
  get specMarks(): GutterMark[] {
    const marks: GutterMark[] = [];
    for (const d of this.visibleDiagnostics) {
      if (!d.file || !d.line) {
        continue;
      }
      const anchor = this.anchors.forLine(d.file, d.line);
      const span = anchor ? spanFor(this.rendered.spans, anchor.pointer) : null;
      if (span) {
        marks.push({ line: span.from, severity: d.severity, title: `${d.severity}: ${d.message}` });
      }
    }

    return marks;
  }

  // Where the spec cursor points back to, for the pane to show. The mirror of the source pane's
  // trail: each side says what the other would light up.
  get specOrigin(): { pointer: string; where: string } | null {
    const pointer = pointerAt(this.rendered.spans, this.specLine);
    if (!pointer) {
      return null;
    }
    const anchor = this.anchors.anchorFor(pointer);

    return {
      pointer,
      where: anchor?.file && anchor.line ? `${anchor.file}:${anchor.line}` : 'no source anchored',
    };
  }

  // ---- search ------------------------------------------------------------

  get matchInfo(): { current: number; total: number } {
    return { current: this.matches.length ? this.matchIndex + 1 : 0, total: this.matches.length };
  }

  get currentMatch(): number | null {
    return this.matches[this.matchIndex] ?? null;
  }

  search(query: string) {
    this.query = query;
    this.matchIndex = nearestMatch(this.matches, this.specLine);
    this.#goToMatch();
  }

  stepMatch(direction: 1 | -1) {
    if (!this.matches.length) {
      return;
    }
    this.matchIndex = stepIndex(this.matchIndex, this.matches.length, direction);
    this.#goToMatch();
  }

  clearSearch() {
    this.query = '';
    this.matchIndex = 0;
  }

  // The cursor goes on the match, not just the viewport. That is what makes a search a way of
  // navigating: with the caret there, the tracked node and the source pane follow it, exactly as
  // they would had the reader clicked.
  #goToMatch() {
    const line = this.currentMatch;
    if (line) {
      this.specCursor = { line, nonce: ++this.#nonce };
    }
  }

  clearTracking() {
    this.trackedPointer = null;
    this.trackedSource = null;
  }

  // open REPLACES the tree rather than merging into it.
  //
  // Merging was wrong in a way that only shows up on the second scan: whatever was already loaded -
  // the sample, or a previous upload - stays behind, and the scan sees two modules at once, with two
  // go.mod files and packages that do not belong together.
  open(incoming: SourceFile[]) {
    const files = reroot(incoming);
    if (!files.length) {
      this.notice = 'No Go files found in that selection.';

      return;
    }

    this.example = '';
    this.files = files;
    this.selected = (files.find((f) => f.path.endsWith('.go')) ?? files[0]).path;
    this.clear();
  }

  // openExample replaces the tree with one of the bundled modules and scans it.
  //
  // Scanned rather than merely loaded: an example that sits there until the reader finds a button
  // teaches nothing, and seeing the output beside the source is the entire point of arriving here.
  openExample(id: string) {
    const chosen = exampleById(id);
    this.example = chosen.id;
    this.files = chosen.files();
    this.selected = (this.files.find((f) => f.path.endsWith('.go')) ?? this.files[0]).path;
    this.clear();
    this.run();
  }

  reset() {
    this.openExample(this.example || firstExample);
  }

  // vendorAdvice names a mistake that is answerable before the scan runs.
  //
  // The alternative is a wall of synthesized-import warnings describing the consequence rather than
  // the cause, which is a poor way to learn that a browser has no module cache.
  get vendorAdvice(): string {
    if (!needsVendoring(this.files)) {
      return '';
    }

    return 'This module requires dependencies and carries no vendor directory. Run `go mod vendor` '
      + 'and open it again — there is no module cache here, so their types and their annotations can '
      + 'only arrive as source.';
  }

  // clear drops a result that describes a tree which is gone.
  clear() {
    this.#tree.forget();
    this.session.clear();
    this.clearSearch();
    this.notice = '';
    this.clearTracking();
  }

  run() {
    this.session.run();
  }

  /** Stops the worker. App.svelte calls it when the playground is unmounted. */
  dispose() {
    this.session.dispose();
  }
}

const key = Symbol('codescan-playground');

export function providePlayground(): Playground {
  const instance = new Playground();
  setContext(key, instance);

  return instance;
}

export function usePlayground(): Playground {
  const instance = getContext<Playground | undefined>(key);
  if (!instance) {
    throw new Error('usePlayground() outside a playground: call providePlayground() in the root component');
  }

  return instance;
}
