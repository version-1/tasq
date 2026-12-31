import React from 'react';
import {useActiveVersion, useLayoutDoc} from '@docusaurus/plugin-content-docs/client';
import DefaultNavbarItem from '@theme/NavbarItem/DefaultNavbarItem';
import type {Props} from '@theme/NavbarItem/DocNavbarItem';

// The stock item highlights every link sharing the active document's sidebar.
export default function DocNavbarItem({docId, docsPluginId, ...props}: Props) {
  const version = useActiveVersion(docsPluginId);
  const guide = docId === 'guides/project-management' && version && !version.isLast
    ? 'guides/workflow-configuration'
    : docId;
  const doc = useLayoutDoc(guide, docsPluginId);
  if (!doc || doc.unlisted) {
    return null;
  }
  return <DefaultNavbarItem {...props} exact to={doc.path} />;
}
