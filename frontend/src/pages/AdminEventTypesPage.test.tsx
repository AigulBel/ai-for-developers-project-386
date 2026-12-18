import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import App from '../App';
import { mockApi, problem, seedEventTypes } from '../test/helpers';

const createdType = {
  id: '44444444-4444-4444-8444-444444444444',
  title: 'Парная сессия',
  description: 'Разбор задач вдвоём.',
  durationMinutes: 45,
};

describe('AdminEventTypesPage', () => {
  beforeEach(() => {
    window.history.pushState({}, '', '/admin/event-types');
  });

  it('lists event types and creates a new one', async () => {
    let postedBody: unknown;

    mockApi(({ method, pathname, body }) => {
      if (method === 'GET' && pathname === '/api/event-types') {
        return { body: seedEventTypes };
      }
      if (method === 'POST' && pathname === '/api/event-types') {
        postedBody = body;
        return { status: 201, body: createdType };
      }
      return { status: 404, body: {} };
    });

    const user = userEvent.setup();
    render(<App />);

    expect(
      await screen.findByRole('heading', { name: 'Знакомство' }),
    ).toBeInTheDocument();
    expect(screen.getByText(seedEventTypes[0].description)).toBeInTheDocument();

    const createButton = screen.getByRole('button', {
      name: 'Создать тип встречи',
    });
    await user.click(createButton);
    expect(await screen.findByText('Укажите название типа встречи.')).toBeInTheDocument();
    expect(screen.getByText('Укажите описание типа встречи.')).toBeInTheDocument();
    expect(postedBody).toBeUndefined();

    await user.type(screen.getByLabelText(/^Название/), createdType.title);
    await user.type(screen.getByLabelText(/^Описание/), createdType.description);
    const durationInput = screen.getByLabelText(/^Длительность, минут/);
    await user.clear(durationInput);
    await user.type(durationInput, '45');
    await user.click(screen.getByRole('button', { name: 'Создать тип встречи' }));

    expect(await screen.findByText('Тип встречи создан.')).toBeInTheDocument();
    expect(postedBody).toEqual({
      title: createdType.title,
      description: createdType.description,
      durationMinutes: 45,
    });

    const createdCard = screen
      .getByRole('heading', { name: createdType.title })
      .closest('article');
    expect(createdCard).not.toBeNull();
    expect(within(createdCard as HTMLElement).getByText('45 мин')).toBeInTheDocument();
    expect(screen.getByLabelText(/^Название/)).toHaveValue('');
    expect(screen.getByLabelText(/^Описание/)).toHaveValue('');
  });

  it('shows the API validation message when creation fails', async () => {
    const detail = 'Длительность должна быть от 15 до 540 минут и кратна 15.';
    mockApi(({ method, pathname }) => {
      if (method === 'GET' && pathname === '/api/event-types') {
        return { body: seedEventTypes };
      }
      if (method === 'POST' && pathname === '/api/event-types') {
        return problem(400, 'validation_error', detail, 'Некорректный запрос');
      }
      return { status: 404, body: {} };
    });

    const user = userEvent.setup();
    render(<App />);
    await screen.findByRole('heading', { name: 'Знакомство' });

    await user.type(screen.getByLabelText(/^Название/), createdType.title);
    await user.type(screen.getByLabelText(/^Описание/), createdType.description);
    await user.click(screen.getByRole('button', { name: 'Создать тип встречи' }));

    expect(await screen.findByText(detail)).toBeInTheDocument();
  });
});
