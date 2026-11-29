// Run by the Docker build with: node --test
import test from 'node:test';
import assert from 'node:assert/strict';
import {
    LANGUAGES, NO_FILTERS, filterGroups, getQuality, getSize, hasFormat, parseCount, parseLimit,
    parseSaved, sizeKind, sortStreams, type Filters,
} from '../src/routes/Details/Streams/filters/streamFilters.ts';

const GB = 1024 ** 3;
const stream = (quality: string, size: string | null = '4 GB', prefix = '') => ({
    name: `${prefix}Torrentio${quality ? `\n${quality}` : ''}`,
    description: `Some.Movie 99 GB\n👤 12 ${size ? `💾 ${size} ` : ''}⚙️ YTS`,
});
const group = (streams: ReturnType<typeof stream>[], id = 'com.stremio.torrentio.addon') =>
    ({ addon: { manifest: { id } }, streams });

test('reads quality, including HDR labels and debrid prefixes', () => {
    const cases = {
        '4k DV | HDR': '4k', '2160p': '4k', '1080p HDR': '1080p', '720p': '720p', '480p': '480p', '1440p': 'other',
        'BluRay': 'other', 'SCR': 'screener', 'CAM': 'cam', 'TeleSync': 'cam', 'TeleCine': 'cam', '': 'unknown',
    };
    for (const [label, quality] of Object.entries(cases)) {
        assert.equal(getQuality(stream(label)), quality, label);
        assert.equal(getQuality(stream(label, '1 GB', '[RD+] ')), quality, label);
    }
});

test('reads the size after the disk symbol, not one in the title', () => {
    assert.equal(getSize(stream('4k', '1.5 GB')), 1.5 * GB);
    assert.equal(getSize(stream('4k', '700 MB')), 700 * 1024 ** 2);
    assert.equal(getSize(stream('4k', '2 TB')), 2048 * GB);
    assert.equal(getSize(stream('4k', '512 kB')), 512 * 1024);
    assert.equal(getSize(stream('4k', '500 B')), 500);
    assert.equal(getSize(stream('4k', null)), null);
    assert.equal(getSize({}), null);
});

test('applies both filters in order, keeps exact limits and unknown sizes', () => {
    const streams = [stream('1080p', '5 GB'), stream('1080p HDR', '5.01 GB'), stream('720p', null), stream('CAM', '1 GB')];
    const input = [group(streams)];
    const result = filterGroups(input, { ...NO_FILTERS, maxSizeGB: 5, hidden: ['cam'] });
    assert.deepEqual(result.groups[0].streams, [streams[0], streams[2]]);
    assert.deepEqual([result.shown, result.total], [2, 4]);
    assert.equal(input[0].streams.length, 4, 'the original list must not change');
});

test('hiding 1080p also hides 1080p HDR', () => {
    const result = filterGroups([group([stream('1080p'), stream('1080p HDR'), stream('4k HDR')])], { ...NO_FILTERS, hidden: ['1080p'] });
    assert.deepEqual(result.groups[0].streams.map(({ name }) => name), ['Torrentio\n4k HDR']);
});

test('keeps other addons, empty Torrentio groups and debrid errors', () => {
    const other = group([stream('CAM', '90 GB')], 'other.addon');
    const error = { name: 'Torrentio\nRD error', description: 'Invalid RealDebrid ApiKey/Token!' };
    const filters: Filters = { ...NO_FILTERS, maxSizeGB: 1, hidden: ['cam', 'other'], sort: 'smallest', minSeeders: 50, shownLanguages: ['french'] };
    const result = filterGroups([other, group([stream('CAM')]), group([error])], filters);
    assert.equal(result.groups[0], other);
    assert.deepEqual(result.groups[1].streams, []);
    assert.deepEqual(result.groups[2].streams, [error]);
    assert.deepEqual([result.shown, result.total], [0, 1]);
});

test('reads size limits', () => {
    assert.equal(parseLimit('  '), null);
    assert.equal(parseLimit('2.5'), 2.5);
    assert.equal(parseLimit('2,5'), 2.5);
    for (const text of ['0', '-1', 'abc', '5GB', '1e3', '1.', '9'.repeat(400)]) {
        assert.equal(parseLimit(text), undefined, text);
    }
});

test('uses the movie limit only for movies', () => {
    assert.deepEqual(['movie', 'series', 'anime'].map(sizeKind), ['movie', 'series', 'series']);
});

test('loads valid saved filters and ignores damaged ones', () => {
    const { maxSizeGB: _size, hidden: _hidden, ...shared } = NO_FILTERS;
    const empty = { ...shared, version: 1, maxSizeGB: { movie: null, series: null }, hiddenQualities: [] };
    const saved = {
        version: 1, maxSizeGB: { movie: 10, series: null }, hiddenQualities: ['cam', 'nonsense'], sort: 'seeders',
        hiddenFormats: ['threed'], shownLanguages: ['none', 'french'], minSeeders: 3,
    };
    const invalid = { ...saved, hiddenFormats: 'threed', shownLanguages: ['nonsense'], minSeeders: -1 };
    assert.deepEqual(parseSaved(JSON.stringify(invalid)), { ...empty, maxSizeGB: saved.maxSizeGB, hiddenQualities: ['cam'], sort: 'seeders' });
    assert.deepEqual(parseSaved(JSON.stringify(saved)), { ...saved, hiddenQualities: ['cam'] });
    for (const text of [null, '', '{', 'null', '[]', '{"version":2}', JSON.stringify({ ...saved, maxSizeGB: { movie: -1, series: null } })]) {
        assert.deepEqual(parseSaved(text), empty, String(text));
    }
});

test('keeps defaults saved before sorting was added, and ignores unknown sorts', () => {
    const old = { version: 1, maxSizeGB: { movie: 10, series: 3 }, hiddenQualities: ['cam'] };
    for (const saved of [old, { ...old, sort: 'nonsense' }, { ...old, sort: null }]) {
        const { maxSizeGB: _size, hidden: _hidden, ...shared } = NO_FILTERS;
        assert.deepEqual(parseSaved(JSON.stringify(saved)), { ...shared, ...old, sort: 'default' });
    }
});

const item = (id: string, quality: string, size: string | null, seeders: number | null, prefix = '') => ({
    id,
    name: `${prefix}Torrentio${quality ? `\n${quality}` : ''}`,
    description: `Movie 👥\n${seeders !== null ? `👤 ${seeders} ` : ''}${size ? `💾 ${size} ` : ''}⚙️ YTS`,
});
const order = (streams: ReturnType<typeof item>[], sort: Parameters<typeof sortStreams>[1]) =>
    sortStreams(streams, sort).map(({ id }) => id).join('');

test('sorts by size across units and by seeders as numbers, with missing values last', () => {
    const streams = [item('a', '720p', '900 MB', 9), item('b', '4k', null, null), item('c', '1080p', '1.5 GB', 100), item('d', '480p', '1 TB', 0)];
    assert.equal(order(streams, 'default'), 'abcd');
    assert.equal(order(streams, 'largest'), 'dcab');
    assert.equal(order(streams, 'smallest'), 'acdb');
    assert.equal(order(streams, 'seeders'), 'cadb');
    assert.equal(streams.map(({ id }) => id).join(''), 'abcd', 'the original list must not change');
});

test('sorts by quality and keeps the order of equal streams', () => {
    const streams = ['CAM', '', '480p', '1080p', '1440p', 'BluRay', '4k HDR', '1080p HDR', 'SCR', '8k']
        .map((quality, index) => item(String(index), quality, '1 GB', 1));
    assert.equal(order(streams, 'quality'), '9647325180');
});

test('keeps debrid downloads below ready streams, and errors last', () => {
    const streams = [
        { ...item('e', '', null, null), name: 'Torrentio\nRD error' },
        item('x', '4k', '50 GB', 500, '[RD download] '),
        item('y', '4k', '60 GB', 900, '[TB download] '),
        item('s', '720p', '1 GB', 1, '[RD+] '),
        item('t', '1080p', '2 GB', 2),
    ];
    assert.equal(order(streams, 'largest'), 'tsyxe');
    assert.equal(order(streams, 'smallest'), 'stxye');
    assert.equal(order(streams, 'quality'), 'tsyxe');
    assert.equal(order(streams, 'seeders'), 'tsyxe');
});

test('filters and sorts Torrentio only', () => {
    const streams = [stream('1080p', '2 GB'), stream('CAM', '9 GB'), stream('720p', '3 GB')];
    const other = group([...streams], 'other.addon');
    const result = filterGroups([other, group(streams)], { ...NO_FILTERS, hidden: ['cam'], sort: 'largest' });
    assert.equal(result.groups[0], other);
    assert.deepEqual(result.groups[1].streams, [streams[2], streams[0]]);
});

const filter = (streams: ReturnType<typeof item>[], filters: Partial<Filters>) =>
    filterGroups([{ addon: { manifest: { id: 'com.stremio.torrentio.addon' } }, streams }], { ...NO_FILTERS, ...filters })
        .groups[0].streams.map(({ id }) => id).join('');

test('recognizes formats like Torrentio', () => {
    const cases: [string, string[]][] = [
        ['1080p', ['nonthreed']],
        ['4k HDR', ['hdrall', 'nonthreed']],
        ['4k HDR10+', ['hdrall', 'nonthreed']],
        ['4k DV', ['hdrall', 'dolbyvision', 'nonthreed']],
        ['4k DV | HDR', ['hdrall', 'dolbyvisionwithhdr', 'nonthreed']],
        ['1080p 3D', ['threed']],
    ];
    const formats = ['hdrall', 'dolbyvision', 'dolbyvisionwithhdr', 'threed', 'nonthreed'] as const;
    for (const [quality, expected] of cases) {
        assert.deepEqual(formats.filter((format) => hasFormat(stream(quality), format)), expected, quality);
    }
    assert.equal(hasFormat({ description: 'Movie.2020.BluRay.REMUX.mkv' }, 'brremux'), true);
    assert.equal(hasFormat({ description: 'Remuxed.Dreams.2020.mkv' }, 'brremux'), false);
});

test('minimum seeders ignores debrid streams and missing counts', () => {
    const streams = [item('a', '4k', null, 5), item('b', '4k', null, 4), item('c', '4k', null, null), item('d', '4k', null, 0, '[RD+] '), item('e', '4k', null, 0, '[TB download] ')];
    assert.equal(filter(streams, { minSeeders: 5 }), 'acde');
});

test('sorts by quality, then by seeders or size', () => {
    const streams = [item('a', '1080p', '2 GB', 9), item('b', '720p', '9 GB', 99), item('c', '1080p', '5 GB', 1), item('d', '1080p', null, null)];
    assert.equal(order(streams, 'quality'), 'acdb');
    assert.equal(order(streams, 'qualitysize'), 'cadb');
});

test('reads whole numbers within the limit', () => {
    assert.equal(parseCount(' ', 999), null);
    assert.equal(parseCount('999', 999), 999);
    for (const text of ['0', '-1', '1.5', '1000', '05', 'x']) {
        assert.equal(parseCount(text, 999), undefined, text);
    }
});

test('ignores removed settings, so they cannot hide results', () => {
    const previous = {
        version: 1, maxSizeGB: { movie: 10, series: null }, hiddenQualities: ['cam'], sort: 'largest', hiddenFormats: ['threed'],
        minSeeders: 3, hiddenProviders: ['yts'], languages: ['french'], limit: 1,
    };
    const { hiddenProviders: _providers, languages: _languages, limit: _limit, ...kept } = previous;
    assert.deepEqual(parseSaved(JSON.stringify(previous)), { ...kept, shownLanguages: [] });
});

test('offers None, English and every language from the Torrentio page', () => {
    assert.equal(LANGUAGES.length, 43);
    assert.equal(new Set(LANGUAGES.map(({ value }) => value)).size, 43);
    assert.deepEqual(LANGUAGES.slice(0, 2).map(({ value }) => value), ['none', 'english']);
});

test('hides formats', () => {
    assert.equal(filter([item('a', '4k HDR', '1 GB', 1), item('b', '1080p', '1 GB', 1)], { hiddenFormats: ['hdrall'] }), 'b');
});

test('shows only the chosen languages', () => {
    const add = (id: string, languages: string | null, title = 'Movie') => ({
        ...item(id, '1080p', '1 GB', 1),
        description: `${title}\n👤 1 💾 1 GB ⚙️ YTS${languages !== null ? `\n${languages}` : ''}`,
    });
    const streams = [
        add('a', null), add('b', '🇬🇧 / 🇫🇷'), add('c', 'Multi Audio / 🇫🇷'), add('d', 'Dubbed'), add('e', '🇮🇳'),
        add('f', null, 'Movie 🇫🇷'), add('g', 'icelandic'), add('h', 'Multi Subs / 🇷🇸'),
    ];
    const show = (...shownLanguages: string[]) => filter(streams, { shownLanguages });
    assert.equal(show(), 'abcdefgh');
    assert.equal(show('french'), 'bc');
    assert.equal(show('english'), 'b');
    assert.equal(show('none'), 'adf', 'audio labels and flags in titles are not listed languages');
    assert.equal(show('none', 'french'), 'abcdf');
    assert.equal(show('tamil'), 'e');
    assert.equal(show('serbian'), 'h');
    assert.equal(show('thai'), '');
});
