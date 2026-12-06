<script setup>
import { onMounted, ref, watch } from 'vue'
import { getList } from '../api'
import CatalogCards from '../components/CatalogCards.vue'
const props=defineProps({type:String,title:String});const items=ref([]),loading=ref(true),error=ref('')
async function load(){loading.value=true;error.value='';try{items.value=await getList(`/${props.type}`)}catch(e){error.value='We could not load this collection. Please try again later.'}finally{loading.value=false}}
onMounted(load);watch(()=>props.type,load)
</script>
<template><main><section class="page-hero"><div class="eyebrow light">THE NYLE COLLECTION</div><h1>{{ title }}</h1><p>Thoughtfully selected experiences for curious travellers.</p></section><section class="section-wrap catalog-page"><p v-if="loading" class="loading">Loading collection…</p><p v-else-if="error" class="error">{{ error }}</p><CatalogCards v-else :items="items" :type="type"/></section></main></template>
