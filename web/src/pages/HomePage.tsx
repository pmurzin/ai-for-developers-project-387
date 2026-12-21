import { Anchor, Button, Group, List, Paper, Stack, Text, Title } from "@mantine/core";
import { Link } from "react-router";

import { APP_NAME } from "../appMeta";

export function HomePage() {
  return (
    <Stack gap="xl">
      <Stack gap="sm">
        <Title order={1}>{APP_NAME}</Title>
        <Text size="lg" c="dimmed">
          Опубликуйте свободное время и дайте гостям записаться на звонок без регистрации.
        </Text>
      </Stack>

      <Paper withBorder p="md" radius="md">
        <Stack gap="sm">
          <Title order={2}>Как это работает</Title>
          <List type="ordered" spacing="xs">
            <List.Item>Организатор создаёт тип встречи</List.Item>
            <List.Item>Гость выбирает свободный слот</List.Item>
            <List.Item>Бронь появляется в списке организатора</List.Item>
          </List>
        </Stack>
      </Paper>

      <Group>
        <Button component={Link} to="/book">
          Записаться на звонок
        </Button>
        <Anchor component={Link} to="/organizer">
          Я организатор
        </Anchor>
      </Group>
    </Stack>
  );
}
