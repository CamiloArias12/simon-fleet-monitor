// Tests for avatar initials.

import { describe, expect, it } from 'vitest';
import { initialsOf } from '../src';

describe('initialsOf', () => {
  it('takes the first and last word', () => {
    expect(initialsOf('Camilo Andrés Arias')).toBe('CA');
    expect(initialsOf('Administrador')).toBe('AD');
    expect(initialsOf('  ana   ')).toBe('AN');
    expect(initialsOf('')).toBe('?');
  });
});
