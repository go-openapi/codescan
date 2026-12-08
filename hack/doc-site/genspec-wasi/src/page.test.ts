import { describe, expect, it } from 'vitest';
import html from '../index.html?raw';

describe('the standalone page', () => {
  // src/styles/base.css sizes #app to the window (layer cs.page). Without the id, the shell grows
  // to its content and the status bar and the diagnostics drawer fall below the fold.
  it('mounts on #app, which base.css sizes', () => {
    expect(html).toMatch(/<div id="app" data-codescan-playground>/);
  });
});
