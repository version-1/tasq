export function rewriteAttachmentURLs(content: string): string {
  return content.replace(/attachment:\/\/([A-Za-z0-9_-]+)/g, "/tracker/api/v1/attachments/$1/content");
}
