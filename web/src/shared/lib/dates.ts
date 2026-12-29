import { formatInTimeZone, fromZonedTime } from "date-fns-tz";

export function dateTime(value: string | null | undefined, zone = "UTC") {
  if (!value) return "Не указано";
  return new Intl.DateTimeFormat("ru-RU", {
    dateStyle: "medium",
    timeStyle: "short",
    timeZone: zone,
  }).format(new Date(value));
}

export function calendarDate(value: string | null | undefined) {
  if (!value) return "Не указано";
  return new Intl.DateTimeFormat("ru-RU", { dateStyle: "medium", timeZone: "UTC" }).format(
    new Date(`${value.slice(0, 10)}T12:00:00Z`),
  );
}

export function toLocalInput(value: string | null | undefined, zone: string) {
  return value ? formatInTimeZone(value, zone, "yyyy-MM-dd'T'HH:mm") : "";
}

export function toUTC(value: string, zone: string) {
  if (!value) return null;
  const date = fromZonedTime(value, zone);
  if (
    !Number.isFinite(date.getTime()) ||
    formatInTimeZone(date, zone, "yyyy-MM-dd'T'HH:mm") !== value.slice(0, 16)
  )
    throw new Error("Недопустимое местное время. Выберите другую дату или время.");
  return date.toISOString();
}

export function validateFutureDeadline(value: string, zone: string): true | string {
  if (!value) return true;

  try {
    const utc = toUTC(value, zone);

    if (utc && new Date(utc).getTime() < Date.now()) {
      return "Плановый срок не может быть в прошлом";
    }

    return true;
  } catch {
    return "Недопустимое местное время. Выберите другую дату или время.";
  }
}