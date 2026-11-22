import { defineConfig } from 'wxt';

export default defineConfig({
  srcDir: 'src',
  modules: ['@wxt-dev/module-react'],
  manifest: {
    name: 'Matchday',
    description:
      'Premier League countdown, fixtures and table on every new tab.',
    permissions: ['storage'],
  },
});
