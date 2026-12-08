import { afterEach, describe, expect, it, vi } from 'vitest';
import { newWasi } from './wasi';

describe('newWasi', () => {
  afterEach(() => { vi.restoreAllMocks(); });

  // args_sizes_get calls the shim's debug.log on every call, so it shows whether the log is on.
  it('leaves the shim debug log off', () => {
    const log = vi.spyOn(console, 'log').mockImplementation(() => {});
    const wasi = newWasi(['genspec-wasi'], []);
    const memory = new WebAssembly.Memory({ initial: 1 });
    (wasi as unknown as { inst: unknown }).inst = { exports: { memory } };

    wasi.wasiImport.args_sizes_get(0, 4);

    expect(log).not.toHaveBeenCalled();
  });
});
