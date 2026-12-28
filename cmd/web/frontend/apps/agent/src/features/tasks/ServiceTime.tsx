import { displayTime, needsOffset } from "./schedule";
import { usePreview } from "./usePreview";
import type { SchedulePreview } from "../../lib/generated/agent";

type Props = { project: number; instant: string | null; zone?: SchedulePreview };

export function ServiceTime({ project, instant, zone }: Props) {
  const lookup = instant && zone && needsOffset(zone) && instant !== zone.scheduled_at;
  const exact = usePreview(lookup ? project : undefined, instant ?? undefined);
  if (!instant) return <>—</>;
  return <time dateTime={instant}>{exact.error ? "—" : displayTime(instant, lookup ? exact.data : zone)}</time>;
}
