import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import App from '../App';
import { firstEventType, makeUpcomingBooking, mockApi } from '../test/helpers';

const annaBooking = makeUpcomingBooking({
  id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
  guestName: 'Анна',
  guestContact: 'anna@example.com',
});

const borisBooking = makeUpcomingBooking({
  id: 'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb',
  start: '2026-12-19T11:00:00+03:00',
  end: '2026-12-19T11:30:00+03:00',
  guestName: 'Борис',
  guestContact: '+7 900 000-00-00',
});

const veraBooking = makeUpcomingBooking({
  id: 'cccccccc-cccc-4ccc-8ccc-cccccccccccc',
  start: '2026-12-20T10:00:00+03:00',
  end: '2026-12-20T10:30:00+03:00',
  guestName: 'Вера',
  guestContact: 'vera@example.com',
});

describe('AdminBookingsPage', () => {
  beforeEach(() => {
    window.history.pushState({}, '', '/admin/bookings');
  });

  it('shows upcoming bookings and refreshes them on demand', async () => {
    let calls = 0;

    mockApi(({ method, pathname }) => {
      if (method === 'GET' && pathname === '/api/bookings') {
        calls += 1;
        return {
          body: calls === 1 ? [annaBooking, borisBooking] : [annaBooking, borisBooking, veraBooking],
        };
      }
      return { status: 404, body: {} };
    });

    const user = userEvent.setup();
    render(<App />);

    expect(await screen.findByText('Анна')).toBeInTheDocument();
    expect(screen.getByText(/Europe\/Moscow/)).toBeInTheDocument();

    let rows = screen.getAllByRole('row');
    expect(rows).toHaveLength(3);
    expect(within(rows[1]).getByText(firstEventType.title)).toBeInTheDocument();
    expect(within(rows[1]).getByText(/19 декабря 2026, 09:00–09:30 \(МСК\)/)).toBeInTheDocument();
    expect(within(rows[1]).getByText('30 мин')).toBeInTheDocument();
    expect(within(rows[1]).getByText('anna@example.com')).toBeInTheDocument();
    expect(within(rows[2]).getByText('Борис')).toBeInTheDocument();
    expect(within(rows[2]).getByText('+7 900 000-00-00')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Обновить' }));

    await waitFor(() => expect(calls).toBe(2));
    expect(await screen.findByText('Вера')).toBeInTheDocument();
    rows = screen.getAllByRole('row');
    expect(rows).toHaveLength(4);
  });
});
