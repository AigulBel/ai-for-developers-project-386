import {
  Alert,
  Badge,
  Button,
  Center,
  Group,
  Loader,
  Paper,
  Stack,
  Text,
  TextInput,
  Title,
} from '@mantine/core';
import { type FormEvent, useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router';
import {
  apiErrorMessage,
  bookingsCreateBooking,
  eventTypesGetAvailability,
  isEventTypeNotFound,
  isSlotConflict,
  isSlotUnavailable,
  type Availability,
  type Booking,
  type Slot,
} from '../api';
import {
  OWNER_TIME_ZONE_LABEL,
  formatDayLabel,
  formatMoscowDate,
  formatMoscowTime,
  formatTimeRange,
} from '../lib/datetime';

type SelectedSlot = Pick<Slot, 'start' | 'end'>;
type FieldErrors = { guestName?: string; guestContact?: string };

function capitalize(value: string): string {
  if (value === '') {
    return value;
  }
  return value[0].toUpperCase() + value.slice(1);
}

export function BookingRoute() {
  const { eventTypeId } = useParams<{ eventTypeId: string }>();
  return <BookingPage key={eventTypeId ?? 'missing'} eventTypeId={eventTypeId} />;
}

export function BookingPage({ eventTypeId }: { eventTypeId: string | undefined }) {
  const navigate = useNavigate();

  const [availability, setAvailability] = useState<Availability | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [notFound, setNotFound] = useState(false);

  const [selectedSlot, setSelectedSlot] = useState<SelectedSlot | null>(null);
  const [guestName, setGuestName] = useState('');
  const [guestContact, setGuestContact] = useState('');
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [confirmation, setConfirmation] = useState<Booking | null>(null);

  async function loadAvailability() {
    if (!eventTypeId) {
      setLoading(false);
      setNotFound(true);
      return;
    }
    setLoading(true);
    setLoadError(null);
    setNotFound(false);
    try {
      const { data, error, response } = await eventTypesGetAvailability({
        path: { eventTypeId },
      });
      if (error || !data) {
        if (isEventTypeNotFound(error, response?.status)) {
          setNotFound(true);
          return;
        }
        setLoadError(apiErrorMessage(error, response?.status));
        return;
      }
      setAvailability(data);
    } catch (caught) {
      setLoadError(apiErrorMessage(caught));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    let cancelled = false;

    if (!eventTypeId) {
      void Promise.resolve().then(() => {
        if (!cancelled) {
          setLoading(false);
          setNotFound(true);
        }
      });
      return () => {
        cancelled = true;
      };
    }

    const id = eventTypeId;
    void (async () => {
      try {
        const { data, error, response } = await eventTypesGetAvailability({
          path: { eventTypeId: id },
        });
        if (cancelled) {
          return;
        }
        if (error || !data) {
          if (isEventTypeNotFound(error, response?.status)) {
            setNotFound(true);
            return;
          }
          setLoadError(apiErrorMessage(error, response?.status));
          return;
        }
        setAvailability(data);
      } catch (caught) {
        if (!cancelled) {
          setLoadError(apiErrorMessage(caught));
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    })();

    return () => {
      cancelled = true;
    };
  }, [eventTypeId]);

  function validateForm(): boolean {
    const errors: FieldErrors = {};
    const name = guestName.trim();
    const contact = guestContact.trim();

    if (name === '') {
      errors.guestName = 'Укажите имя.';
    } else if (name.length > 100) {
      errors.guestName = 'Имя не должно превышать 100 символов.';
    }

    if (contact === '') {
      errors.guestContact = 'Укажите контакт (email или телефон).';
    } else if (contact.length > 200) {
      errors.guestContact = 'Контакт не должен превышать 200 символов.';
    }

    setFieldErrors(errors);
    return Object.keys(errors).length === 0;
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitError(null);

    if (!availability || !selectedSlot || !eventTypeId) {
      return;
    }
    if (!validateForm()) {
      return;
    }

    setSubmitting(true);
    try {
      const { data, error, response } = await bookingsCreateBooking({
        body: {
          eventTypeId,
          start: selectedSlot.start,
          guestName: guestName.trim(),
          guestContact: guestContact.trim(),
        },
      });

      if (error || !data) {
        setSubmitError(apiErrorMessage(error, response?.status));
        if (isSlotConflict(error, response?.status) || isSlotUnavailable(error, response?.status)) {
          setSelectedSlot(null);
          await loadAvailability();
        }
        return;
      }

      setConfirmation(data);
    } catch (caught) {
      setSubmitError(apiErrorMessage(caught));
    } finally {
      setSubmitting(false);
    }
  }

  if (confirmation) {
    return (
      <Stack gap="lg" className="booking-confirmation">
        <Title order={1}>Вы записаны</Title>
        <Alert color="green" title="Бронирование подтверждено">
          <Stack gap={6}>
            <Text>
              <strong>Тип встречи:</strong> {availability?.eventType.title}
            </Text>
            <Text>
              <strong>Дата и время:</strong> {formatMoscowDate(confirmation.start)},{' '}
              {formatTimeRange(confirmation.start, confirmation.end)} (МСК)
            </Text>
            <Text>
              <strong>Гость:</strong> {confirmation.guestName}
            </Text>
            <Text>
              <strong>Контакт:</strong> {confirmation.guestContact}
            </Text>
          </Stack>
        </Alert>
        <Group>
          <Button onClick={() => navigate('/')}>К началу</Button>
        </Group>
      </Stack>
    );
  }

  if (loading) {
    return (
      <Center py="xl">
        <Loader aria-label="Загрузка расписания" />
      </Center>
    );
  }

  if (notFound) {
    return (
      <Stack gap="md">
        <Alert color="red" title="Тип встречи не найден">
          Возможно, ссылка устарела или тип встречи не существует.
        </Alert>
        <Group>
          <Button variant="light" onClick={() => navigate('/')}>
            К началу
          </Button>
        </Group>
      </Stack>
    );
  }

  if (loadError || !availability) {
    return (
      <Alert color="red" title="Не удалось загрузить расписание">
        <Stack gap="sm" align="flex-start">
          <Text>{loadError ?? 'Расписание недоступно.'}</Text>
          <Button variant="light" onClick={() => void loadAvailability()}>
            Повторить
          </Button>
        </Stack>
      </Alert>
    );
  }

  const { eventType } = availability;
  const durationMinutes = eventType.durationMinutes;

  return (
    <Stack gap="lg">
      <div>
        <Group gap="sm" align="center">
          <Title order={1}>{eventType.title}</Title>
          <Badge variant="light">{durationMinutes} мин</Badge>
        </Group>
        <Text c="dimmed" mt="xs">
          {eventType.description}
        </Text>
        <Text size="sm" c="dimmed" mt={4}>
          Окно записи: {availability.windowStart} — {availability.windowEnd}. Время указано по Москве:{' '}
          {OWNER_TIME_ZONE_LABEL}.
        </Text>
      </div>

      <Alert color="blue" variant="light">
        Выберите свободный слот на 14 дней вперёд. Занятые слоты отмечены как «занято» и недоступны для
        выбора.
      </Alert>

      <div className="calendar-grid" aria-label="Календарь записи на 14 дней">
        {availability.days.map((day) => (
          <section
            className="day-card"
            key={day.date}
            data-date={day.date}
            aria-label={capitalize(formatDayLabel(day.date))}
          >
            <h3 className="day-card__title">{capitalize(formatDayLabel(day.date))}</h3>
            <div className="day-card__slots">
              {day.slots.map((slot) => {
                const selected = selectedSlot?.start === slot.start;
                return (
                  <button
                    type="button"
                    key={slot.start}
                    className={`slot-button${selected ? ' slot-button--selected' : ''}`}
                    disabled={!slot.available}
                    aria-pressed={selected}
                    onClick={() => {
                      setSelectedSlot({ start: slot.start, end: slot.end });
                      setSubmitError(null);
                    }}
                  >
                    <span>{formatMoscowTime(slot.start)}</span>
                    {!slot.available && <span className="slot-button__busy">занято</span>}
                  </button>
                );
              })}
            </div>
          </section>
        ))}
      </div>

      <Paper withBorder p="lg" className="booking-form">
        <form onSubmit={(event) => void handleSubmit(event)} noValidate>
          <Stack gap="md">
            <Title order={2} size="h3">
              Данные гостя
            </Title>

            {selectedSlot ? (
              <Alert color="blue" variant="light" title="Выбранное время">
                {formatMoscowDate(selectedSlot.start)}, {formatTimeRange(selectedSlot.start, selectedSlot.end)}{' '}
                (МСК)
              </Alert>
            ) : (
              <Text c="dimmed">Сначала выберите свободный слот в календаре.</Text>
            )}

            {submitError && (
              <Alert color="red" title="Не удалось забронировать время" role="alert">
                {submitError}
              </Alert>
            )}

            <TextInput
              label="Ваше имя"
              placeholder="Как к вам обращаться"
              value={guestName}
              onChange={(event) => setGuestName(event.currentTarget.value)}
              error={fieldErrors.guestName}
              required
              maxLength={100}
            />
            <TextInput
              label="Контакт (email или телефон)"
              placeholder="name@example.com или +7 900 000-00-00"
              value={guestContact}
              onChange={(event) => setGuestContact(event.currentTarget.value)}
              error={fieldErrors.guestContact}
              required
              maxLength={200}
            />
            <Group>
              <Button type="submit" loading={submitting} disabled={!selectedSlot || availability === null}>
                Забронировать
              </Button>
            </Group>
          </Stack>
        </form>
      </Paper>
    </Stack>
  );
}
