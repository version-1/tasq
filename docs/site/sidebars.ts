import type {SidebarsConfig} from '@docusaurus/plugin-content-docs';

const sidebars: SidebarsConfig = {
  docsSidebar: [
    {
      type: 'category',
      label: 'Getting Started',
      items: [
        'getting-started/overview',
        'getting-started/install',
        'getting-started/agent-tutorial',
        {
          type: 'category',
          label: 'Concepts',
          items: [
            'getting-started/concepts/overview',
            'getting-started/concepts/issue-tracker',
            'getting-started/concepts/orchestrator',
            'getting-started/concepts/software-factory',
            'getting-started/concepts/agent-service',
            {type: 'doc', id: 'getting-started/concepts/web', label: 'Web UI'},
            {type: 'doc', id: 'getting-started/concepts/tq-cli', label: 'CLI'},
          ],
        },
      ],
    },
    {
      type: 'category',
      label: 'Guides',
      items: [
        'guides/project-management',
        'guides/tasq-tools',
        'guides/codex-setup',
        'guides/codex-permissions',
        'guides/codex-autonomy-setup',
        'guides/workflow-configuration',
        'guides/web-ui-operations',
        'guides/agent-tasks',
        'guides/tq-output-stories',
        'guides/recover-blocked-session',
        'guides/update-tasq',
      ],
    },
    {
      type: 'category',
      label: 'Reference',
      items: [
        'reference/cli-reference',
        'reference/api',
        'reference/configuration',
        'reference/schema',
      ],
    },
  ],
};

export default sidebars;
