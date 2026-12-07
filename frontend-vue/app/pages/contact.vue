<script setup>
const api = useApi()
const form = reactive({
  name: '',
  email: '',
  phone: '',
  interest: 'General Inquiry',
  message: '',
  website: '',
})
const busy = ref(false)
const submitted = ref(false)
const message = ref('')

const contactInfo = [
  {
    title: 'Visit Our Office',
    details: ['Peponi Road, Nairobi, Kenya', 'Level 4, Riverside Plaza'],
    link: 'https://maps.google.com',
  },
  {
    title: 'Talk to Us',
    details: ['+254 704 521 408', '+254 113491403'],
    link: 'tel:+254704521408',
  },
  {
    title: 'Email Us',
    details: ['info@nyletravel.com', 'concierge@nyletravel.com'],
    link: 'mailto:info@nyletravel.com',
  },
  {
    title: 'Office Hours',
    details: ['Mon - Fri: 8:00 AM - 6:00 PM', 'Sat: 9:00 AM - 1:00 PM'],
  },
]

async function submit() {
  busy.value = true
  message.value = ''

  try {
    await api('/contact', { method: 'POST', body: form })
    submitted.value = true
    Object.assign(form, {
      name: '',
      email: '',
      phone: '',
      interest: 'General Inquiry',
      message: '',
      website: '',
    })
  } catch (error) {
    message.value = error?.data?.message || 'Failed to send message. Please try again.'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="bg-white">
    <section class="relative flex min-h-[55vh] items-center justify-center overflow-hidden bg-gray-900 text-center text-white">
      <img src="https://picsum.photos/seed/nyle_contact/1920/1080" alt="" class="absolute inset-0 h-full w-full object-cover opacity-60">
      <div class="absolute inset-0 bg-gradient-to-b from-gray-900/70 via-gray-900/50 to-gray-900/70" />
      <div class="relative z-10 px-4 py-24">
        <h1 class="mb-4 font-serif text-5xl font-bold md:text-7xl">Contact Us</h1>
        <p class="text-lg text-gray-200 md:text-xl">
          Our luxury travel consultants are ready to craft your dream African journey.
        </p>
      </div>
    </section>

    <section class="py-24">
      <div class="container mx-auto grid gap-16 px-4 lg:grid-cols-3">
        <div class="space-y-12">
          <div class="space-y-4">
            <h2 class="font-serif text-3xl leading-tight text-gray-900">Get in Touch</h2>
            <p class="leading-relaxed text-gray-600">
              Have a question or ready to start planning? Reach out to us through any of these channels.
            </p>
          </div>
          <div class="grid gap-8 sm:grid-cols-2 lg:grid-cols-1">
            <article v-for="info in contactInfo" :key="info.title" class="flex">
              <div class="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-primary-50 text-xl text-primary-600 transition-colors group-hover:bg-primary-600 group-hover:text-white" aria-hidden="true">
                {{ info.title === 'Visit Our Office' ? '⌖' : info.title === 'Talk to Us' ? '☎' : info.title === 'Email Us' ? '✉' : '◷' }}
              </div>
              <div class="ml-6">
                <h3 class="mb-2 text-lg font-semibold text-gray-900">{{ info.title }}</h3>
                <component
                  :is="info.link ? 'a' : 'div'"
                  v-for="detail in info.details"
                  :key="detail"
                  :href="info.link"
                  class="mb-1 block text-sm italic leading-relaxed text-gray-600"
                >{{ detail }}</component>
              </div>
            </article>
          </div>
        </div>

        <div class="lg:col-span-2">
          <div class="rounded-[40px] border border-gray-100 bg-white p-8 shadow-2xl md:p-12">
            <div class="mb-8 flex items-center gap-4">
              <div class="flex h-10 w-10 items-center justify-center rounded-full bg-primary-500 text-white" aria-hidden="true">✉</div>
              <h3 class="font-serif text-2xl text-gray-900">Send us a Message</h3>
            </div>

            <div v-if="submitted" class="rounded-3xl border border-green-100 bg-green-50 p-12 text-center">
              <div class="mx-auto mb-6 flex h-20 w-20 items-center justify-center rounded-full bg-green-500 text-4xl text-white shadow-lg" aria-hidden="true">✓</div>
              <h3 class="mb-4 font-serif text-3xl text-gray-900">Message Sent Successfully</h3>
              <p class="mx-auto mb-8 max-w-md text-gray-600">
                Thank you for reaching out to Nyle Travel. Our luxury travel consultants will get back to you within 24 hours.
              </p>
              <button type="button" class="rounded-xl border border-primary-600 px-6 py-3 font-semibold text-primary-700 hover:bg-primary-50" @click="submitted = false">
                Send Another Message
              </button>
            </div>

            <form v-else class="space-y-6" @submit.prevent="submit">
              <div class="grid gap-6 md:grid-cols-2">
                <label class="grid gap-2 text-sm font-medium text-gray-700">
                  Full Name
                  <input v-model.trim="form.name" required type="text" name="name" autocomplete="name" placeholder="your name" class="rounded-2xl border border-gray-200 bg-gray-50 px-5 py-4 outline-none transition focus:border-primary-500 focus:ring-2 focus:ring-primary-500/20">
                </label>
                <label class="grid gap-2 text-sm font-medium text-gray-700">
                  Email Address
                  <input v-model.trim="form.email" required type="email" name="email" autocomplete="email" placeholder="your email" class="rounded-2xl border border-gray-200 bg-gray-50 px-5 py-4 outline-none transition focus:border-primary-500 focus:ring-2 focus:ring-primary-500/20">
                </label>
              </div>
              <div class="grid gap-6 md:grid-cols-2">
                <label class="grid gap-2 text-sm font-medium text-gray-700">
                  Phone Number
                  <input v-model.trim="form.phone" type="tel" name="phone" autocomplete="tel" placeholder="phone number" class="rounded-2xl border border-gray-200 bg-gray-50 px-5 py-4 outline-none transition focus:border-primary-500 focus:ring-2 focus:ring-primary-500/20">
                </label>
                <label class="grid gap-2 text-sm font-medium text-gray-700">
                  Interest
                  <select v-model="form.interest" name="interest" class="cursor-pointer appearance-none rounded-2xl border border-gray-200 bg-gray-50 px-5 py-4 outline-none transition focus:border-primary-500 focus:ring-2 focus:ring-primary-500/20">
                    <option>General Inquiry</option>
                    <option>Luxury Safari Booking</option>
                    <option>Beach Holiday Packages</option>
                    <option>Corporate Travel</option>
                    <option>Honeymoon Special</option>
                  </select>
                </label>
              </div>
              <label class="grid gap-2 text-sm font-medium text-gray-700">
                Your Message
                <textarea v-model.trim="form.message" required rows="5" name="message" placeholder="Tell us about your dream trip..." class="resize-none rounded-2xl border border-gray-200 bg-gray-50 px-5 py-4 outline-none transition focus:border-primary-500 focus:ring-2 focus:ring-primary-500/20" />
              </label>
              <input v-model="form.website" class="honeypot" tabindex="-1" autocomplete="off">
              <p v-if="message" class="text-sm text-red-600" role="status">{{ message }}</p>
              <button type="submit" :disabled="busy" class="mt-4 inline-flex w-full items-center justify-center gap-2 rounded-2xl bg-primary-600 px-8 py-4 text-sm font-semibold text-white shadow-lg transition hover:bg-primary-700 disabled:cursor-wait disabled:opacity-60">
                {{ busy ? 'Sending...' : 'Send Inquiry' }}
                <span aria-hidden="true">›</span>
              </button>
              <p class="mt-6 text-center text-xs text-gray-400">
                By submitting this form, you agree to our
                <NuxtLink to="/privacy" class="underline transition-colors hover:text-primary-500">Privacy Policy</NuxtLink>.
              </p>
            </form>
          </div>
        </div>
      </div>
    </section>

    <section class="relative h-[600px] overflow-hidden grayscale opacity-80 transition-all duration-1000 hover:grayscale-0 hover:opacity-100">
      <iframe
        src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d15955.5!2d36.8!3d-1.2!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x182f1!2sNairobi!5e0!3m2!1sen!2ske!4v1!5m2!1sen!2ske"
        title="Nairobi"
        width="100%"
        height="100%"
        style="border: 0"
        allowfullscreen
        loading="lazy"
      />
      <div class="pointer-events-none absolute inset-x-0 top-0 h-24 bg-gradient-to-b from-white to-transparent" />
      <div class="pointer-events-none absolute inset-x-0 bottom-0 h-24 bg-gradient-to-t from-white to-transparent" />
    </section>
  </main>
</template>
