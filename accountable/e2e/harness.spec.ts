import { test, expect } from '@playwright/test';
import config from '../playwright.config';

test('harness config targets http://localhost:8080 and starts the Go server', () => {
  expect(config.use?.baseURL).toBe('http://localhost:8080');

  const ws = Array.isArray(config.webServer) ? config.webServer[0] : config.webServer;
  expect(ws).toBeDefined();
  expect(ws?.command).toBe('go run ./cmd/server');
  expect(ws?.url).toBe('http://localhost:8080');
});