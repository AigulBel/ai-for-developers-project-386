import {
  Alert,
  Badge,
  Button,
  Center,
  Code,
  Loader,
  NumberInput,
  Paper,
  Stack,
  Text,
  Textarea,
  TextInput,
  Title,
} from '@mantine/core';
import { type FormEvent, useEffect, useState } from 'react';
import {
  apiErrorMessage,
  eventTypesCreateEventType,
  eventTypesListEventTypes,
  type EventType,
} from '../api';

type FormErrors = {
  id?: string;
  title?: string;
  description?: string;
  durationMinutes?: string;
};

const EVENT_TYPE_ID_PATTERN = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;
const EVENT_TYPE_ID_MAX_LENGTH = 64;

export function AdminEventTypesPage() {
  const [eventTypes, setEventTypes] = useState<EventType[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  const [id, setId] = useState('');
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [durationMinutes, setDurationMinutes] = useState<number | string>(30);
  const [formErrors, setFormErrors] = useState<FormErrors>({});
  const [submitError, setSubmitError] = useState<string | null>(null);
  const [successMessage, setSuccessMessage] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  async function loadEventTypes() {
    setLoading(true);
    setLoadError(null);
    try {
      const { data, error, response } = await eventTypesListEventTypes();
      if (error || !data) {
        setLoadError(apiErrorMessage(error, response?.status));
        return;
      }
      setEventTypes(data);
    } catch (caught) {
      setLoadError(apiErrorMessage(caught));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    let cancelled = false;
    eventTypesListEventTypes()
      .then(({ data, error, response }) => {
        if (cancelled) {
          return;
        }
        if (error || !data) {
          setLoadError(apiErrorMessage(error, response?.status));
          return;
        }
        setEventTypes(data);
      })
      .catch((caught: unknown) => {
        if (!cancelled) {
          setLoadError(apiErrorMessage(caught));
        }
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false);
        }
      });

    return () => {
      cancelled = true;
    };
  }, []);

  function validateForm(): boolean {
    const errors: FormErrors = {};
    const trimmedID = id.trim();
    const trimmedTitle = title.trim();
    const trimmedDescription = description.trim();

    if (trimmedID === '') {
      errors.id = 'Укажите ID типа встречи.';
    } else if (
      trimmedID.length > EVENT_TYPE_ID_MAX_LENGTH ||
      !EVENT_TYPE_ID_PATTERN.test(trimmedID)
    ) {
      errors.id =
        'ID должен состоять из строчных латинских букв, цифр и одиночных дефисов, быть длиной от 1 до 64 символов, не начинаться и не заканчиваться дефисом и не содержать двойной дефис.';
    }

    if (trimmedTitle === '') {
      errors.title = 'Укажите название типа встречи.';
    } else if (trimmedTitle.length > 1000) {
      errors.title = 'Название не должно превышать 1000 символов.';
    }

    if (trimmedDescription === '') {
      errors.description = 'Укажите описание типа встречи.';
    } else if (trimmedDescription.length > 1000) {
      errors.description = 'Описание не должно превышать 1000 символов.';
    }

    const duration = typeof durationMinutes === 'number' ? durationMinutes : Number(durationMinutes);
    if (
      durationMinutes === '' ||
      !Number.isInteger(duration) ||
      duration < 15 ||
      duration > 540 ||
      duration % 15 !== 0
    ) {
      errors.durationMinutes = 'Длительность должна быть целым числом от 15 до 540 и кратна 15.';
    }

    setFormErrors(errors);
    return Object.keys(errors).length === 0;
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitError(null);
    setSuccessMessage(null);

    if (!validateForm()) {
      return;
    }

    const duration = typeof durationMinutes === 'number' ? durationMinutes : Number(durationMinutes);
    setSubmitting(true);
    try {
      const { data, error, response } = await eventTypesCreateEventType({
        body: {
          id: id.trim(),
          title: title.trim(),
          description: description.trim(),
          durationMinutes: duration,
        },
      });
      if (error || !data) {
        setSubmitError(apiErrorMessage(error, response?.status));
        return;
      }
      setEventTypes((previous) => [...previous, data]);
      setId('');
      setTitle('');
      setDescription('');
      setDurationMinutes(30);
      setFormErrors({});
      setSuccessMessage('Тип встречи создан.');
    } catch (caught) {
      setSubmitError(apiErrorMessage(caught));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <Stack gap="lg">
      <Title order={2} size="h3">
        Типы встреч
      </Title>

      <Paper withBorder p="lg">
        <form onSubmit={(event) => void handleSubmit(event)} noValidate>
          <Stack gap="md">
            <Title order={3} size="h4">
              Новый тип встречи
            </Title>

            {submitError && (
              <Alert color="red" title="Не удалось создать тип встречи" role="alert">
                {submitError}
              </Alert>
            )}

            {successMessage && (
              <Alert color="green" title="Готово">
                {successMessage}
              </Alert>
            )}

            <TextInput
              label="ID"
              placeholder="Например, intro"
              description="Строчная латиница, цифры и одиночные дефисы; от 1 до 64 символов, без дефиса в начале, конце и подряд. Пробелы по краям обрезаются, регистр не меняется."
              value={id}
              onChange={(event) => setId(event.currentTarget.value)}
              error={formErrors.id}
              required
            />
            <TextInput
              label="Название"
              placeholder="Например, Знакомство"
              value={title}
              onChange={(event) => setTitle(event.currentTarget.value)}
              error={formErrors.title}
              required
            />
            <Textarea
              label="Описание"
              placeholder="Кратко опишите, что ждёт гостя на встрече"
              value={description}
              onChange={(event) => setDescription(event.currentTarget.value)}
              error={formErrors.description}
              minRows={3}
              required
            />
            <NumberInput
              label="Длительность, минут"
              description="От 15 до 540 минут, кратно 15."
              value={durationMinutes}
              onChange={setDurationMinutes}
              error={formErrors.durationMinutes}
              min={15}
              max={540}
              step={15}
              required
            />
            <div>
              <Button type="submit" loading={submitting}>
                Создать тип встречи
              </Button>
            </div>
          </Stack>
        </form>
      </Paper>

      <Stack gap="md">
        <Title order={2} size="h3">
          Созданные типы встреч
        </Title>

        {loading && (
          <Center py="md">
            <Loader aria-label="Загрузка типов встреч" />
          </Center>
        )}

        {!loading && loadError && (
          <Alert color="red" title="Не удалось загрузить типы встреч">
            <Stack gap="sm" align="flex-start">
              <Text>{loadError}</Text>
              <Button variant="light" onClick={() => void loadEventTypes()}>
                Повторить
              </Button>
            </Stack>
          </Alert>
        )}

        {!loading && !loadError && eventTypes.length === 0 && (
          <Text c="dimmed">Типов встреч пока нет. Создайте первый тип.</Text>
        )}

        {!loading && !loadError && eventTypes.length > 0 && (
          <div className="event-types-list">
            {eventTypes.map((eventType) => (
              <article className="event-type-card" key={eventType.id}>
                <Stack gap="xs">
                  <div className="event-type-card__header">
                    <Title order={3} size="h4">
                      {eventType.title}
                    </Title>
                    <Badge variant="light">{eventType.durationMinutes} мин</Badge>
                  </div>
                  <Text>{eventType.description}</Text>
                  <Text size="sm" c="dimmed">
                    ID: <Code>{eventType.id}</Code>
                  </Text>
                </Stack>
              </article>
            ))}
          </div>
        )}
      </Stack>
    </Stack>
  );
}
