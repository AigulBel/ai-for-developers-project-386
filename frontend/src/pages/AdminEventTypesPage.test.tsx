import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import App from '../App';
import { mockApi, problem, seedEventTypes } from '../test/helpers';

const createdType = {
  id: 'pair-session',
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
    expect(await screen.findByText('Укажите ID типа встречи.')).toBeInTheDocument();
    expect(screen.getByText('Укажите название типа встречи.')).toBeInTheDocument();
    expect(screen.getByText('Укажите описание типа встречи.')).toBeInTheDocument();
    expect(postedBody).toBeUndefined();

    await user.type(screen.getByLabelText(/^ID/), `  ${createdType.id}  `);
    await user.type(screen.getByLabelText(/^Название/), createdType.title);
    await user.type(screen.getByLabelText(/^Описание/), createdType.description);
    const durationInput = screen.getByLabelText(/^Длительность, минут/);
    await user.clear(durationInput);
    await user.type(durationInput, '45');
    await user.click(screen.getByRole('button', { name: 'Создать тип встречи' }));

    expect(await screen.findByText('Тип встречи создан.')).toBeInTheDocument();
    expect(postedBody).toEqual({
      id: createdType.id,
      title: createdType.title,
      description: createdType.description,
      durationMinutes: 45,
    });

    const createdCard = screen
      .getByRole('heading', { name: createdType.title })
      .closest('article');
    expect(createdCard).not.toBeNull();
    expect(within(createdCard as HTMLElement).getByText('45 мин')).toBeInTheDocument();
    expect(within(createdCard as HTMLElement).getByText(createdType.id)).toBeInTheDocument();
    expect(screen.getByLabelText(/^ID/)).toHaveValue('');
    expect(screen.getByLabelText(/^Название/)).toHaveValue('');
    expect(screen.getByLabelText(/^Описание/)).toHaveValue('');
  });

  it.each([
    ['uppercase letters', 'Intro'],
    ['space', 'my type'],
    ['underscore', 'my_type'],
    ['leading hyphen', '-intro'],
    ['trailing hyphen', 'intro-'],
    ['double hyphen', 'deep--session'],
    ['too long', 'a'.repeat(65)],
  ])('validates the ID format for %s before sending the request', async (_label, invalidID) => {
    let postCalls = 0;
    mockApi(({ method, pathname }) => {
      if (method === 'GET' && pathname === '/api/event-types') {
        return { body: seedEventTypes };
      }
      if (method === 'POST' && pathname === '/api/event-types') {
        postCalls += 1;
        return { status: 201, body: createdType };
      }
      return { status: 404, body: {} };
    });

    const user = userEvent.setup();
    render(<App />);
    await screen.findByRole('heading', { name: 'Знакомство' });

    await user.type(screen.getByLabelText(/^ID/), invalidID);
    await user.type(screen.getByLabelText(/^Название/), createdType.title);
    await user.type(screen.getByLabelText(/^Описание/), createdType.description);
    await user.click(screen.getByRole('button', { name: 'Создать тип встречи' }));

    expect(
      await screen.findByText(/ID должен состоять из строчных латинских букв/),
    ).toBeInTheDocument();
    expect(postCalls).toBe(0);
  });

  it('shows a clear message when the event type ID already exists', async () => {
    mockApi(({ method, pathname }) => {
      if (method === 'GET' && pathname === '/api/event-types') {
        return { body: seedEventTypes };
      }
      if (method === 'POST' && pathname === '/api/event-types') {
        return problem(
          409,
          'event_type_exists',
          'Тип встречи с таким ID уже существует.',
          'Тип встречи уже существует',
        );
      }
      return { status: 404, body: {} };
    });

    const user = userEvent.setup();
    render(<App />);
    await screen.findByRole('heading', { name: 'Знакомство' });

    await user.type(screen.getByLabelText(/^ID/), 'intro');
    await user.type(screen.getByLabelText(/^Название/), createdType.title);
    await user.type(screen.getByLabelText(/^Описание/), createdType.description);
    await user.click(screen.getByRole('button', { name: 'Создать тип встречи' }));

    expect(
      await screen.findByText('Тип встречи с таким ID уже существует.'),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole('heading', { name: createdType.title }),
    ).not.toBeInTheDocument();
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

    await user.type(screen.getByLabelText(/^ID/), 'custom-id');
    await user.type(screen.getByLabelText(/^Название/), createdType.title);
    await user.type(screen.getByLabelText(/^Описание/), createdType.description);
    await user.click(screen.getByRole('button', { name: 'Создать тип встречи' }));

    expect(await screen.findByText(detail)).toBeInTheDocument();
  });
});
