<script setup>
const sections = [
  { title: 'Introduction', text: 'Nyle Travel respects your privacy and handles personal information with care.' },
  { title: 'Information We Collect', text: 'We collect information you provide when you create an account, request a trip, make a booking, or contact our team.' },
  { title: 'How We Use Your Data', text: 'We use your information to provide travel services, respond to inquiries, manage accounts and bookings, and improve our services.' },
  { title: 'Data Sharing and Disclosure', text: 'Information may be shared with travel suppliers and service providers when needed to arrange your trip, or where required by law.' },
  { title: 'Your Rights', text: 'You can contact us to request access, correction, or deletion of personal information, subject to applicable requirements.' },
  { title: 'Contact Us', text: 'Contact our team with any questions about privacy or how your data is used.' },
]
</script>
<template><InfoPage title="Privacy Policy" intro="This policy explains how Nyle Travel collects, uses, and protects your information." :sections="sections" /></template>
