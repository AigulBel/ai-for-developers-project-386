import { vi } from 'vitest';
import type {
  Availability,
  AvailabilityDay,
  Booking,
  EventType,
  Slot,
  UpcomingBooking,
} from '../api';

export const firstEventType: EventType = {
  id: '11111111-1111-4111-8111-111111111111',
  title: 'Знакомство',
  description: 'Короткая встреча, чтобы обсудить задачу.',
  durationMinutes: 30,
};

export const seedEventTypes: EventType[] = [
  firstEventType,
  {
    id: '22222222-2222-4222-8222-222222222222',
    title: 'Консультация',
    description: 'Подробный разбор вопроса.',
    durationMinutes: 60,
  },
  {
    id: '33333333-3333-4333-8333-333333333333',
    title: 'Глубокая сессия',
    description: 'Длительная встреча для большого объёма работы.',
    durationMinutes: 90,
  },
];

export const FIRST_WINDOW_DATE = '2026-12-19';

export function addDays(date: string, days: number): string {
  const value = new Date(`${date}T00:00:00Z`);
  value.setUTCDate(value.getUTCDate() + days);
  return value.toISOString().slice(0, 10);
}

export function makeSlot(date: string, start: string, end: string, available = true): Slot {
  return {
    start: `${date}T${start}:00+03:00`,
    end: `${date}T${end}:00+03:00`,
    available,
  };
}

export function makeAvailability(
  eventType: EventType,
  options: { days?: number; slotsForDay?: (dayIndex: number, date: string) => Slot[] } = {},
): Availability {
  const dayCount = options.days ?? 14;
  const slotsForDay =
    options.slotsForDay ??
    ((_dayIndex: number, date: string) => [
      makeSlot(date, '09:00', '09:30'),
      makeSlot(date, '09:30', '10:00'),
    ]);

  const days: AvailabilityDay[] = Array.from({ length: dayCount }, (_value, dayIndex) => {
    const date = addDays(FIRST_WINDOW_DATE, dayIndex);
    return { date, slots: slotsForDay(dayIndex, date) };
  });

  return {
    eventType,
    timeZone: 'Europe/Moscow',
    windowStart: FIRST_WINDOW_DATE,
    windowEnd: addDays(FIRST_WINDOW_DATE, dayCount - 1),
    days,
  };
}

export function makeBooking(overrides: Partial<Booking> = {}): Booking {
  return {
    id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
    eventTypeId: firstEventType.id,
    start: `${FIRST_WINDOW_DATE}T09:00:00+03:00`,
    end: `${FIRST_WINDOW_DATE}T09:30:00+03:00`,
    guestName: 'Анна',
    guestContact: 'anna@example.com',
    createdAt: '2026-12-18T12:00:00+03:00',
    ...overrides,
  };
}

export function makeUpcomingBooking(overrides: Partial<UpcomingBooking> = {}): UpcomingBooking {
  const base = makeBooking();
  return {
    id: base.id,
    start: base.start,
    end: base.end,
    guestName: base.guestName,
    guestContact: base.guestContact,
    createdAt: base.createdAt,
    eventType: firstEventType,
    ...overrides,
  };
}

export interface MockRequest {
  method: string;
  pathname: string;
  search: string;
  body: unknown;
}

export interface MockResult {
  status?: number;
  body?: unknown;
  contentType?: string;
}

export function mockApi(
  handler: (request: MockRequest) => MockResult | Promise<MockResult>,
) {
  const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const request = input instanceof Request ? input : new Request(String(input), init);
    const method = request.method.toUpperCase();
    const url = new URL(request.url);
    let body: unknown;

    if (method !== 'GET' && method !== 'HEAD') {
      const text = await request.text();
      if (text !== '') {
        try {
          body = JSON.parse(text);
        } catch {
          body = text;
        }
      }
    }

    const result = await handler({
      method,
      pathname: url.pathname,
      search: url.search,
      body,
    });
    const status = result.status ?? 200;
    const responseBody = result.body === undefined ? null : JSON.stringify(result.body);
    return new Response(responseBody, {
      status,
      headers: {
        'Content-Type': result.contentType ?? 'application/json',
      },
    });
  });

  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

export function problem(status: number, code: string, detail: string, title = 'Ошибка') {
  return {
    status,
    contentType: 'application/problem+json',
    body: {
      type: 'about:blank',
      title,
      status,
      detail,
      code,
    },
  };
}
