import React, {useEffect} from 'react';
import useBaseUrl from '@docusaurus/useBaseUrl';

// The old page covered several guides. Preserve bookmarks to individual sections.
const sections = new Map([
  ['codex-authentication', 'codex-setup#codex-authentication'],
  ['agent-friendly-tq-usage', 'tasq-tools'],
  ['エージェントが迷わず-tq-を使えるようにする', 'tasq-tools'],
  ['register-a-managed-project', 'project-management#register'],
  ['managed-project-を登録する', 'project-management#register'],
  ['migrate-an-existing-project', 'project-management#migration'],
  ['既存プロジェクトを移行する', 'project-management#migration'],
  ['minimal-codex-permissions', 'codex-permissions#minimal-codex-permissions'],
  ['最小限の-codex-権限設定', 'codex-permissions#minimal-codex-permissions'],
  ['verify-command-permission-coverage', 'codex-permissions#verify-command-permission-coverage'],
  ['コマンド権限のカバレッジを確認する', 'codex-permissions#verify-command-permission-coverage'],
]);

export default function SetupGuideRedirect() {
  const guides = useBaseUrl('/guides/');
  useEffect(() => {
    const section = decodeURIComponent(window.location.hash.slice(1));
    const target = new URL(guides + (sections.get(section) ?? 'codex-setup'), window.location.origin);
    target.search = window.location.search;
    window.location.replace(target.href);
  }, [guides]);
  return <a href={guides + 'codex-setup'}>Codex</a>;
}
