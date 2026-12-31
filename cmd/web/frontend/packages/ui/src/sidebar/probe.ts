export async function probe(service: string, signal: AbortSignal): Promise<string | null> {
  const options = { signal, cache: "no-store", credentials: "omit", redirect: "error" } as const;
  const config = await fetch("/ui/peer", options);
  if (!config.ok) return null;

  const origin = new URL(await config.text());
  if (!["http:", "https:"].includes(origin.protocol) || origin.href !== origin.origin + "/") return null;

  const response = await fetch(origin.origin + "/ui/health", options);
  return response.ok && await response.text() === service ? origin.origin : null;
}
