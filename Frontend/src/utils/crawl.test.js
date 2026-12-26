// node --test src/utils/crawl.test.js
import test from 'node:test';
import assert from 'node:assert/strict';
import {createLanes, nextCron, outcome} from './crawl.js';

const now = Date.parse('2026-01-01T12:00:30Z');
const run = (status, output, more = {}) => ({id: 'a', status, output, created_at: '2026-01-01T12:00:00Z', ...more});

test('outcome tells a source on hold from a real success', () => {
    assert.deepEqual(outcome(run('success', 'fetched 9 items from RSS/Atom feed\nsink forwarded total=9'), now), {kind: 'items', items: 9});
    assert.deepEqual(outcome(run('success', 'fetched JSON API: 236 records\n'), now), {kind: 'items', items: 236});
    assert.equal(outcome(run('success', 'fetched 0 items from page crawler'), now).kind, 'same');
    assert.equal(outcome(run('success', 'source not modified (conditional request)'), now).kind, 'same');
    assert.deepEqual(outcome(run('success', 'source fetch deferred until 2026-01-01T15:00:00Z after 220 consecutive failures'), now),
        {kind: 'hold', until: '2026-01-01T15:00:00Z', failures: 220});
    assert.deepEqual(outcome(run('failed', '\nerror: fetch x failed: status 403'), now), {kind: 'failed', error: 'fetch x failed: status 403'});
    assert.equal(outcome(run('success', 'my own script finished'), now).kind, 'done');
    assert.equal(outcome(run('queued', ''), now).kind, 'active');
    assert.equal(outcome(run('queued', '', {created_at: '2025-12-31T00:00:00Z'}), now).kind, 'lost');
});

test('nextCron follows five-field expressions in UTC', () => {
    const next = expression => { const at = nextCron(expression, now); return at && new Date(at).toISOString().slice(0, 16); };
    assert.equal(next('9-59/15 * * * *'), '2026-01-01T12:09');
    assert.equal(next('*/5 * * * *'), '2026-01-01T12:05');
    assert.equal(next('0 0 * * *'), '2026-01-02T00:00');
    assert.equal(next('5,40 13 * * 5'), '2026-01-02T13:05');
    assert.equal(next('@hourly'), null);
    assert.equal(next(''), null);
});

test('lanes keep simultaneous runs apart and stay put', () => {
    const lanes = createLanes();
    const a = {...run('queued', ''), id: 'a'}, b = {...run('queued', ''), id: 'b'};
    lanes.place([a, b], now);
    assert.notEqual(lanes.get('a'), lanes.get('b'));
    const row = lanes.get('b');
    const c = {...run('queued', ''), id: 'c', created_at: '2026-01-01T12:00:20Z'};
    lanes.place([{...a, status: 'success', finished_at: '2026-01-01T12:00:05Z'}, b, c], now);
    assert.equal(lanes.get('b'), row);
    assert.equal(lanes.get('c'), lanes.get('a'));
});
