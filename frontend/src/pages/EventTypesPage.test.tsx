import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import App from '../App';
import { firstEventType, makeAvailability, mockApi, seedEventTypes } from '../test/helpers';

describe('EventTypesPage', () => {
  it('shows event types and opens the booking calendar', async () => {
    window.history.pushState({}, '', '/');
    const fetchMock = mockApi(({ method, pathname }) => {
      if (method === 'GET' && pathname === '/api/event-types') {
        return { body: seedEventTypes };
      }
      if (
        method === 'GET' &&
        pathname === `/api/event-types/${firstEventType.id}/availability`
      ) {
        return { body: makeAvailability(firstEventType) };
      }
      return { status: 404, body: {} };
    });

    const user = userEvent.setup();
    render(<App />);

    expect(
      await screen.findByRole('heading', { name: 'Знакомство' }),
    ).toBeInTheDocument();
    expect(screen.getByText(firstEventType.description)).toBeInTheDocument();
    expect(screen.getByText('30 мин')).toBeInTheDocument();
    expect(screen.getByText(/Europe\/Moscow/)).toBeInTheDocument();

    const card = screen
      .getByRole('heading', { name: 'Знакомство' })
      .closest('article');
    expect(card).not.toBeNull();
    await user.click(
      within(card as HTMLElement).getByRole('button', { name: 'Выбрать время' }),
    );

    expect(window.location.pathname).toBe(`/book/${firstEventType.id}`);
    expect(await screen.findByText(/Окно записи:/)).toBeInTheDocument();
    expect(fetchMock).toHaveBeenCalled();
  });
});
