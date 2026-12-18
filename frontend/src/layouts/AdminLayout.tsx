import { Outlet } from 'react-router';
import { NavLink as RouterNavLink } from 'react-router';
import { Stack, Text, Title } from '@mantine/core';

export function AdminLayout() {
  return (
    <Stack gap="lg">
      <div>
        <Title order={1}>Календарь владельца</Title>
        <Text c="dimmed" mt="xs">
          Управление типами встреч и просмотр предстоящих записей гостей.
        </Text>
      </div>

      <nav className="admin-tabs" aria-label="Разделы календаря владельца">
        <RouterNavLink
          to="/admin/event-types"
          className={({ isActive }) => `admin-tab${isActive ? ' admin-tab--active' : ''}`}
        >
          Типы встреч
        </RouterNavLink>
        <RouterNavLink
          to="/admin/bookings"
          className={({ isActive }) => `admin-tab${isActive ? ' admin-tab--active' : ''}`}
        >
          Предстоящие встречи
        </RouterNavLink>
      </nav>

      <Outlet />
    </Stack>
  );
}
