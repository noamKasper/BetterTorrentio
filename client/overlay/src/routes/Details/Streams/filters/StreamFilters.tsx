// Copyright (C) 2017-2026 Smart code 203358507
// BetterTorrentio: filter button and panel.

import React, { useCallback, useEffect, useState } from 'react';
import classNames from 'classnames';
import { useTranslation } from 'react-i18next';
import Button from 'stremio/components/Button';
import TextInput from 'stremio/components/TextInput';
import {
    FORMATS, LANGUAGES, MAX_SEEDERS, QUALITIES, SORTS, parseCount, parseLimit,
    type Filters, type Format, type Quality, type Sort,
} from './streamFilters';
import type { StreamFiltersState } from './useStreamFilters';
import styles from './StreamFilters.less';

type Props = {
    state: StreamFiltersState,
    shown: number,
    total: number,
};

type NumberFieldProps = {
    label: string,
    value: number | null,
    placeholder: string,
    error: string,
    parse: (text: string) => number | null | undefined,
    onChange: (value: number | null) => void,
    onValidChange: (label: string, valid: boolean) => void,
};

type ChipsProps<T extends string> = {
    label: string,
    options: { value: T, label: string }[],
    selected: (value: T) => boolean,
    // 'show' crosses out options that are off.
    kind: 'show' | 'pick' | 'single',
    onSelect: (value: T) => void,
};

type Tab = 'general' | 'languages' | 'sort';

type SectionProps = {
    label: string,
    count: number,
    children: React.ReactNode,
};

const TABS: Tab[] = ['general', 'languages', 'sort'];

const QUALITY_LABELS: Record<Quality, string> = {
    '4k': '4k',
    '1080p': '1080p',
    '720p': '720p',
    '480p': '480p',
    'other': 'Other',
    'screener': 'Screener',
    'cam': 'Cam',
    'unknown': 'Unknown',
};

const FORMAT_LABELS: Record<Format, string> = {
    brremux: 'BluRay REMUX',
    hdrall: 'HDR/HDR10+/Dolby Vision',
    dolbyvision: 'Dolby Vision only',
    dolbyvisionwithhdr: 'Dolby Vision + HDR',
    threed: '3D',
    nonthreed: 'Everything except 3D',
};

const QUALITY_OPTIONS = QUALITIES.map((value) => ({ value, label: QUALITY_LABELS[value] }));
const FORMAT_OPTIONS = FORMATS.map((value) => ({ value, label: FORMAT_LABELS[value] }));

const parseSeeders = (text: string) => parseCount(text, MAX_SEEDERS);
const toggle = <T extends string>(list: T[], value: T): T[] =>
    list.includes(value) ? list.filter((other) => other !== value) : [...list, value];

// Keeps its own text while typing, such as "1.". The parent remounts it to reset the text.
const NumberField = ({ label, value, placeholder, error, parse, onChange, onValidChange }: NumberFieldProps) => {
    const [text, setText] = useState(value !== null ? String(value) : '');
    const invalid = parse(text) === undefined;

    const onTextChange = useCallback((event: React.ChangeEvent<HTMLInputElement>) => {
        const parsed = parse(event.target.value);
        setText(event.target.value);
        onValidChange(label, parsed !== undefined);
        if (parsed !== undefined) {
            onChange(parsed);
        }
    }, [label, parse, onChange, onValidChange]);

    return (
        <React.Fragment>
            <label className={styles['field']}>
                <span>{label}</span>
                <TextInput
                    className={classNames(styles['field-input'], { [styles['invalid']]: invalid })}
                    type={'text'}
                    inputMode={'decimal'}
                    value={text}
                    placeholder={placeholder}
                    aria-invalid={invalid}
                    onChange={onTextChange}
                />
            </label>
            {invalid ? <div className={styles['error']} role={'alert'}>{error}</div> : null}
        </React.Fragment>
    );
};

const Chips = <T extends string>({ label, options, selected, kind, onSelect }: ChipsProps<T>) => (
    <div className={styles['chips']} role={kind === 'single' ? 'radiogroup' : 'group'} aria-label={label}>
        {
            options.map((option) => (
                <Button
                    key={option.value}
                    className={classNames(styles['chip'], styles[kind], { [styles['selected']]: selected(option.value) })}
                    role={kind === 'single' ? 'radio' : 'checkbox'}
                    activateOnSpace={true}
                    aria-checked={selected(option.value)}
                    onClick={() => onSelect(option.value)}
                >
                    {option.label}
                </Button>
            ))
        }
    </div>
);

const Section = ({ label, count, children }: SectionProps) => {
    const [open, setOpen] = useState(false);
    return (
        <div className={styles['section']}>
            <Button className={styles['section-toggle']} role={'button'} activateOnSpace={true} aria-expanded={open} onClick={() => setOpen(!open)}>
                <div className={styles['section-label']}>{label}</div>
                <div className={styles['count']}>{count > 0 ? count : null}</div>
                <div className={styles['count']} aria-hidden={'true'}>{open ? '−' : '+'}</div>
            </Button>
            {open ? children : null}
        </div>
    );
};

const StreamFilters = ({ state, shown, total }: Props) => {
    const { t } = useTranslation();
    const { title, filters, setFilters, showAll, restoreDefault, saveDefault } = state;
    const [open, setOpen] = useState(false);
    const [tab, setTab] = useState<Tab>('general');
    const [saved, setSaved] = useState<boolean | null>(null);
    const [fieldsVersion, setFieldsVersion] = useState(0);
    const [invalidFields, setInvalidFields] = useState<string[]>([]);
    const invalid = invalidFields.length > 0;

    useEffect(() => setSaved(null), [title, filters]);
    // Number fields start again with their last valid value in these cases.
    useEffect(() => setInvalidFields([]), [title, open, tab]);

    const change = (changes: Partial<Filters>) => setFilters({ ...filters, ...changes });

    const onValidChange = useCallback((label: string, valid: boolean) => {
        setSaved(null);
        setInvalidFields((fields) => [...fields.filter((field) => field !== label), ...(valid ? [] : [label])]);
    }, []);

    const reset = (action: () => void) => {
        action();
        setInvalidFields([]);
        setFieldsVersion((version) => version + 1);
    };

    const sortLabels: Record<Sort, string> = {
        default: t('BETTER_TORRENTIO_SORT_DEFAULT', { defaultValue: 'Torrentio order' }),
        quality: t('BETTER_TORRENTIO_SORT_QUALITY', { defaultValue: 'Quality, then seeders' }),
        qualitysize: t('BETTER_TORRENTIO_SORT_QUALITY_SIZE', { defaultValue: 'Quality, then size' }),
        largest: t('BETTER_TORRENTIO_SORT_LARGEST', { defaultValue: 'Largest' }),
        smallest: t('BETTER_TORRENTIO_SORT_SMALLEST', { defaultValue: 'Smallest' }),
        seeders: t('BETTER_TORRENTIO_SORT_SEEDERS', { defaultValue: 'Most seeders' }),
    };
    const labels = {
        size: t('BETTER_TORRENTIO_MAX_SIZE', { defaultValue: 'Maximum size (GB)' }),
        seeders: t('BETTER_TORRENTIO_MIN_SEEDERS', { defaultValue: 'Minimum seeders' }),
        qualities: t('BETTER_TORRENTIO_QUALITIES', { defaultValue: 'Qualities to show' }),
        sort: t('BETTER_TORRENTIO_SORT_TAB', { defaultValue: 'Sort' }),
        formats: t('BETTER_TORRENTIO_FORMATS', { defaultValue: 'Formats to hide' }),
        general: t('BETTER_TORRENTIO_GENERAL', { defaultValue: 'General' }),
        languages: t('BETTER_TORRENTIO_LANGUAGES', { defaultValue: 'Languages' }),
    };
    const noLimit = t('BETTER_TORRENTIO_NO_LIMIT', { defaultValue: 'No limit' });

    const hiddenCount = filters.hidden.length + filters.hiddenFormats.length;
    const summary = [
        filters.maxSizeGB !== null ? t('BETTER_TORRENTIO_UP_TO', { size: filters.maxSizeGB, defaultValue: 'up to {{size}} GB' }) : null,
        filters.minSeeders !== null ? t('BETTER_TORRENTIO_SEEDERS', { number: filters.minSeeders, defaultValue: '{{number}}+ seeders' }) : null,
        hiddenCount > 0 ? t('BETTER_TORRENTIO_HIDDEN', { number: hiddenCount, defaultValue: '{{number}} hidden' }) : null,
        filters.shownLanguages.length > 0 ? t('BETTER_TORRENTIO_LANGUAGE_COUNT', { number: filters.shownLanguages.length, defaultValue: 'languages: {{number}}' }) : null,
        filters.sort !== 'default' ? sortLabels[filters.sort] : null,
    ].filter((part) => part !== null).join(', ');

    return (
        <div className={styles['stream-filters']}>
            <Button className={styles['toggle']} role={'button'} activateOnSpace={true} aria-expanded={open} onClick={() => setOpen(!open)}>
                <div className={styles['summary']}>
                    {t('BETTER_TORRENTIO_FILTERS', { defaultValue: 'Torrentio filters' })}
                    {summary.length > 0 ? `: ${summary}` : null}
                </div>
                <div className={styles['count']} role={'status'}>{`${shown} / ${total}`}</div>
            </Button>
            {
                open ?
                    <div className={styles['panel']}>
                        <div className={styles['tabs']} role={'tablist'}>
                            {
                                TABS.map((value) => (
                                    <Button
                                        key={value}
                                        className={classNames(styles['tab'], { [styles['selected']]: tab === value })}
                                        role={'tab'}
                                        activateOnSpace={true}
                                        aria-selected={tab === value}
                                        onClick={() => setTab(value)}
                                    >
                                        {labels[value]}
                                        {value === 'languages' && filters.shownLanguages.length > 0 ? ` (${filters.shownLanguages.length})` : null}
                                    </Button>
                                ))
                            }
                        </div>
                        <div key={tab} className={styles['settings']} role={'tabpanel'} aria-label={labels[tab]}>
                            {
                                tab === 'general' ?
                                    <React.Fragment>
                                        <React.Fragment key={`${title} ${fieldsVersion}`}>
                                            <NumberField
                                                label={labels.size}
                                                value={filters.maxSizeGB}
                                                placeholder={noLimit}
                                                error={t('BETTER_TORRENTIO_INVALID_SIZE', { defaultValue: 'Enter a number above 0, or leave this empty.' })}
                                                parse={parseLimit}
                                                onChange={(maxSizeGB) => change({ maxSizeGB })}
                                                onValidChange={onValidChange}
                                            />
                                            <NumberField
                                                label={labels.seeders}
                                                value={filters.minSeeders}
                                                placeholder={t('BETTER_TORRENTIO_ANY', { defaultValue: 'Any' })}
                                                error={t('BETTER_TORRENTIO_INVALID_COUNT', { max: MAX_SEEDERS, defaultValue: 'Enter a whole number from 1 to {{max}}, or leave this empty.' })}
                                                parse={parseSeeders}
                                                onChange={(minSeeders) => change({ minSeeders })}
                                                onValidChange={onValidChange}
                                            />
                                        </React.Fragment>
                                        <Chips
                                            label={labels.qualities}
                                            options={QUALITY_OPTIONS}
                                            kind={'show'}
                                            selected={(quality) => !filters.hidden.includes(quality)}
                                            onSelect={(quality) => change({ hidden: toggle(filters.hidden, quality) })}
                                        />
                                        <Section label={labels.formats} count={filters.hiddenFormats.length}>
                                            <Chips
                                                label={labels.formats}
                                                options={FORMAT_OPTIONS}
                                                kind={'pick'}
                                                selected={(format) => filters.hiddenFormats.includes(format)}
                                                onSelect={(format) => change({ hiddenFormats: toggle(filters.hiddenFormats, format) })}
                                            />
                                        </Section>
                                    </React.Fragment>
                                    :
                                    null
                            }
                            {
                                tab === 'languages' ?
                                    <React.Fragment>
                                        <div className={styles['hint']}>
                                            {t('BETTER_TORRENTIO_LANGUAGES_HINT', { defaultValue: 'Choose the languages you want. If you choose nothing, all results are shown. None means results with no language listed, which are often English.' })}
                                        </div>
                                        <Chips
                                            label={labels.languages}
                                            options={LANGUAGES}
                                            kind={'pick'}
                                            selected={(language) => filters.shownLanguages.includes(language)}
                                            onSelect={(language) => change({ shownLanguages: toggle(filters.shownLanguages, language) })}
                                        />
                                    </React.Fragment>
                                    :
                                    null
                            }
                            {
                                tab === 'sort' ?
                                    <Chips
                                        label={labels.sort}
                                        options={SORTS.map((value) => ({ value, label: sortLabels[value] }))}
                                        kind={'single'}
                                        selected={(sort) => filters.sort === sort}
                                        onSelect={(sort) => change({ sort })}
                                    />
                                    :
                                    null
                            }
                        </div>
                        <div className={styles['chips']}>
                            <Button className={styles['chip']} role={'button'} activateOnSpace={true} disabled={invalid} aria-disabled={invalid} onClick={() => !invalid && setSaved(saveDefault())}>
                                {t('BETTER_TORRENTIO_SAVE', { defaultValue: 'Save as default' })}
                            </Button>
                            <Button className={styles['chip']} role={'button'} activateOnSpace={true} onClick={() => reset(restoreDefault)}>
                                {t('BETTER_TORRENTIO_RESTORE', { defaultValue: 'Use my default' })}
                            </Button>
                            <Button className={styles['chip']} role={'button'} activateOnSpace={true} onClick={() => reset(showAll)}>
                                {t('BETTER_TORRENTIO_SHOW_ALL', { defaultValue: 'Show all' })}
                            </Button>
                        </div>
                        {
                            saved !== null ?
                                <div className={saved ? styles['saved'] : styles['error']} role={'status'}>
                                    {
                                        saved ?
                                            t('BETTER_TORRENTIO_SAVED', { defaultValue: 'Default saved.' })
                                            :
                                            t('BETTER_TORRENTIO_NOT_SAVED', { defaultValue: 'Could not save. These filters are only temporary.' })
                                    }
                                </div>
                                :
                                null
                        }
                    </div>
                    :
                    null
            }
        </div>
    );
};

export default StreamFilters;
