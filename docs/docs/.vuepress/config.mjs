import { defineUserConfig } from 'vuepress'
import { viteBundler } from '@vuepress/bundler-vite'
import { defaultTheme } from '@vuepress/theme-default'
import { searchPlugin } from '@vuepress/plugin-search'
import config from './config/index.js'

export default defineUserConfig({
    base: '/hitrix/',
    title: 'Hitrix - golang framework',
    description: 'Golang Framework for high traffic applications. Designed for speed up development time.',
    head: [
        ['link', { rel: 'shortcut icon', href: '/hitrix/logo-favicon.png' }],
        ['meta', { name: 'theme-color', content: '#D7A318' }],
        ['meta', { name: 'apple-mobile-web-app-capable', content: 'yes' }],
        ['meta', { name: 'apple-mobile-web-app-status-bar-style', content: 'black' }],
    ],
    bundler: viteBundler({
        viteOptions: {
            // Theme helpers import VuePress aliases and must be bundled for SSR.
            ssr: { noExternal: [/^@vuepress\//] },
        },
    }),
    theme: defaultTheme({
        hostname: 'https://coretrix.github.io',
        socialLinks: [{ icon: 'github', link: 'https://github.com/coretrix/hitrix' }],
        logo: '/logo-favicon-90x90.png',
        editLink: { pattern: 'https://github.com/coretrix/hitrix/edit/main/docs/docs/:path' },
        lastUpdated: true,
        navbar: config.Navigation,
        sidebar: config.Sidebar,
        themePlugins: {
            backToTop: true,
            mediumZoom: true,
        },
    }),
    plugins: [
        searchPlugin(config.Search),
    ],
})
