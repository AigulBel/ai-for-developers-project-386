import { Alert, Button, Center, Group, Loader, Paper, Stack, Table, Text, Title } from '@mantine/core';
import { useEffect, useState } from 'react';
import { apiErrorMessage, bookingsListUpcomingBookings, type UpcomingBooking } from '../api';
import { OWNER_TIME_ZONE_LABEL, formatMoscowDate, formatTimeRange } from '../lib/datetime';

export function AdminBookingsPage() {
  const [bookings, setBookings] = useState<UpcomingBooking[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  async function loadBookings() {
    setLoading(true);
    setError(null);
    try {
      const { data, error: apiError, response } = await bookingsListUpcomingBookings();
      if (apiError || !data) {
        setError(apiErrorMessage(apiError, response?.status));
        return;
      }
      setBookings(data);
    } catch (caught) {
      setError(apiErrorMessage(caught));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    let cancelled = false;
    bookingsListUpcomingBookings()
      .then(({ data, error: apiError, response }) => {
        if (cancelled) {
          return;
        }
        if (apiError || !data) {
          setError(apiErrorMessage(apiError, response?.status));
          return;
        }
        setBookings(data);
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
      <Group justify="space-between" align="center">
        <div>
          <Title order={2} size="h3">
            Предстоящие встречи
          </Title>
          <Text size="sm" c="dimmed" mt={4}>
            Время указано по Москве: {OWNER_TIME_ZONE_LABEL}. Записи отсортированы по времени начала.
          </Text>
        </div>
        <Button variant="light" loading={loading} onClick={() => void loadBookings()}>
          Обновить
        </Button>
      </Group>

      {error && (
        <Alert color="red" title="Не удалось загрузить предстоящие встречи">
          <Stack gap="sm" align="flex-start">
            <Text>{error}</Text>
            <Button variant="light" onClick={() => void loadBookings()}>
              Повторить
            </Button>
          </Stack>
        </Alert>
      )}

      {loading && bookings.length === 0 && (
        <Center py="xl">
          <Loader aria-label="Загрузка предстоящих встреч" />
        </Center>
      )}

      {!loading && !error && bookings.length === 0 && (
        <Alert color="blue" title="Предстоящих встреч пока нет">
          Как только гость забронирует свободный слот, встреча появится в этом списке.
        </Alert>
      )}

      {bookings.length > 0 && (
        <Paper withBorder p={0}>
          <div className="table-wrap">
            <Table striped highlightOnHover verticalSpacing="sm">
              <Table.Thead>
                <Table.Tr>
                  <Table.Th>Тип встречи</Table.Th>
                  <Table.Th>Дата и время (МСК)</Table.Th>
                  <Table.Th>Длительность</Table.Th>
                  <Table.Th>Гость</Table.Th>
                  <Table.Th>Контакт</Table.Th>
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {bookings.map((booking) => (
                  <Table.Tr key={booking.id}>
                    <Table.Td>{booking.eventType.title}</Table.Td>
                    <Table.Td>
                      {formatMoscowDate(booking.start)},{' '}
                      {formatTimeRange(booking.start, booking.end)} (МСК)
                    </Table.Td>
                    <Table.Td>{booking.eventType.durationMinutes} мин</Table.Td>
                    <Table.Td>{booking.guestName}</Table.Td>
                    <Table.Td>{booking.guestContact}</Table.Td>
                  </Table.Tr>
                ))}
              </Table.Tbody>
            </Table>
          </div>
        </Paper>
      )}
    </Stack>
  );
}
