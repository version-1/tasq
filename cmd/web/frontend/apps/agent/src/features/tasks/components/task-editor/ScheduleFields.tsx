import type { TaskLabels } from "../../../../lib/taskLabels";
import { formula, frequencies, type Frequency, type Schedule } from "../../schedule";

type Props = {
  text: TaskLabels;
  value: Schedule;
  change: (value: Schedule) => void;
};

export function ScheduleFields({ text, value, change }: Props) {
  const { frequency, time, day, weekday, custom } = value;
  const cron = formula(value);
  function select(next: Frequency) {
    change({ ...value, frequency: next, custom: next === "custom" ? cron || custom : custom,
      time: time || "09:00" });
  }

  return <>
    <label>{text.frequency}
      <select value={frequency} onChange={e => select(e.target.value as Frequency)}>
        {frequencies.map(key => <option key={key} value={key}>{text[key]}</option>)}
      </select>
    </label>
    {frequency === "weekly" && <label>{text.weekday}
      <select value={weekday} onChange={e => change({ ...value, weekday: e.target.value })}>
        {text.days.map((name, index) => <option key={name} value={index}>{name}</option>)}
      </select>
    </label>}
    {frequency === "monthly" && <label>{text.day}
      <select value={day} onChange={e => change({ ...value, day: e.target.value })}>
        {Array.from({ length: 31 }, (_, i) => <option key={i}>{i + 1}</option>)}
      </select>
    </label>}
    {frequency === "hourly" ? <label>{text.minute}
      <select value={time.slice(3)} onChange={e => change({ ...value, time: "09:" + e.target.value })}>
        {Array.from({ length: 60 }, (_, i) => <option key={i}>{String(i).padStart(2, "0")}</option>)}
      </select>
    </label> : frequency !== "once" && frequency !== "custom" &&
      <label>{text.time}<input type="time" required value={time}
        onChange={e => change({ ...value, time: e.target.value })} /></label>}
    {frequency === "custom" && <label>{text.cron}<input required value={custom}
      placeholder="0 9 * * *" onChange={e => change({ ...value, custom: e.target.value })} /></label>}
  </>;
}
