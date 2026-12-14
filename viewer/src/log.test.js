import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { logError, logWarning, stamp } from './log';

describe('the console', () => {
	const now = new Date('2026-12-09T10:11:12.345Z');
	let error, warn;

	beforeEach(() => {
		error = vi.spyOn(console, 'error').mockImplementation(() => {});
		warn = vi.spyOn(console, 'warn').mockImplementation(() => {});
	});
	afterEach(() => {
		error.mockRestore();
		warn.mockRestore();
	});

	// @implements TC_103@2.1.1
	it('writes an error and a warning each with its time and its cause', () => {
		logError('GET /api/v1/maturity/features - 422 unknown on parameter=level', now);
		logWarning('not a configuration, keeping the one on screen', now);

		expect(error).toHaveBeenCalledTimes(1);
		expect(error.mock.calls[0][0]).toBe(
			'2026-12-09T10:11:12.345Z error: GET /api/v1/maturity/features - 422 unknown on parameter=level');
		expect(warn).toHaveBeenCalledTimes(1);
		expect(warn.mock.calls[0][0]).toBe(
			'2026-12-09T10:11:12.345Z warning: not a configuration, keeping the one on screen');
	});

	it('stamps the time of now when none is given', () => {
		const before = Date.now();
		const written = Date.parse(stamp());
		expect(written).toBeGreaterThanOrEqual(before);
		expect(written).toBeLessThanOrEqual(Date.now());
	});
});

//	the viewer writes its errors and warnings through log.js and nowhere else
//
//	A console.log has no time, and the console files it as neither: before
//	2026-12-09 every message of the viewer went that way. Comments aside.
// @implements TC_103@2.1.1
describe('the sources', () => {
	const files = (dir) => readdirSync(dir, { withFileTypes: true }).flatMap((entry) =>
		entry.isDirectory() ? files(join(dir, entry.name)) :
			entry.name.endsWith('.js') && !entry.name.endsWith('.test.js') ? [join(dir, entry.name)] : []);

	it('write to the console through log.js alone', () => {
		const found = [];
		const all = files(__dirname);
		expect(all.length).toBeGreaterThan(20);
		for (const file of all) {
			if (file === join(__dirname, 'log.js')) {
				continue;
			}
			readFileSync(file, 'utf8').split('\n').forEach((line, i) => {
				const code = line.replace(/\/\/.*$/, '');
				if (/console\.(log|error|warn|info)\(/.test(code)) {
					found.push(file + ':' + (i + 1));
				}
			});
		}
		expect(found).toEqual([]);
	});

	it('has ask write every failure', () => {
		const source = readFileSync(join(__dirname, 'app-maturity.js'), 'utf8');
		const ask = source.match(/async ask\(url, init\) \{[^]*?\n\t\}/)[0];
		expect(ask.match(/logError\(/g).length).toBe(2);
	});
});
