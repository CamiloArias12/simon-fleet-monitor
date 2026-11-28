// Unit tests cover pure logic only; platform adapters are checked on the device.

import { defineConfig } from 'vitest/config';

export default defineConfig({ test: { include: ['tests/**/*.test.ts'] } });
