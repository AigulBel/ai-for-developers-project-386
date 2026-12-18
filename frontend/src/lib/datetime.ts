import dayjs from 'dayjs';
import timezone from 'dayjs/plugin/timezone';
import utc from 'dayjs/plugin/utc';
import 'dayjs/locale/ru';

dayjs.extend(utc);
dayjs.extend(timezone);
dayjs.locale('ru');

export const OWNER_TIME_ZONE = 'Europe/Moscow';
export const OWNER_TIME_ZONE_LABEL = 'Москва (Europe/Moscow, UTC+3)';

export function formatMoscowTime(iso: string): string {
  return dayjs(iso).tz(OWNER_TIME_ZONE).format('HH:mm');
}

export function formatMoscowDate(iso: string): string {
  return dayjs(iso).tz(OWNER_TIME_ZONE).format('D MMMM YYYY');
}

export function formatMoscowDateTime(iso: string): string {
  return dayjs(iso).tz(OWNER_TIME_ZONE).format('D MMMM YYYY, HH:mm');
}

export function formatDayLabel(date: string): string {
  return dayjs(`${date}T12:00:00+03:00`).format('dddd, D MMMM');
}

export function formatDayShort(date: string): string {
  return dayjs(`${date}T12:00:00+03:00`).format('D MMMM');
}

export function formatTimeRange(startIso: string, endIso: string): string {
  return `${formatMoscowTime(startIso)}–${formatMoscowTime(endIso)}`;
}
