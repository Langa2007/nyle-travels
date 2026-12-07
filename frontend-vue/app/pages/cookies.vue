<script setup>
const sections = [
  { title: 'What are Cookies?', text: 'Cookies are small files saved by your browser that help a website remember preferences and understand how visitors use the site.' },
  { title: 'Your Privacy Choices', text: 'Essential cookies help the site work. Functional, analytical, and marketing cookies may be used only as permitted by your preferences and applicable law.', items: ['Essential Cookies', 'Functional Cookies', 'Analytical Cookies', 'Marketing Cookies'] },
  { title: 'More Information', text: 'You can manage cookies in your browser settings. Contact us if you have questions about our privacy practices.' },
]
</script>
<template><InfoPage title="Cookie Policy" intro="Learn how Nyle Travel uses cookies and how to manage your preferences." :sections="sections" /></template>
