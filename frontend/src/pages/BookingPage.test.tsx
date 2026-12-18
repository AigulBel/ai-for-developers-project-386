import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import App from '../App';
import {
  FIRST_WINDOW_DATE,
  firstEventType,
  makeAvailability,
  makeBooking,
  makeSlot,
  mockApi,
  problem,
  seedEventTypes,
} from '../test/helpers';

const availabilityPath = `/api/event-types/${firstEventType.id}/availability`;

function getDay(date = FIRST_WINDOW_DATE): HTMLElement {
  const day = document.querySelector<HTMLElement>(`[data-date="${date}"]`);
  if (!day) {
    throw new Error(`Day ${date} was not rendered`);
  }
  return day;
}

async function openBookingPage() {
  render(<App />);
  await screen.findByRole('heading', { name: 'Знакомство' });
  await screen.findByText(/Окно записи:/);
}

async function selectFirstSlotAndFillForm(user: ReturnType<typeof userEvent.setup>) {
  await user.click(within(getDay()).getByRole('button', { name: '09:00' }));
  await user.type(screen.getByLabelText(/^Ваше имя/), 'Анна');
  await user.type(screen.getByLabelText(/^Контакт \(email или телефон\)/), 'anna@example.com');
}

describe('BookingPage', () => {
  beforeEach(() => {
    window.history.pushState({}, '', `/book/${firstEventType.id}`);
  });

  it('renders 14 days, disables busy slots, and creates a booking', async () => {
    const booking = makeBooking();
    let postedBody: unknown;

    mockApi(({ method, pathname, body }) => {
      if (method === 'GET' && pathname === availabilityPath) {
        return {
          body: makeAvailability(firstEventType, {
            slotsForDay: (_dayIndex, date) => [
              makeSlot(date, '09:00', '09:30'),
              makeSlot(date, '09:30', '10:00', false),
            ],
          }),
        };
      }
      if (method === 'POST' && pathname === '/api/bookings') {
        postedBody = body;
        return { status: 201, body: booking };
      }
      if (method === 'GET' && pathname === '/api/event-types') {
        return { body: seedEventTypes };
      }
      return { status: 404, body: {} };
    });

    const user = userEvent.setup();
    await openBookingPage();

    expect(document.querySelectorAll('[data-date]')).toHaveLength(14);
    expect(screen.getByText(/Europe\/Moscow/)).toBeInTheDocument();

    const firstDay = getDay();
    const freeSlot = within(firstDay).getByRole('button', { name: '09:00' });
    const busySlot = within(firstDay).getByRole('button', { name: /09:30/ });

    expect(freeSlot).toBeEnabled();
    expect(busySlot).toBeDisabled();
    expect(within(busySlot).getByText('занято')).toBeInTheDocument();

    await user.click(freeSlot);
    expect(freeSlot).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByText(/19 декабря 2026, 09:00–09:30/)).toBeInTheDocument();

    await user.type(screen.getByLabelText(/^Ваше имя/), 'Анна');
    await user.type(screen.getByLabelText(/^Контакт \(email или телефон\)/), 'anna@example.com');
    await user.click(screen.getByRole('button', { name: 'Забронировать' }));

    expect(
      await screen.findByRole('heading', { name: 'Вы записаны' }),
    ).toBeInTheDocument();
    expect(postedBody).toEqual({
      eventTypeId: firstEventType.id,
      start: `${FIRST_WINDOW_DATE}T09:00:00+03:00`,
      guestName: 'Анна',
      guestContact: 'anna@example.com',
    });
    expect(screen.getByText(/19 декабря 2026, 09:00–09:30 \(МСК\)/)).toBeInTheDocument();
    expect(screen.getByText('Анна')).toBeInTheDocument();
    expect(screen.getByText('anna@example.com')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'К началу' }));
    expect(window.location.pathname).toBe('/');
    expect(
      await screen.findByRole('heading', { name: 'Запись на встречу' }),
    ).toBeInTheDocument();
  });

  it('validates guest fields before sending the booking', async () => {
    let postCalls = 0;
    mockApi(({ method, pathname }) => {
      if (method === 'GET' && pathname === availabilityPath) {
        return { body: makeAvailability(firstEventType) };
      }
      if (method === 'POST' && pathname === '/api/bookings') {
        postCalls += 1;
        return { status: 201, body: makeBooking() };
      }
      return { status: 404, body: {} };
    });

    const user = userEvent.setup();
    await openBookingPage();

    await user.click(within(getDay()).getByRole('button', { name: '09:00' }));
    await user.click(screen.getByRole('button', { name: 'Забронировать' }));

    expect(await screen.findByText('Укажите имя.')).toBeInTheDocument();
    expect(
      screen.getByText('Укажите контакт (email или телефон).'),
    ).toBeInTheDocument();
    expect(postCalls).toBe(0);
  });

  it.each([
    {
      status: 409,
      code: 'slot_conflict',
      detail: 'Выбранное время пересекается с уже существующей записью.',
      expected: /Это время уже занято/,
    },
    {
      status: 422,
      code: 'slot_unavailable',
      detail: 'Выбранное время вне окна записи.',
      expected: /Это время недоступно для записи/,
    },
  ])(
    'refreshes availability after a $status $code response',
    async ({ status, code, detail, expected }) => {
      let availabilityCalls = 0;

      mockApi(({ method, pathname }) => {
        if (method === 'GET' && pathname === availabilityPath) {
          availabilityCalls += 1;
          const slotAvailable = availabilityCalls === 1;
          return {
            body: makeAvailability(firstEventType, {
              slotsForDay: (_dayIndex, date) => [
                makeSlot(date, '09:00', '09:30', slotAvailable),
              ],
            }),
          };
        }
        if (method === 'POST' && pathname === '/api/bookings') {
          return problem(status, code, detail);
        }
        return { status: 404, body: {} };
      });

      const user = userEvent.setup();
      await openBookingPage();
      await selectFirstSlotAndFillForm(user);
      await user.click(screen.getByRole('button', { name: 'Забронировать' }));

      expect(await screen.findByText(expected)).toBeInTheDocument();
      await waitFor(() => expect(availabilityCalls).toBe(2));
      await waitFor(() =>
        expect(within(getDay()).getByRole('button', { name: /09:00/ })).toBeDisabled(),
      );
      expect(
        screen.queryByRole('heading', { name: 'Вы записаны' }),
      ).not.toBeInTheDocument();
      expect(screen.getByRole('button', { name: 'Забронировать' })).toBeDisabled();
    },
  );

  it('shows a not found state when the event type does not exist', async () => {
    mockApi(({ method, pathname }) => {
      if (method === 'GET' && pathname === availabilityPath) {
        return problem(404, 'event_type_not_found', 'Тип встречи не найден.');
      }
      return { status: 404, body: {} };
    });

    render(<App />);

    expect(await screen.findByText('Тип встречи не найден')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'К началу' })).toBeInTheDocument();
  });
});
