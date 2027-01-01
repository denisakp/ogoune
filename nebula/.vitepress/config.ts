import { defineConfig } from 'vitepress'
import { withMermaid } from 'vitepress-plugin-mermaid'

// Ogoune public docs.
export default withMermaid(defineConfig({
  title: 'Ogoune',
  description: 'Uptime monitoring that confirms before it cries wolf.',
  lang: 'en-US',
  cleanUrls: true,
  lastUpdated: true,

  head: [
    ['link', { rel: 'icon', href: '/logo.png' }],
  ],

  // api/reference.md imports ../../api/openapi/v1.json (repo root, outside srcDir).
  vite: {
    server: {
      fs: {
        allow: ['..'],
      },
    },
  },

  themeConfig: {
    logo: '/logo.png',

    nav: [
      { text: 'Guide', link: '/guide/' },
      { text: 'Self-host', link: '/self-host/' },
      { text: 'API', link: '/api/' },
    ],

    sidebar: {
      '/guide/': [
        {
          text: 'Getting started',
          items: [
            { text: 'Introduction', link: '/guide/' },
            { text: 'Quickstart', link: '/guide/quickstart' },
            { text: 'Core concepts', link: '/guide/concepts' },
          ],
        },
        {
          text: 'Monitoring',
          items: [
            { text: 'Monitor types', link: '/guide/monitor-types' },
            { text: 'Incidents & confirmation', link: '/guide/incidents' },
            { text: 'Notifications', link: '/guide/notifications' },
            { text: 'Escalation', link: '/guide/escalation' },
            { text: 'Maintenance windows', link: '/guide/maintenance-windows' },
            { text: 'Toolbox', link: '/guide/toolbox' },
          ],
        },
        {
          text: 'Organization',
          items: [
            { text: 'Tags & components', link: '/guide/tags-components' },
          ],
        },
        {
          text: 'Status pages & reporting',
          items: [
            { text: 'Public status pages', link: '/guide/status-pages' },
            { text: 'Dashboards', link: '/guide/dashboards' },
            { text: 'Scheduled reports', link: '/guide/reports' },
            { text: 'Announcements', link: '/guide/announcements' },
          ],
        },
        {
          text: 'Account & API',
          items: [
            { text: 'API keys & 2FA', link: '/guide/api-access' },
            { text: 'Privacy & your data', link: '/guide/privacy' },
            { text: 'Bulk import/export', link: '/guide/import-export' },
          ],
        },
      ],
      '/self-host/': [
        {
          text: 'Self-hosting',
          items: [
            { text: 'Overview', link: '/self-host/' },
            { text: 'Single instance (SQLite)', link: '/self-host/single-instance' },
            { text: 'PostgreSQL + Redis', link: '/self-host/production' },
            { text: 'Configuration', link: '/self-host/configuration' },
            { text: 'Encryption keys & Vault', link: '/self-host/encryption-keys' },
            { text: 'Host agent', link: '/self-host/agent' },
            { text: 'Probes (multi-location)', link: '/self-host/probes' },
            { text: 'Cloud integrations', link: '/self-host/cloud-integrations' },
            { text: 'Observability (Prometheus)', link: '/self-host/observability' },
            { text: 'Upgrading', link: '/self-host/upgrading' },
            { text: 'Troubleshooting', link: '/self-host/troubleshooting' },
            { text: 'Compatibility', link: '/self-host/compatibility' },
          ],
        },
      ],
      '/api/': [
        {
          text: 'API',
          items: [
            { text: 'Overview', link: '/api/' },
            { text: 'Reference', link: '/api/reference' },
          ],
        },
      ],
    },

    socialLinks: [
      { icon: 'github', link: 'https://github.com/denisakp/ogoune' },
    ],

    editLink: {
      pattern: 'https://github.com/denisakp/ogoune/edit/main/nebula/:path',
      text: 'Edit this page on GitHub',
    },

    search: {
      provider: 'local',
    },

    footer: {
      message: 'Open source under Apache 2.0.',
      copyright: 'Copyright © Ogoune',
    },
  },
}))
