const bounds = [[0, 59], [0, 23], [1, 31], [1, 12], [0, 6]];

export function validCron(value: string) {
  const fields = value.trim().split(/ +/);
  return fields.length === bounds.length && fields.every((field, index) => {
    const [min, max] = bounds[index];
    return field.split(",").every(part => {
      const match = /^(\*|\d+)(?:-(\d+))?(?:\/([1-9]\d*))?$/.exec(part);
      if (!match) return false;
      const [, start, end = start] = match;
      if (start === "*") return end === "*";
      const width = String(max).length;
      return start.length <= width && end.length <= width &&
        min <= Number(start) && Number(start) <= Number(end) && Number(end) <= max;
    });
  });
}

export function localInput(instant: string) {
  const date = new Date(instant);
  return new Date(date.getTime() - date.getTimezoneOffset() * 60000).toISOString().slice(0, 23);
}

export function displayTime(instant: string | null) {
  return instant ? new Date(instant).toLocaleString() : "—";
}
