import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import Home from './views/Home.vue'
import Catalog from './views/Catalog.vue'
import Contact from './views/Contact.vue'
import Detail from './views/Detail.vue'
import './style.css'
const routes = [
 { path: '/', component: Home },
 { path: '/tours', component: Catalog, props: { type: 'tours', title: 'Curated journeys' } },
 { path: '/safaris', component: Catalog, props: { type: 'tours', title: 'African safaris' } },
 { path: '/destinations', component: Catalog, props: { type: 'destinations', title: 'Explore destinations' } },
 { path: '/hotels', component: Catalog, props: { type: 'hotels', title: 'Exceptional stays' } },
 { path: '/contact', component: Contact },
 { path: '/:type(tours|hotels|destinations)/:slug', component: Detail, props: true },
 { path: '/:pathMatch(.*)*', component: Home }
]
const router = createRouter({ history: createWebHistory(), routes, scrollBehavior: () => ({ top: 0 }) })
createApp(App).use(router).mount('#app')
