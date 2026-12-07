<script setup>
const route = useRoute()
</script>
<template><ListingDetail type="tours" :slug="String(route.params.slug)" /></template>
