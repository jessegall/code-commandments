package frontend_test

import (
	"slices"
	"testing"

	"github.com/jessegall/code-commandments/engine/frontend/frontendtest"
)

func TestAnIterableTypedOnlyByInferenceIsKnownAsAnArray(t *testing.T) {
	codebase := frontendtest.FromSource(t, map[string]string{
		"src/HookSlot.vue": "<template>\n  <component :is=\"component\" v-for=\"(component, index) in components\" :key=\"index\" />\n</template>\n\n" +
			"<script lang=\"ts\" setup>\nimport { useSlots } from './slots'\n\nconst components = useSlots()\n</script>\n",
		"src/slots.ts": "export function useSlots (): string[] {\n  return []\n}\n",
	})
	if found := shipped(t, "index-as-key").Find(codebase); len(found) != 1 || found[0].Line() != 2 {
		t.Errorf("the index key over an inferred array is found %d times", len(found))
	}
}

func TestAnIndexedAccessToAnObjectTypeIsNoArray(t *testing.T) {
	codebase := frontendtest.FromSource(t, map[string]string{
		"src/Form.vue": "<template>\n  <template v-for=\"(label, value) in urlTypes\" :key=\"value\">\n    <li>{{ label }}</li>\n  </template>\n</template>\n\n" +
			"<script lang=\"ts\" setup>\ntype Page = { urlTypes: { [key: string]: string } }\n\ndefineProps<{ urlTypes: Page['urlTypes'] }>()\n</script>\n",
	})
	if found := shipped(t, "index-as-key").Find(codebase); len(found) > 0 {
		t.Errorf("a key over an object is read as an index at %s", found[0].Location())
	}
}

func TestAnIndexKeyOverPlainWordsIsLeftAlone(t *testing.T) {
	codebase := frontendtest.FromSource(t, map[string]string{
		"src/Notes.vue": `<script setup lang="ts">
defineProps<{ notes: string[]; events: { label: string }[] }>();
</script>
<template>
  <template v-for="(note, index) in notes" :key="index">
    <p>{{ note }}</p>
  </template>
  <template v-for="(event, index) in events" :key="index">
    <p>{{ event.label }}</p>
  </template>
</template>
`,
	})
	if found := shipped(t, "index-as-key").Find(codebase); len(found) != 1 || found[0].Line() != 8 {
		t.Fatalf("only the index key over records should be reported, found %v", found)
	}
}

func TestIndexKeysDistinguishStatelessTextFromInputs(t *testing.T) {
	codebase := frontendtest.FromSource(t, map[string]string{
		"src/TerminalRow.vue": `<script setup lang="ts">
defineProps<{ runs: { text: string }[] }>();
</script>
<template>
  <template v-for="(run, index) in runs" :key="index">
    <span>{{ run.text }}</span>
  </template>
  <template v-for="(run, index) in runs" :key="index">
    <input :value="run.text" />
  </template>
</template>
`,
	})
	if found := shipped(t, "index-as-key").Find(codebase); len(found) != 1 || found[0].Line() != 8 {
		t.Fatalf("only the index key on the input should be reported, found %v", found)
	}
}

func TestAnIndexKeyOverPiecesCutFromATextIsLeftAlone(t *testing.T) {
	codebase := frontendtest.FromSource(t, map[string]string{
		"src/Message.vue": `<script setup lang="ts">
import { computed } from 'vue';
import { linkedPieces } from './pieces';
const props = defineProps<{ body: string; lines: { id: number; text: string; words: string[] }[] }>();
const parts = computed(() => props.body.split(' ').map((text, at) => ({ text, isHit: at % 2 === 1 })).filter((part) => part.text !== ''));
const pieces = computed(() => {
  return linkedPieces(props.body);
});
const kept = computed(() => props.lines.map((line) => ({ text: line.text, words: line.words.map((word) => ({ word })) })));
const picked = computed(() => props.lines.filter((line) => line.text !== ''));
</script>
<template>
  <template v-for="(part, index) in parts" :key="index"><Part :part="part" /></template>
  <template v-for="(piece, index) in pieces" :key="index"><Part :part="piece" /></template>
  <template v-for="(line, index) in kept" :key="index"><Part :part="line" /></template>
  <template v-for="(line, index) in picked" :key="index"><Part :part="line" /></template>
</template>
`,
		"src/pieces.ts": "export interface Piece { text: string }\nexport function linkedPieces(text: string): Piece[] { return text.split(' ').map((each) => ({ text: each })); }\n",
	})
	var lines []int
	for _, found := range shipped(t, "index-as-key").Find(codebase) {
		lines = append(lines, found.Line())
	}
	if !slices.Equal(lines, []int{15, 16}) {
		t.Fatalf("only the rows made of objects should be reported, found lines %v", lines)
	}
}
