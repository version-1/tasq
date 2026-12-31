import React from 'react';
import {useActiveVersion} from '@docusaurus/plugin-content-docs/client';
import FooterLinkItem from '@theme-original/Footer/LinkItem';
import type {Props} from '@theme/Footer/LinkItem';

export default function VersionedFooterLinkItem({item}: Props) {
  const version = useActiveVersion(undefined);
  if (!item.to || !version || version.isLast) {
    return <FooterLinkItem item={item} />;
  }

  const root = version.path.replace(/\/$/, '');
  // Archived versions predate the project management guide.
  const path = item.to === '/guides/project-management' ? '/guides/workflow-configuration' : item.to;
  const to = path === '/' ? root : root + path;
  return <FooterLinkItem item={{...item, to}} />;
}
