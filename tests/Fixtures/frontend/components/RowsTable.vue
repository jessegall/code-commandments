<script setup lang="ts">
defineProps<{ headings: string[]; rows: { id: number }[]; totals: string[][] }>()

const PLACEHOLDER_WIDTHS = ['short', 'long', 'short']
</script>

<template>
    <table class="rows-table">
        <thead>
            <tr>
                <template v-for="heading in headings" :key="heading">
                    <th>{{ heading }}</th>
                </template>
            </tr>
        </thead>
        <tbody>
            <template v-for="row in rows" :key="row.id">
                <tr>
                    <slot name="row" :row="row" />
                </tr>
            </template>
        </tbody>
        <tfoot>
            <!-- @righteous IndexAsKey -->
            <template v-for="(total, index) in totals" :key="index">
                <tr>
                    <template v-for="cell in total" :key="cell">
                        <td>{{ cell }}</td>
                    </template>
                </tr>
            </template>
            <!-- @righteous IndexAsKey -->
            <template v-for="(width, index) in PLACEHOLDER_WIDTHS" :key="index">
                <tr>
                    <td><PlaceholderBar :width="width" /></td>
                </tr>
            </template>
        </tfoot>
    </table>
</template>
