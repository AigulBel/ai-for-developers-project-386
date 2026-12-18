import '@mantine/core/styles.css';
import { AppShell, Container, Group, MantineProvider } from '@mantine/core';
import { BrowserRouter, Navigate, NavLink, Route, Routes, useLocation } from 'react-router';
import { AdminLayout } from './layouts/AdminLayout';
import { AdminBookingsPage } from './pages/AdminBookingsPage';
import { AdminEventTypesPage } from './pages/AdminEventTypesPage';
import { BookingRoute } from './pages/BookingPage';
import { EventTypesPage } from './pages/EventTypesPage';

function AppNavigation() {
  const location = useLocation();
  const adminActive = location.pathname.startsWith('/admin');

  return (
    <AppShell header={{ height: 64 }} padding={0}>
      <AppShell.Header className="app-header">
        <Container size="lg" h="100%">
          <Group h="100%" justify="space-between" gap="md" wrap="nowrap">
            <NavLink to="/" className="app-brand">
              Календарь звонков
            </NavLink>
            <nav className="app-nav" aria-label="Основная навигация">
              <NavLink
                to="/"
                end
                className={({ isActive }) => `app-nav__link${isActive ? ' app-nav__link--active' : ''}`}
              >
                Запись к владельцу
              </NavLink>
              <NavLink
                to="/admin/event-types"
                className={`app-nav__link${adminActive ? ' app-nav__link--active' : ''}`}
              >
                Календарь владельца
              </NavLink>
            </nav>
          </Group>
        </Container>
      </AppShell.Header>

      <AppShell.Main>
        <Container size="lg" py="lg">
          <Routes>
            <Route path="/" element={<EventTypesPage />} />
            <Route path="/book/:eventTypeId" element={<BookingRoute />} />
            <Route path="/admin" element={<AdminLayout />}>
              <Route index element={<Navigate to="event-types" replace />} />
              <Route path="event-types" element={<AdminEventTypesPage />} />
              <Route path="bookings" element={<AdminBookingsPage />} />
            </Route>
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </Container>
      </AppShell.Main>
    </AppShell>
  );
}

export default function App() {
  return (
    <MantineProvider>
      <BrowserRouter>
        <AppNavigation />
      </BrowserRouter>
    </MantineProvider>
  );
}
