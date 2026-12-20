import React from 'react';
import {useLayoutDoc} from '@docusaurus/plugin-content-docs/client';
import DefaultNavbarItem from '@theme/NavbarItem/DefaultNavbarItem';
import type {Props} from '@theme/NavbarItem/DocNavbarItem';

// The stock item highlights every link sharing the active document's sidebar.
export default function DocNavbarItem({docId, docsPluginId, ...props}: Props) {
  const doc = useLayoutDoc(docId, docsPluginId);
  if (!doc || doc.unlisted) {
    return null;
  }
  return <DefaultNavbarItem {...props} exact to={doc.path} />;
}
