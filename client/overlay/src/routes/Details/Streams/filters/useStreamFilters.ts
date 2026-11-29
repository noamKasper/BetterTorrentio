// Copyright (C) 2017-2026 Smart code 203358507
// BetterTorrentio: temporary filters and saved defaults.

import { useCallback, useEffect, useState } from 'react';
import { useParams } from 'react-router';
import { NO_FILTERS, parseSaved, sizeKind, type Filters, type SavedFilters } from './streamFilters';

const STORAGE_KEY = 'betterTorrentio.streamFilters';

// Kept outside React so temporary filters survive opening another episode or the player.
let session: { title: string, filters: Filters } | null = null;

const readSaved = (): SavedFilters => {
    try {
        return parseSaved(window.localStorage.getItem(STORAGE_KEY));
    } catch {
        return parseSaved(null);
    }
};

const readDefault = (type: string): Filters => {
    const { version: _version, maxSizeGB, hiddenQualities, ...shared } = readSaved();
    return { ...shared, maxSizeGB: maxSizeGB[sizeKind(type)], hidden: hiddenQualities };
};

const useStreamFilters = (type: string) => {
    const { id } = useParams();
    const title = `${type}/${id ?? ''}`;
    const load = () => ({ title, filters: session?.title === title ? session.filters : readDefault(type) });
    const [state, setState] = useState(load);
    const current = state.title === title ? state : load();
    if (current !== state) {
        setState(current);
    }

    useEffect(() => {
        if (session !== null && session.title !== title) {
            session = null;
        }
    }, [title]);

    const setFilters = useCallback((filters: Filters) => {
        session = { title, filters };
        setState({ title, filters });
    }, [title]);

    // Clears everything that hides results but keeps the order.
    const showAll = useCallback(() => {
        setFilters({ ...NO_FILTERS, sort: current.filters.sort });
    }, [setFilters, current.filters.sort]);

    const restoreDefault = useCallback(() => {
        session = null;
        setState({ title, filters: readDefault(type) });
    }, [title, type]);

    const saveDefault = useCallback((): boolean => {
        const { maxSizeGB, hidden, ...shared } = current.filters;
        const saved: SavedFilters = {
            ...shared,
            version: 1,
            maxSizeGB: { ...readSaved().maxSizeGB, [sizeKind(type)]: maxSizeGB },
            hiddenQualities: hidden,
        };
        try {
            window.localStorage.setItem(STORAGE_KEY, JSON.stringify(saved));
            return true;
        } catch {
            return false;
        }
    }, [type, current.filters]);

    return { title, filters: current.filters, setFilters, showAll, restoreDefault, saveDefault };
};

export type StreamFiltersState = ReturnType<typeof useStreamFilters>;
export default useStreamFilters;
