<script setup>
const sections = [
  { title: 'Peace of Mind for Your Luxury Safari', text: 'Travel insurance can help protect you from unexpected costs and disruptions. Please review policy details and exclusions with your insurer before travel.' },
  { title: 'Medical Expenses', text: 'Consider cover for emergency medical treatment and hospitalization during your trip.' },
  { title: 'Repatriation Cover', text: 'Check whether your policy includes emergency medical evacuation and repatriation.' },
  { title: 'Cancellation Cover', text: 'Cancellation protection may help with eligible non-refundable costs when covered events prevent travel.' },
  { title: 'Baggage & Personal Effects', text: 'Review limits and exclusions for baggage, equipment, and personal belongings.' },
]
</script>
<template><InfoPage title="Travel Insurance" intro="Consider appropriate travel insurance before departure." :sections="sections" /></template>
