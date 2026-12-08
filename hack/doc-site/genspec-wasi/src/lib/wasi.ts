import { WASI } from '@bjorn3/browser_wasi_shim';
import type { Fd } from '@bjorn3/browser_wasi_shim';

// newWasi builds the shim for one scan, with its debug log off.
//
// The shim's constructor calls debug.enable(options.debug), and enable(undefined) turns the log on:
// leave debug out and every WASI call prints a `wasi:` line to the console - hundreds per scan on a
// vendored tree, and slow with the devtools open.
export function newWasi(args: string[], fds: Fd[]): WASI {
  return new WASI(args, [], fds, { debug: false });
}
