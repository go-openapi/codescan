// Runs the scanner in a worker. A scan is seconds of solid CPU on a large tree, and the WASI shim
// implements poll_oneoff by spinning: on the main thread either would stall the page.
//
// The library compiles the .wasm once per worker, reports the fetch and compile, and measures each
// run. The tree arrives whole once and as a patch afterwards; EncodedTree keeps each file's UTF-8
// bytes between scans, so a rescan encodes only what changed.
import { EncodedTree, RunError, failure, serve } from '@go-openapi/playground/worker';
import { argvFor } from '../lib/flags';
import { explain } from '../lib/errors';
import { isEnvelope, type Envelope, type ScanRequest } from '../lib/types';

const tree = new EncodedTree();

serve<ScanRequest, Envelope>(async (request, ctx) => {
  const src = await ctx.time('prepare', () => {
    tree.apply(request);

    return tree.preopen('/src');
  });

  const r = await ctx.exec({ wasm: request.wasm, args: argvFor(request.options, 'embedded'), preopens: [src] });

  // Under -format=json the whole result arrives on stdout as one object, and stderr carries only a
  // failure. A scan that runs out of memory dies mid-write: its stderr is then the better message.
  const envelope = r.json(isEnvelope);
  if (r.exitCode !== 0 || !envelope) {
    const stderr = r.stderr.trim();
    throw stderr ? new RunError(explain(stderr)) : failure('the scanner', r);
  }

  return envelope;
});
