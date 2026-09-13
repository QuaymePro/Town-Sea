import { defineConfig } from 'astro/config';
import tailwind from '@astrojs/tailwind';
import sitemap from '@astrojs/sitemap';

// Production domain for sitemap + canonical URLs. UPDATE BEFORE DEPLOY.
// Placeholder: the real domain must be set in production environment.
const SITE_URL = process.env.SITE_URL || 'https://townandsea.example.com';

// https://astro.build/configuration
export default defineConfig({
  integrations: [
    tailwind(),
    sitemap({
      filter: (page) =>
        !page.includes('/dashboard') &&
        !page.includes('/login') &&
        !page.includes('/register') &&
        !page.includes('/admin') &&
        !page.includes('/api') &&
        !page.includes('/leads') &&
        !page.includes('/properties/new'),
    }),
  ],
  site: SITE_URL,
  server: {
    port: 4321,
  },
  vite: {
    server: {
      port: 4321,
    },
  },
});
