// Reads what a crawl run really did. The run status alone is not enough: a
// source that keeps failing is put on hold, and those runs still end "success".

// A run that has not reported back after this long is lost, not busy.
export const LOST_AFTER_MS = 30 * 60 * 1000;

export const isOpen = run => run.status === 'queued' || run.status === 'running';

// kind: active | lost | failed | hold | same | items | done
export function outcome(run, now = Date.now()) {
    if (isOpen(run)) {
        return {kind: now - Date.parse(run.created_at) > LOST_AFTER_MS ? 'lost' : 'active'};
    }
    const text = String(run.output || '');
    if (run.status !== 'success') {
        const lines = text.split('\n').map(line => line.trim()).filter(Boolean);
        const error = lines.filter(line => line.startsWith('error:')).pop() || lines.pop() || '';
        return {kind: 'failed', error: error.replace(/^error:\s*/, '')};
    }
    const hold = text.match(/deferred until (\S+) after (\d+) consecutive failures/);
    if (hold) return {kind: 'hold', until: hold[1], failures: Number(hold[2])};
    if (/not modified/.test(text)) return {kind: 'same'};
    const fetched = text.match(/fetched (?:JSON API: )?(\d+) (?:items|records)/);
    if (fetched) return Number(fetched[1]) ? {kind: 'items', items: Number(fetched[1])} : {kind: 'same'};
    return {kind: 'done'};
}

function cronField(field, min, max) {
    const allowed = new Set();
    for (const part of field.split(',')) {
        const match = part.match(/^(?:\*|(\d+)(?:-(\d+))?)(?:\/(\d+))?$/);
        if (!match) return null;
        const step = Number(match[3] || 1);
        const from = match[1] === undefined ? min : Number(match[1]);
        const to = match[2] !== undefined ? Number(match[2]) : (match[1] === undefined || match[3] ? max : from);
        if (!step) return null;
        for (let value = from; value <= to; value += step) allowed.add(value);
    }
    return allowed;
}

// Next start of a five-field cron expression in UTC, the scheduler's time zone.
// Looks two days ahead; null when there is none or the expression is not plain.
export function nextCron(expression, after = Date.now()) {
    const parts = String(expression || '').trim().split(/\s+/);
    if (parts.length !== 5) return null;
    const ranges = [[0, 59], [0, 23], [1, 31], [1, 12], [0, 7]];
    const fields = parts.map((part, i) => cronField(part, ...ranges[i]));
    if (fields.some(field => !field)) return null;
    const [minutes, hours, days, months, weekdays] = fields;
    if (weekdays.has(7)) weekdays.add(0);
    const anyDay = parts[2].startsWith('*'), anyWeekday = parts[4].startsWith('*');
    let at = Math.floor(after / 60000) * 60000 + 60000;
    for (let i = 0; i < 2880; i++, at += 60000) {
        const d = new Date(at);
        if (!minutes.has(d.getUTCMinutes()) || !hours.has(d.getUTCHours()) || !months.has(d.getUTCMonth() + 1)) continue;
        const day = days.has(d.getUTCDate()), weekday = weekdays.has(d.getUTCDay());
        if (anyDay || anyWeekday ? day && weekday : day || weekday) return at;
    }
    return null;
}

// Gives every run a row so that runs at the same time do not overlap. A run
// keeps its row, so nothing jumps when new runs arrive.
export function createLanes() {
    const rows = [];
    const laneOf = new Map();
    const end = run => (run.finished_at ? Date.parse(run.finished_at) : Infinity);
    return {
        place(runs, now = Date.now()) {
            const fresh = runs.filter(run => !laneOf.has(run.id) && outcome(run, now).kind !== 'lost')
                .sort((a, b) => Date.parse(a.created_at) - Date.parse(b.created_at));
            const current = new Map(runs.map(run => [run.id, run]));
            for (const run of fresh) {
                const start = Date.parse(run.created_at);
                let lane = rows.findIndex(id => !current.has(id) || end(current.get(id)) + 3000 < start);
                if (lane < 0) lane = rows.length;
                rows[lane] = run.id;
                laneOf.set(run.id, lane);
            }
            for (const id of laneOf.keys()) if (!current.has(id)) laneOf.delete(id);
        },
        get: id => laneOf.get(id),
    };
}
