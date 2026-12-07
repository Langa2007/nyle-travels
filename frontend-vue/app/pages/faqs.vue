<script setup>
const faqs = [
  { title: 'How do I book a trip?', text: 'Browse our tours and stays, choose a departure or contact our travel specialists to tailor an itinerary.' },
  { title: 'Can I pay in installments?', text: 'Eligible journeys can be arranged through a travel fund with installment or group-pool contributions.' },
  { title: 'What happens after I send an enquiry?', text: 'A member of our team will review your request and contact you to discuss the next steps.' },
  { title: 'Can I change my booking?', text: 'Change and cancellation options depend on the supplier and the terms of your specific booking. Contact us for assistance.' },
]
</script>
<template><InfoPage title="Frequently Asked Questions" intro="Common inquiries about planning, booking, and travelling with Nyle." :sections="faqs" /></template>
