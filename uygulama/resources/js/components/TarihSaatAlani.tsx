import { useEffect, useId, useRef, useState, type ReactNode } from 'react';
import { Alan } from './Arayuz';
import { inputClass } from './Kimlik';
import { guvenliSaatDilimi, localInputToRfc3339, rfc3339ToLocalInput } from './zaman';

export type TarihSaatAlaniProps = {
    name?: string;
    label: string;
    timeZone?: string | null;
    defaultValue?: string | null;
    value?: string;
    onChange?: (rfc3339: string, error?: string) => void;
    required?: boolean;
    readOnly?: boolean;
    disabled?: boolean;
    hint?: ReactNode;
    error?: string | string[];
    className?: string;
    id?: string;
};

export function TarihSaatAlani({
    name,
    label,
    timeZone,
    defaultValue,
    value,
    onChange,
    required,
    readOnly,
    disabled,
    hint,
    error,
    className = '',
    id,
}: TarihSaatAlaniProps) {
    const generatedId = useId();
    const inputId = id ?? generatedId;
    const tz = guvenliSaatDilimi(timeZone);
    const isControlled = value !== undefined;
    const initialIso = isControlled ? value : (defaultValue ?? '');

    const [localValue, setLocalValue] = useState<string>(() => rfc3339ToLocalInput(initialIso, tz));
    const [rfcValue, setRfcValue] = useState<string>(() => {
        const initialLocal = rfc3339ToLocalInput(initialIso, tz);
        // Dokunulmayan tarih olduğu gibi geri gider; saniyesi ve yinelenen saatteki farkı kaybolmaz.
        return initialLocal ? initialIso : '';
    });
    const [tzError, setTzError] = useState<string | undefined>(undefined);

    const inputRef = useRef<HTMLInputElement>(null);
    const lastEmittedRef = useRef<string | undefined>(isControlled ? value : undefined);
    const prevTzRef = useRef<string>(tz);

    useEffect(() => {
        if (!isControlled) return;
        if (value === lastEmittedRef.current && prevTzRef.current === tz) return;
        lastEmittedRef.current = value;
        prevTzRef.current = tz;

        const nextLocal = rfc3339ToLocalInput(value, tz);
        setLocalValue(nextLocal);
        if (!nextLocal) {
            setRfcValue('');
            setTzError(undefined);
            return;
        }
        setRfcValue(value);
        setTzError(undefined);
    }, [isControlled, value, tz]);

    useEffect(() => {
        if (isControlled || prevTzRef.current === tz) return;
        prevTzRef.current = tz;
        if (!localValue) {
            setRfcValue('');
            setTzError(undefined);
            return;
        }
        const converted = localInputToRfc3339(localValue, tz);
        setRfcValue(converted.value);
        setTzError(converted.error);
    }, [isControlled, localValue, tz]);

    useEffect(() => {
        if (inputRef.current) {
            inputRef.current.setCustomValidity(tzError ?? '');
        }
    }, [tzError]);

    function handleLocalChange(nextLocal: string) {
        setLocalValue(nextLocal);
        if (!nextLocal) {
            setRfcValue('');
            setTzError(undefined);
            if (isControlled) lastEmittedRef.current = '';
            onChange?.('', undefined);
            return;
        }
        const converted = localInputToRfc3339(nextLocal, tz);
        setRfcValue(converted.value);
        setTzError(converted.error);
        if (isControlled) lastEmittedRef.current = converted.value;
        onChange?.(converted.value, converted.error);
    }

    const mergedError = tzError ?? error;

    return (
        <Alan
            label={`${label} (${tz})`}
            htmlFor={inputId}
            hint={hint}
            error={mergedError}
            required={required}
            className={className}
        >
            <input
                ref={inputRef}
                id={inputId}
                type="datetime-local"
                className={inputClass}
                value={localValue}
                onChange={(e) => handleLocalChange(e.target.value)}
                required={required}
                readOnly={readOnly}
                disabled={disabled}
            />
            {name && <input type="hidden" name={name} value={rfcValue} disabled={disabled} />}
        </Alan>
    );
}
