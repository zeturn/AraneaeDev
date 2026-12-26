import test from 'node:test';
import assert from 'node:assert/strict';
import {normalizeTheme, resolveTheme} from './theme.js';

test('invalid or absent preferences fall back to system', () => {
  assert.equal(normalizeTheme('invalid'), 'system');
  assert.equal(normalizeTheme(null), 'system');
});

test('system follows the supplied OS preference', () => {
  assert.equal(resolveTheme('system', false), 'light');
  assert.equal(resolveTheme('system', true), 'dark');
});

test('explicit preferences override the OS', () => {
  assert.equal(resolveTheme('light', true), 'light');
  assert.equal(resolveTheme('dark', false), 'dark');
});
