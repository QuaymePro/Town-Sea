import { defineConfig } from 'astro/config';
import tailwind from '@astrojs/tailwind';
import sitemap from '@astrojs/sitemap';
import node from '@astrojs/node';
/* global process */

// Production domain for sitemap + canonical URLs. UPDATE BEFORE DEPLOY.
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
  // static (default): SSR opt-in per page via `export const prerender = false`
  output: 'static',
  adapter: node({
    mode: 'standalone',
  }),
  site: SITE_URL,
  server: {
    port: 4321,
  },
  vite: {
    server: {
      allowedHosts: [
        '.trycloudflare.com'
      ],
    },
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  }
});
