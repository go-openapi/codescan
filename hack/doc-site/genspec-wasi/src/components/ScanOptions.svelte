<script lang="ts">
  import { OptionGroup, OptionsPanel, TextOption, Toggle } from '@go-openapi/playground/components';
  import { usePlayground } from '../lib/store.svelte';

  // The scanner's flags. A change rescans at once: each one is a click or a committed field, not a
  // keystroke.
  const playground = usePlayground();

  const knobs = [
    ['scanModels', 'Scan models', 'also emit definitions for swagger:model types'],
    ['pruneUnusedModels', 'Prune unused models', 'drop definitions nothing references'],
    ['refAliases', 'Ref aliases', 'aliases become $ref instead of being expanded'],
    ['transparentAliases', 'Transparent aliases', 'aliases never produce a definition'],
    ['setXNullableForPointers', 'x-nullable for pointers', 'mark pointer fields nullable'],
    ['inferRequired', 'Infer required', 'required unless pointer, omitempty/omitzero, nullable, readOnly or default'],
    ['skipExtensions', 'Skip extensions', 'suppress the x-go-* vendor extensions'],
    ['titleCaseCapsRuns', 'Title-case caps runs', 'ACME in a built name becomes Acme: APIAcmeType, getAcme'],
    ['skipJSONifyInterfaceMethods', 'Verbatim interface methods', 'name a property after its method: GetACME, not getACME'],
  ] as const;

  const rescan = () => playground.run();
</script>

<OptionsPanel label="Scanner options">
  <OptionGroup title="Scanner options">
    {#each knobs as [key, label, help] (key)}
      <Toggle {label} {help} bind:checked={playground.options[key]} onchange={rescan} />
    {/each}
  </OptionGroup>

  <OptionGroup title="Tags">
    <TextOption label="Build tags" placeholder="e.g. integration" mono bind:value={playground.options.buildTags} onchange={rescan} />
    <TextOption label="Validation tags" placeholder="e.g. binding,validate" mono bind:value={playground.options.validationTags} onchange={rescan} />
  </OptionGroup>

  {#snippet after()}
    <p class="pg-muted note">
      The standard library is synthesized, so structural detail is lost — see the
      <code>-stub-stdlib</code> advisory.
    </p>
  {/snippet}
</OptionsPanel>

<style>
  .note {
    margin: 0;
    font-size: var(--pg-fs-sm);
  }
</style>
