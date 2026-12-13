import inertia from '@inertiajs/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';
import omniaIcons from './vite-icons.js';

export default defineConfig({
    lint: {
        ignorePatterns: [
            'public/**',
            'bootstrap/ssr/**',
            'storage/**',
            'resources/js/components/ui/*',
            'vite-icons.js',
            'postcss.config.js',
        ],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**', 'resources/js/components/ui/*', '.github/**'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: 'resources/js/app.tsx',
            refresh: false,
            detectTls: false,
        }),
        omniaIcons(),
        inertia(),
        react(),
    ]),
    // One React for the app and the OmniaUI wrappers.
    resolve: {
        alias: { '@': `${import.meta.dirname}/resources/js` },
        dedupe: ['react', 'react-dom'],
    },
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
});
