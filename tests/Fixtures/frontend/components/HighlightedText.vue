<script setup lang="ts">
import { computed } from 'vue';
import TextPart from './TextPart.vue';

const props = defineProps<{ text: string; separator: string }>();

const parts = computed(() => props.text.split(props.separator).map((text, at) => ({ text, isHit: at % 2 === 1 })));
</script>

<template>
  <p class="highlighted">
    <!-- @righteous IndexAsKey -->
    <template v-for="(part, index) in parts" :key="index">
      <TextPart :text="part.text" :is-hit="part.isHit" />
    </template>
  </p>
</template>
