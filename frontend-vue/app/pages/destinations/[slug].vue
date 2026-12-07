<script setup>
const route = useRoute()
</script>
<template><ListingDetail type="destinations" :slug="String(route.params.slug)" /></template>
