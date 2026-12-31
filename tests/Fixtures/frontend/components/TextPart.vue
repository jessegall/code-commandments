<script setup lang="ts">
defineProps<{ text: string; isHit: boolean }>();
</script>

<template>
  <span class="part" :class="{ 'part--hit': isHit }">{{ text }}</span>
</template>
