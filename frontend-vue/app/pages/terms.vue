<script setup>
const sections = [
  { title: '1. Acceptance of Terms', text: 'Using this site or booking travel services means you agree to these terms and the specific conditions provided for your booking.' },
  { title: '2. Booking and Payments', text: 'Prices, availability, deposits, and payment schedules are confirmed in your itinerary or booking terms.' },
  { title: '3. Cancellation and Refunds', text: 'Cancellation charges and refund eligibility depend on supplier conditions and the timing of the request.' },
  { title: '4. Luxury Travel Insurance', text: 'You are responsible for arranging insurance appropriate to your travel and reviewing policy coverage.' },
  { title: '5. Governing Law', text: 'These terms are subject to applicable laws and regulations. Contact Nyle Travel for clarification before booking.' },
]
</script>
<template><InfoPage title="Terms & Conditions" intro="Please read these terms carefully before using Nyle Travel services." :sections="sections" /></template>
