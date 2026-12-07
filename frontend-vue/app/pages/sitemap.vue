<script setup>
const sections = [
  { title: 'Main Navigation', text: '', items: ['Home', 'Tours', 'Safaris', 'Hotels', 'Destinations'] },
  { title: 'Company', text: '', items: ['About', 'Careers', 'Blog', 'Press', 'Sustainability'] },
  { title: 'Support', text: '', items: ['Contact', 'Report an Issue', 'FAQs', 'Booking Guide', 'Travel Insurance'] },
  { title: 'Travel', text: '', items: ['Offers', 'Custom Journey', 'Travel Funds', 'Cart', 'Wishlist'] },
]
</script>
<template><InfoPage title="Sitemap" intro="Browse the main areas of the Nyle Travel website." :sections="sections" /></template>
