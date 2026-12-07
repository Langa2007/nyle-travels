<script setup>
const route = useRoute()
</script>
<template><ListingDetail type="hotels" :slug="String(route.params.slug)" /></template>
