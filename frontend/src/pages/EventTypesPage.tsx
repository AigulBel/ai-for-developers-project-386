import { Alert, Badge, Button, Center, Loader, SimpleGrid, Stack, Text, Title } from '@mantine/core';
import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router';
import { apiErrorMessage, eventTypesListEventTypes, type EventType } from '../api';
import { OWNER_TIME_ZONE_LABEL } from '../lib/datetime';

export function EventTypesPage() {
  const navigate = useNavigate();
  const [eventTypes, setEventTypes] = useState<EventType[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  async function loadEventTypes() {
    setLoading(true);
    setError(null);
    try {
      const { data, error: apiError, response } = await eventTypesListEventTypes();
      if (apiError || !data) {
        setError(apiErrorMessage(apiError, response?.status));
        return;
      }
      setEventTypes(data);
    } catch (caught) {
      setError(apiErrorMessage(caught));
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
          setError(apiErrorMessage(error, response?.status));
          return;
        }
        setEventTypes(data);
      })
      .catch((caught: unknown) => {
        if (!cancelled) {
          setError(apiErrorMessage(caught));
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

  return (
    <Stack gap="lg">
      <div>
        <Title order={1}>Запись на встречу</Title>
        <Text c="dimmed" mt="xs">
          Выберите тип встречи, посмотрите свободные слоты на 14 дней и забронируйте удобное время.
        </Text>
        <Text size="sm" c="dimmed" mt={4}>
          Время указано по Москве: {OWNER_TIME_ZONE_LABEL}.
        </Text>
      </div>

      {loading && (
        <Center py="xl">
          <Loader aria-label="Загрузка типов встреч" />
        </Center>
      )}

      {!loading && error && (
        <Alert color="red" title="Не удалось загрузить типы встреч">
          <Stack gap="sm" align="flex-start">
            <Text>{error}</Text>
            <Button variant="light" onClick={() => void loadEventTypes()}>
              Повторить
            </Button>
          </Stack>
        </Alert>
      )}

      {!loading && !error && eventTypes.length === 0 && (
        <Alert color="blue" title="Пока нет типов встреч">
          Владелец ещё не создал ни одного типа встречи.
        </Alert>
      )}

      {!loading && !error && eventTypes.length > 0 && (
        <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="lg">
          {eventTypes.map((eventType) => (
            <article className="event-type-card" key={eventType.id} data-testid="event-type-card">
              <Stack gap="sm" align="flex-start">
                <div className="event-type-card__header">
                  <Title order={2} size="h4">
                    {eventType.title}
                  </Title>
                  <Badge variant="light">{eventType.durationMinutes} мин</Badge>
                </div>
                <Text>{eventType.description}</Text>
                <Button onClick={() => navigate(`/book/${eventType.id}`)}>Выбрать время</Button>
              </Stack>
            </article>
          ))}
        </SimpleGrid>
      )}
    </Stack>
  );
}
