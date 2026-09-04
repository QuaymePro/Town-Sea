import { defineConfig } from 'astro/config';
import tailwind from '@astrojs/tailwind';

// https://astro.build/configuration
export default defineConfig({
  integrations: [tailwind()],
  server: {
    port: 4321,
  },
  vite: {
    server: {
      port: 4321,
    },
  },
});
