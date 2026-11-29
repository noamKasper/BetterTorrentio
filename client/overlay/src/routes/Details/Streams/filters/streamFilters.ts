// Copyright (C) 2017-2026 Smart code 203358507
// BetterTorrentio: filter rules. Keep this file free of imports so it can be tested on its own.

type Quality = '4k' | '1080p' | '720p' | '480p' | 'other' | 'screener' | 'cam' | 'unknown';

// Formats use the same names as Torrentio's "qualityfilter" setting.
type Format = 'brremux' | 'hdrall' | 'dolbyvision' | 'dolbyvisionwithhdr' | 'threed' | 'nonthreed';

// 'default' keeps Torrentio's own order. 'quality' means quality, then seeders, as it does in Torrentio.
type Sort = 'default' | 'quality' | 'qualitysize' | 'largest' | 'smallest' | 'seeders';

type Option = { value: string, label: string };

type SharedFilters = {
    sort: Sort,
    hiddenFormats: Format[],
    // Only results in these languages are shown. Empty means all. An earlier version saved "languages" with a
    // different meaning (languages to show first), so that name must not be used again.
    shownLanguages: string[],
    minSeeders: number | null,
};

type Filters = SharedFilters & {
    maxSizeGB: number | null,
    hidden: Quality[],
};

type FilterableStream = { name?: string | null, description?: string | null };

type FilterableGroup<S extends FilterableStream> = {
    addon: { manifest: { id: string } },
    streams: S[],
};

type SizeKind = 'movie' | 'series';

type SavedFilters = SharedFilters & {
    version: 1,
    maxSizeGB: Record<SizeKind, number | null>,
    hiddenQualities: Quality[],
};

const TORRENTIO_ID = 'com.stremio.torrentio.addon';
const QUALITIES: Quality[] = ['4k', '1080p', '720p', '480p', 'other', 'screener', 'cam', 'unknown'];
const FORMATS: Format[] = ['brremux', 'hdrall', 'dolbyvision', 'dolbyvisionwithhdr', 'threed', 'nonthreed'];
const SORTS: Sort[] = ['default', 'quality', 'qualitysize', 'largest', 'smallest', 'seeders'];
const MAX_SEEDERS = 9999;

// From https://torrentio.strem.fun/configure, plus None and English. Torrentio's page has no English option, but its
// results can have that flag. Each label starts with the flag shown in results, and some languages share one.
const NO_LANGUAGE = 'none';
const LANGUAGES: Option[] = [
    { value: NO_LANGUAGE, label: 'None' },
    { value: 'english', label: '🇬🇧 English' },
    { value: 'japanese', label: '🇯🇵 Japanese' },
    { value: 'russian', label: '🇷🇺 Russian' },
    { value: 'italian', label: '🇮🇹 Italian' },
    { value: 'portuguese', label: '🇵🇹 Portuguese' },
    { value: 'spanish', label: '🇪🇸 Spanish' },
    { value: 'latino', label: '🇲🇽 Latino' },
    { value: 'korean', label: '🇰🇷 Korean' },
    { value: 'chinese', label: '🇨🇳 Chinese' },
    { value: 'taiwanese', label: '🇹🇼 Taiwanese' },
    { value: 'french', label: '🇫🇷 French' },
    { value: 'german', label: '🇩🇪 German' },
    { value: 'dutch', label: '🇳🇱 Dutch' },
    { value: 'hindi', label: '🇮🇳 Hindi' },
    { value: 'telugu', label: '🇮🇳 Telugu' },
    { value: 'tamil', label: '🇮🇳 Tamil' },
    { value: 'polish', label: '🇵🇱 Polish' },
    { value: 'lithuanian', label: '🇱🇹 Lithuanian' },
    { value: 'latvian', label: '🇱🇻 Latvian' },
    { value: 'estonian', label: '🇪🇪 Estonian' },
    { value: 'czech', label: '🇨🇿 Czech' },
    { value: 'slovakian', label: '🇸🇰 Slovakian' },
    { value: 'slovenian', label: '🇸🇮 Slovenian' },
    { value: 'hungarian', label: '🇭🇺 Hungarian' },
    { value: 'romanian', label: '🇷🇴 Romanian' },
    { value: 'bulgarian', label: '🇧🇬 Bulgarian' },
    { value: 'serbian', label: '🇷🇸 Serbian' },
    { value: 'croatian', label: '🇭🇷 Croatian' },
    { value: 'ukrainian', label: '🇺🇦 Ukrainian' },
    { value: 'greek', label: '🇬🇷 Greek' },
    { value: 'danish', label: '🇩🇰 Danish' },
    { value: 'finnish', label: '🇫🇮 Finnish' },
    { value: 'swedish', label: '🇸🇪 Swedish' },
    { value: 'norwegian', label: '🇳🇴 Norwegian' },
    { value: 'turkish', label: '🇹🇷 Turkish' },
    { value: 'arabic', label: '🇸🇦 Arabic' },
    { value: 'persian', label: '🇮🇷 Persian' },
    { value: 'hebrew', label: '🇮🇱 Hebrew' },
    { value: 'vietnamese', label: '🇻🇳 Vietnamese' },
    { value: 'indonesian', label: '🇮🇩 Indonesian' },
    { value: 'malay', label: '🇲🇾 Malay' },
    { value: 'thai', label: '🇹🇭 Thai' },
];

const SHARED_DEFAULTS: SharedFilters = {
    sort: 'default',
    hiddenFormats: [],
    shownLanguages: [],
    minSeeders: null,
};
const NO_FILTERS: Filters = { ...SHARED_DEFAULTS, maxSizeGB: null, hidden: [] };

// Labels on the language line that do not name a language.
const NOT_LANGUAGES = ['Dubbed', 'Multi Audio', 'Multi Subs', 'Dual Audio'];
const GIGABYTE = 1024 ** 3;
const UNITS: Record<string, number> = { b: 1, kb: 1024, mb: 1024 ** 2, gb: GIGABYTE, tb: 1024 ** 4 };
const LABELS: Record<string, Quality> = {
    '4k': '4k',
    '2160p': '4k',
    '1080p': '1080p',
    '720p': '720p',
    '480p': '480p',
    'scr': 'screener',
    'cam': 'cam',
    'telesync': 'cam',
    'telecine': 'cam',
};

// The second line of the name holds the quality, for example "[RD+] Torrentio\n1080p HDR".
const qualityLine = (stream: FilterableStream): string => (stream.name ?? '').split('\n')[1]?.trim() ?? '';

const getQuality = (stream: FilterableStream): Quality => {
    const label = qualityLine(stream).split(' ')[0].toLowerCase();
    return label.length === 0 ? 'unknown' : LABELS[label] ?? 'other';
};

const hasFormat = (stream: FilterableStream, format: Format): boolean => {
    const formats = qualityLine(stream).split(' ').slice(1).filter((part) => part !== '|');
    const hdr = formats.some((part) => part.startsWith('HDR'));
    const dolbyVision = formats.includes('DV');
    const threeD = formats.some((part) => part.includes('3D'));
    switch (format) {
        // Torrentio checks hidden data that the UI does not receive, so this checks the release name.
        case 'brremux': return /\bremux\b/i.test(stream.description ?? '');
        case 'hdrall': return hdr || dolbyVision;
        case 'dolbyvision': return dolbyVision && formats.length === 1;
        case 'dolbyvisionwithhdr': return dolbyVision && hdr;
        case 'threed': return threeD;
        case 'nonthreed': return !threeD;
    }
};

const getSize = (stream: FilterableStream): number | null => {
    const match = /💾\s*(\d+(?:\.\d+)?)\s*([kmgt]?b)\b/iu.exec(stream.description ?? '');
    return match !== null ? parseFloat(match[1]) * UNITS[match[2].toLowerCase()] : null;
};

const getSeeders = (stream: FilterableStream): number | null => {
    const match = /👤\s*(\d+)/u.exec(stream.description ?? '');
    return match !== null ? Number(match[1]) : null;
};

// Torrentio adds languages on the line after the one with the provider, for example "Multi Audio / 🇬🇧 / 🇫🇷".
const getLanguages = (stream: FilterableStream): string[] => {
    const line = /⚙[^\n]*\n([^\n]*)/u.exec(stream.description ?? '')?.[1] ?? '';
    return line.split('/').map((part) => part.trim()).filter((part) => part.length > 0 && !NOT_LANGUAGES.includes(part));
};

const hasLanguage = (stream: FilterableStream, shown: string[]): boolean => {
    const languages = getLanguages(stream);
    return languages.length === 0 ?
        shown.includes(NO_LANGUAGE)
        :
        LANGUAGES.some(({ value, label }) => value !== NO_LANGUAGE && shown.includes(value) && languages.includes(label.split(' ')[0]));
};

// Higher is better. Like Torrentio, HDR comes just above the same resolution without it.
const getQualityRank = (stream: FilterableStream): number => {
    const label = qualityLine(stream).split(' ')[0].toLowerCase();
    const height = /^(\d+)p$/.exec(label);
    const ranks: Record<Quality, number> = { '4k': 2160, '1080p': 1080, '720p': 720, '480p': 480, other: 3, unknown: 2, screener: 1, cam: 0 };
    const rank = height !== null ? Number(height[1]) : label === '8k' ? 4320 : ranks[getQuality(stream)];
    return rank > 3 && hasFormat(stream, 'hdrall') ? rank + 1 : rank;
};

// Debrid problems are shown as streams, for example "Torrentio\nRD error".
const isError = (stream: FilterableStream): boolean => /\berror$/i.test(qualityLine(stream));
const isDownload = (stream: FilterableStream): boolean => /^\[[^\]]* download\]/i.test(stream.name ?? '');
const isDebrid = (stream: FilterableStream): boolean => /^\[[^\]]*(?:\+| download)\]/i.test(stream.name ?? '');

const matches = (stream: FilterableStream, filters: Filters): boolean => {
    const { maxSizeGB, minSeeders, shownLanguages } = filters;
    if (filters.hidden.includes(getQuality(stream)) ||
        filters.hiddenFormats.some((format) => hasFormat(stream, format)) ||
        (shownLanguages.length > 0 && !hasLanguage(stream, shownLanguages))) {
        return false;
    }

    // Debrid services do not depend on seeders, so Torrentio ignores this setting for them too.
    const seeders = minSeeders !== null && !isDebrid(stream) ? getSeeders(stream) : null;
    if (minSeeders !== null && seeders !== null && seeders < minSeeders) {
        return false;
    }

    const size = maxSizeGB !== null ? getSize(stream) : null;
    return maxSizeGB === null || size === null || size <= maxSizeGB * GIGABYTE;
};

// Streams that still have to be downloaded by a debrid service stay below ready ones, and errors stay last.
const getSection = (stream: FilterableStream): number => isError(stream) ? 2 : isDownload(stream) ? 1 : 0;

const getSortValues = (stream: FilterableStream, sort: Sort): (number | null)[] => {
    switch (sort) {
        case 'default': return [];
        case 'quality': return [getQualityRank(stream), getSeeders(stream)];
        case 'qualitysize': return [getQualityRank(stream), getSize(stream)];
        case 'seeders': return [getSeeders(stream)];
        default: return [getSize(stream)];
    }
};

// Returns a new list. Equal streams keep Torrentio's order, and missing values go after the others.
const sortStreams = <S extends FilterableStream>(streams: S[], sort: Sort): S[] => {
    if (sort === 'default') {
        return streams;
    }

    const direction = sort === 'smallest' ? 1 : -1;
    return streams
        .map((stream) => ({
            stream,
            section: getSection(stream),
            values: getSortValues(stream, sort),
        }))
        .sort((a, b) => {
            if (a.section !== b.section) {
                return a.section - b.section;
            }

            for (let index = 0; index < a.values.length; index++) {
                const first = a.values[index];
                const second = b.values[index];
                if (first === null || second === null) {
                    if (first !== second) {
                        return first === null ? 1 : -1;
                    }
                } else if (first !== second) {
                    return direction * (first - second);
                }
            }

            return 0;
        })
        .map(({ stream }) => stream);
};

const filterGroups = <S extends FilterableStream, G extends FilterableGroup<S>>(groups: G[], filters: Filters) => {
    const count = (streams: S[]) => streams.filter((stream) => !isError(stream)).length;
    let total = 0;
    let shown = 0;
    const filtered = groups.map((group) => {
        if (group.addon.manifest.id !== TORRENTIO_ID) {
            return group;
        }

        const matching = group.streams.filter((stream) => isError(stream) || matches(stream, filters));
        const streams = sortStreams(matching, filters.sort);
        total += count(group.streams);
        shown += count(streams);
        return { ...group, streams };
    });

    return { groups: filtered, total, shown };
};

// These return null for an empty value ("no limit") and undefined for invalid text.
const parseLimit = (text: string): number | null | undefined => {
    const value = text.trim().replace(',', '.');
    if (value.length === 0) {
        return null;
    }

    const limit = /^\d+(\.\d+)?$/.test(value) ? Number(value) : NaN;
    return Number.isFinite(limit) && limit > 0 ? limit : undefined;
};

const parseCount = (text: string, max: number): number | null | undefined => {
    const value = text.trim();
    if (value.length === 0) {
        return null;
    }

    return /^[1-9]\d*$/.test(value) && Number(value) <= max ? Number(value) : undefined;
};

const sizeKind = (type: string): SizeKind => type === 'movie' ? 'movie' : 'series';

const isLimit = (value: unknown): value is number | null =>
    value === null || (typeof value === 'number' && Number.isFinite(value) && value > 0);

const readCount = (value: unknown, max: number): number | null =>
    typeof value === 'number' ? parseCount(String(value), max) ?? null : null;

const readList = <T extends string>(value: unknown, allowed: T[]): T[] =>
    Array.isArray(value) ? allowed.filter((item) => value.includes(item)) : [];

const parseSaved = (text: string | null): SavedFilters => {
    try {
        const saved = JSON.parse(text ?? 'null');
        if (saved?.version === 1 && isLimit(saved.maxSizeGB?.movie) && isLimit(saved.maxSizeGB?.series) && Array.isArray(saved.hiddenQualities)) {
            // Defaults from earlier versions can lack some settings. Removed ones are ignored, so they cannot hide results.
            return {
                version: 1,
                maxSizeGB: { movie: saved.maxSizeGB.movie, series: saved.maxSizeGB.series },
                hiddenQualities: readList(saved.hiddenQualities, QUALITIES),
                sort: SORTS.includes(saved.sort) ? saved.sort : 'default',
                hiddenFormats: readList(saved.hiddenFormats, FORMATS),
                shownLanguages: readList(saved.shownLanguages, LANGUAGES.map(({ value }) => value)),
                minSeeders: readCount(saved.minSeeders, MAX_SEEDERS),
            };
        }
    } catch {
        // Damaged data is treated like no saved data.
    }

    return { version: 1, maxSizeGB: { movie: null, series: null }, hiddenQualities: [], ...SHARED_DEFAULTS };
};

export type { Filters, Format, Option, Quality, SavedFilters, Sort };
export {
    FORMATS, LANGUAGES, MAX_SEEDERS, NO_FILTERS, QUALITIES, SORTS, TORRENTIO_ID,
    filterGroups, getQuality, getSize, hasFormat, parseCount, parseLimit, parseSaved, sizeKind, sortStreams,
};
