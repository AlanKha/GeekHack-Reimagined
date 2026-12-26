'use client';

import { useState, useTransition, type KeyboardEvent } from 'react';
import { preview } from '@/app/actions';
import { FieldError } from './form-parts';

type Props = {
  id: string;
  label: string;
  defaultValue?: string;
  error?: string;
  autoFocus?: boolean;
};

/**
 * A plain textarea with a preview. The preview is rendered on the server by the same code that
 * renders posts, so it is exact and no markdown parser ships to the browser.
 */
export function Editor({ id, label, defaultValue, error, autoFocus }: Props) {
  const [html, setHtml] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);
  const [pending, startTransition] = useTransition();
  const field = () => document.getElementById(id) as HTMLTextAreaElement | null;

  const showPreview = () =>
    startTransition(async () => {
      setFailed(false);
      try {
        setHtml(await preview(field()?.value ?? ''));
      } catch {
        setFailed(true);
      }
    });

  const onKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
    if (event.key === 'Enter' && (event.metaKey || event.ctrlKey)) {
      event.preventDefault();
      event.currentTarget.form?.requestSubmit();
    }
  };

  const tab = 'quiet aria-pressed:bg-raised aria-pressed:font-semibold aria-pressed:text-ink';
  return (
    <div>
      <div className="mb-1.5 flex items-center justify-between gap-3">
        <label htmlFor={id} className="font-medium">
          {label}
        </label>
        <div role="group" aria-label={`${label} view`} className="flex gap-1">
          <button
            type="button"
            className={tab}
            aria-pressed={html === null}
            onClick={() => setHtml(null)}
          >
            Write
          </button>
          <button type="button" className={tab} aria-pressed={html !== null} onClick={showPreview}>
            {pending ? 'Loading' : 'Preview'}
          </button>
        </div>
      </div>
      <textarea
        id={id}
        name="content"
        className="field"
        hidden={html !== null}
        defaultValue={defaultValue}
        required
        maxLength={20000}
        autoFocus={autoFocus}
        onKeyDown={onKeyDown}
        aria-invalid={error ? true : undefined}
        aria-describedby={`${id}-hint${error ? ` ${id}-error` : ''}`}
      />
      {html !== null && (
        <div role="region" aria-label="Preview" className="field min-h-36">
          {html ? (
            <div className="content" dangerouslySetInnerHTML={{ __html: html }} />
          ) : (
            <p className="text-soft">Nothing to preview yet.</p>
          )}
        </div>
      )}
      <p id={`${id}-hint`} className="mt-1.5 text-sm text-soft">
        Markdown works: **bold**, `code`, &gt; quote, - list. Images are shown as links.
      </p>
      <div role="alert">
        <FieldError
          id={`${id}-error`}
          message={error ?? (failed ? 'The preview could not be loaded. Try again.' : undefined)}
        />
      </div>
    </div>
  );
}
