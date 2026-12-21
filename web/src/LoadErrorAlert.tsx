import { Alert, Button, Stack, Text } from "@mantine/core";

type LoadErrorAlertProps = {
  message: string;
  onRetry: () => void;
};

export function LoadErrorAlert({ message, onRetry }: LoadErrorAlertProps) {
  return (
    <Alert color="red" title="Ошибка загрузки">
      <Stack gap="sm" align="flex-start">
        <Text>{message}</Text>
        <Button variant="light" onClick={onRetry}>
          Повторить
        </Button>
      </Stack>
    </Alert>
  );
}
