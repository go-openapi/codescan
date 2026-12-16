import { isBaseEnvelope, type BaseEnvelope, type TreePayload } from '@go-openapi/playground/core';

// A file in the tree the user is scanning. Paths are relative to the module root and always use
// forward slashes, matching what the guest filesystem expects.
export type SourceFile = {
  path: string;
  text: string;
};

// The subset of codescan's options the playground exposes. Every one of these is a genspec-wasi flag;
// see cmd/genspec-wasi/README.md for the whole set.
export type ScanOptions = {
  scanModels: boolean;
  pruneUnusedModels: boolean;
  refAliases: boolean;
  transparentAliases: boolean;
  setXNullableForPointers: boolean;
  inferRequired: boolean;
  skipExtensions: boolean;
  titleCaseCapsRuns: boolean;
  skipJSONifyInterfaceMethods: boolean;
  buildTags: string;
  validationTags: string;
};

export const defaultOptions: ScanOptions = {
  scanModels: true,
  pruneUnusedModels: false,
  refAliases: false,
  transparentAliases: false,
  setXNullableForPointers: false,
  inferRequired: false,
  skipExtensions: false,
  titleCaseCapsRuns: false,
  skipJSONifyInterfaceMethods: false,
  buildTags: '',
  validationTags: '',
};

export type Severity = 'error' | 'warning' | 'hint';

// One observation the scanner made, positioned. file is relative to the module root for anything in
// the scanned tree, and absolute for what came from outside it - GOROOT, a vendored dependency's
// origin - which is how a consumer tells "a file I hold" from "a file I do not".
export type Diagnostic = {
  severity: Severity;
  code: string;
  message: string;
  file?: string;
  line?: number;
  col?: number;
};

// Where a node in the emitted document came from. pointer is RFC 6901.
//
// Only anchor nodes appear: type declarations, fields, values, route and meta blocks. A finer node
// resolves to its nearest anchored ancestor here, at the consumer.
export type Anchor = {
  pointer: string;
  file?: string;
  line?: number;
  col?: number;
};

// What genspec-wasi -format=json writes. The runtime figures and timings come from the library's
// BaseEnvelope, the rest is codescan's own.
export type Envelope = BaseEnvelope & {
  spec: unknown;
  diagnostics: Diagnostic[];
  provenance: Anchor[];
};

export function isEnvelope(v: unknown): v is Envelope {
  if (!isBaseEnvelope(v)) {
    return false;
  }
  const e = v as Record<string, unknown>;

  return 'spec' in e && Array.isArray(e.diagnostics) && Array.isArray(e.provenance);
}

// What the worker is told. The tree arrives whole the first time and as a patch afterwards: a
// vendored module is tens of megabytes, and TreeSync sends only the files that moved.
export type ScanRequest = TreePayload & {
  options: ScanOptions;
  wasm: string;
};
