import { localInput, needsOffset, toInstant } from "./schedule";
import { usePreview } from "./usePreview";

export function useStartTime(project: number | undefined, original: string | undefined, now: boolean, input?: string) {
  const clock = usePreview(project, original);
  const zone = clock.data;
  const start = input ?? (zone && original ? localInput(original, zone) : "");
  const candidate = !now && zone ? toInstant(start, zone, original) : undefined;
  // A local abbreviation describes only one instant. Ask the Agent for the
  // offset at the edited date, then verify the converted wall time.
  const lookup = zone && needsOffset(zone) && candidate && candidate !== original;
  const probe = usePreview(lookup ? project : undefined, candidate);
  const corrected = lookup && probe.data ? toInstant(start, probe.data) : candidate;
  const verify = usePreview(lookup && corrected !== candidate ? project : undefined, corrected);
  const resolved = corrected === candidate ? probe : verify;
  const instant = !lookup || (resolved.data && corrected &&
    toInstant(start, resolved.data) === corrected) ? corrected : undefined;
  return {
    clock, zone, instant, start,
    timeZone: (lookup ? resolved.data : zone)?.time_zone,
    invalidStart: !now && !instant && (!lookup || !!resolved.data),
    failure: [clock, probe, verify].find(result => result.error),
  };
}
