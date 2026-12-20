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
  const to = item.to === '/' ? root : root + item.to;
  return <FooterLinkItem item={{...item, to}} />;
}
