import '@mantine/core/styles.css';
import { MantineProvider, Container, Title, Button } from '@mantine/core';

export default function App() {
  return (
    <MantineProvider>
      <Container py="xl">
        <Title order={2}>React + Mantine + Go</Title>
        <Button mt="md" onClick={() => fetch('/api/health').then(r => r.text()).then(alert)}>
          Проверить API
        </Button>
      </Container>
    </MantineProvider>
  );
}

