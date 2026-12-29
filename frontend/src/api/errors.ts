import type { ProblemDetails } from './generated';

function asProblem(error: unknown): Partial<ProblemDetails> | undefined {
  if (typeof error === 'object' && error !== null && 'code' in error) {
    return error as Partial<ProblemDetails>;
  }
  return undefined;
}

export function apiErrorCode(error: unknown): string | undefined {
  const problem = asProblem(error);
  return typeof problem?.code === 'string' ? problem.code : undefined;
}

export function apiErrorMessage(error: unknown, status?: number): string {
  const problem = asProblem(error);
  const code = typeof problem?.code === 'string' ? problem.code : undefined;

  switch (code) {
    case 'validation_error':
      return typeof problem?.detail === 'string' && problem.detail.trim() !== ''
        ? problem.detail
        : 'Проверьте заполнение полей.';
    case 'event_type_not_found':
      return 'Тип встречи не найден.';
    case 'event_type_exists':
      return 'Тип встречи с таким ID уже существует.';
    case 'slot_conflict':
      return 'Это время уже занято. Мы обновили расписание — выберите другой свободный слот.';
    case 'slot_unavailable':
      return 'Это время недоступно для записи. Расписание обновлено — выберите другой слот.';
    case 'internal_error':
      return 'Сервис временно недоступен. Попробуйте ещё раз.';
    default:
      return status
        ? `Не удалось выполнить запрос (код ${status}). Попробуйте ещё раз.`
        : 'Не удалось выполнить запрос. Проверьте подключение и попробуйте ещё раз.';
  }
}

export function isSlotConflict(error: unknown, status?: number): boolean {
  return apiErrorCode(error) === 'slot_conflict' || status === 409;
}

export function isSlotUnavailable(error: unknown, status?: number): boolean {
  return apiErrorCode(error) === 'slot_unavailable' || status === 422;
}

export function isEventTypeNotFound(error: unknown, status?: number): boolean {
  return apiErrorCode(error) === 'event_type_not_found' || status === 404;
}
