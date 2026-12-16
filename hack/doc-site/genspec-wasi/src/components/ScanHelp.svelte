<script lang="ts">
  import { humanBytes } from '@go-openapi/playground/core';
  import { Help } from '@go-openapi/playground/components';
  import { limits } from '../lib/tree';

  // How to scan your own code, and what the keys do. The library's Help draws the button and the
  // dialog; the steps are codescan's own.
</script>

<Help title="Scanning your own code">
  <ol class="steps">
    <li>
      <p class="what">Make sure it is a module</p>
      <pre>go mod init example.com/api</pre>
      <p class="why">
        Skip this if there is already a <code>go.mod</code>. The scanner resolves import paths
        against the module, so without one there is nothing to resolve them against.
      </p>
    </li>

    <li>
      <p class="what">Vendor the dependencies</p>
      <pre>go mod vendor</pre>
      <p class="why">
        There is no module cache in your browser and nothing is downloaded, so a dependency's types
        can only arrive as source. It matters more than it looks: a library that declares things in
        its <em>comments</em> — <code>strfmt</code> and its <code>swagger:strfmt</code> marks —
        cannot be understood any other way.
      </p>
    </li>

    <li>
      <p class="what">Open the folder</p>
      <p class="why">
        <strong>Open module…</strong> takes the whole directory in one gesture. It keeps
        <code>.go</code> files, <code>go.mod</code> and <code>vendor/modules.txt</code>, skips
        tests, and re-roots on the outermost <code>go.mod</code> — so it does not matter whether you
        pick the module, its parent or a subdirectory. Up to {humanBytes(limits.maxBytes)}.
      </p>
    </li>
  </ol>

  <p class="privacy">
    The files never leave your browser. There is no server: the scanner itself is a WebAssembly
    build of codescan, running in this tab.
  </p>

  <h3>Keys</h3>
  <table>
    <tbody>
      <tr><td><kbd>↑</kbd> <kbd>↓</kbd> <kbd>Home</kbd> <kbd>End</kbd> <kbd>PgUp</kbd> <kbd>PgDn</kbd></td>
        <td>move in any pane — with <strong>Track</strong> on, the others follow</td></tr>
      <tr><td><kbd>/</kbd></td><td>search the document</td></tr>
      <tr><td><kbd>n</kbd> <kbd>N</kbd></td><td>next / previous match, wrapping</td></tr>
      <tr><td><kbd>→</kbd> <kbd>←</kbd></td><td>open / close a directory in the file tree</td></tr>
      <tr><td><kbd>Enter</kbd></td><td>open a file, or go to a diagnostic's line</td></tr>
      <tr><td><kbd>Esc</kbd></td><td>close the search, or this</td></tr>
    </tbody>
  </table>

  <h3>What the two panes are for</h3>
  <p class="prose">
    The left is your source and the right is what codescan makes of it. Editing rescans after a
    pause. With <strong>Track</strong> on, a line on either side lights up what it produced — or
    what produced it — and a diagnostic lights up both.
  </p>
</Help>

<style>
  .steps {
    margin: 0;
    padding-left: var(--pg-s5);
    display: flex;
    flex-direction: column;
    gap: var(--pg-s4);
  }

  .what {
    font-weight: 600;
    color: var(--pg-fg);
  }

  /* Full-strength ink, not muted: this is the explanation somebody opened the panel to read. */
  .why {
    font-size: var(--pg-fs-sm);
    line-height: 1.55;
    color: var(--pg-fg);
  }

  pre {
    margin: var(--pg-s1) 0;
    padding: var(--pg-s2) var(--pg-s3);
    font-family: var(--pg-font-mono);
    font-size: var(--pg-fs-sm);
    color: var(--pg-fg);
    background: var(--pg-bg-inset);
    border: 0;
    border-radius: var(--pg-r2);
    box-shadow: none;
    overflow-x: auto;
  }
</style>
