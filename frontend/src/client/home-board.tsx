'use client';

import { useEffect, useRef, useState, useSyncExternalStore, type ReactNode } from 'react';
import { KEYSETS } from '@/lib/keysets';

let audio: AudioContext | undefined;

/** A short filtered noise burst over a falling sine: close enough to a lubed linear. */
function thock() {
  audio ??= new AudioContext();
  const now = audio.currentTime;
  const out = audio.createGain();
  out.gain.setValueAtTime(0.35, now);
  out.gain.exponentialRampToValueAtTime(0.001, now + 0.09);
  out.connect(audio.destination);

  const body = audio.createOscillator();
  body.frequency.setValueAtTime(210 + Math.random() * 40, now);
  body.frequency.exponentialRampToValueAtTime(85, now + 0.07);
  body.connect(out);
  body.start(now);
  body.stop(now + 0.1);

  const noise = audio.createBuffer(1, audio.sampleRate * 0.03, audio.sampleRate);
  const samples = noise.getChannelData(0);
  for (let i = 0; i < samples.length; i++) samples[i] = Math.random() * 2 - 1;
  const click = audio.createBufferSource();
  const filter = audio.createBiquadFilter();
  filter.type = 'lowpass';
  filter.frequency.value = 1400;
  click.buffer = noise;
  click.connect(filter).connect(out);
  click.start(now);
}

const PICKED = 'keyset-picked';

function subscribe(listener: () => void) {
  addEventListener(PICKED, listener);
  return () => removeEventListener(PICKED, listener);
}

function pick(id: string) {
  document.documentElement.dataset.keyset = id;
  try {
    localStorage.setItem('keyset', id);
  } catch {
    // Storage is blocked: the colours still change, for this visit only.
  }
  dispatchEvent(new Event(PICKED));
}

/** Presses the drawn keys along with the real ones. It only watches: no key is ever swallowed. */
export function BoardStage({ children }: { children: ReactNode }) {
  const stage = useRef<HTMLDivElement>(null);
  const [sound, setSound] = useState(false);
  const soundOn = useRef(false);
  const id = useSyncExternalStore(
    subscribe,
    () => document.documentElement.dataset.keyset,
    () => undefined,
  );
  const picked = KEYSETS.find((set) => set.id === id) ?? KEYSETS[0];

  useEffect(() => {
    const root = stage.current;
    if (!root) return;
    const keys = new Map(
      [...root.querySelectorAll<SVGGElement>('[data-code]')].map((k) => [k.dataset.code, k]),
    );
    const press = (key: SVGGElement | null | undefined) => {
      if (!key || 'down' in key.dataset) return;
      key.dataset.down = '';
      if (soundOn.current) thock();
    };
    const releaseAll = () => keys.forEach((key) => delete key.dataset.down);
    const onDown = (event: KeyboardEvent) => press(keys.get(event.code));
    const onUp = (event: KeyboardEvent) => {
      // macOS sends no keyup for letters released while Command is held.
      if (event.key === 'Meta') return releaseAll();
      delete keys.get(event.code)?.dataset.down;
    };
    const onPointer = (event: PointerEvent) =>
      press((event.target as Element).closest<SVGGElement>('[data-code]'));

    addEventListener('keydown', onDown);
    addEventListener('keyup', onUp);
    addEventListener('blur', releaseAll);
    addEventListener('pointerup', releaseAll);
    addEventListener('pointercancel', releaseAll);
    root.addEventListener('pointerdown', onPointer);
    return () => {
      removeEventListener('keydown', onDown);
      removeEventListener('keyup', onUp);
      removeEventListener('blur', releaseAll);
      removeEventListener('pointerup', releaseAll);
      removeEventListener('pointercancel', releaseAll);
      root.removeEventListener('pointerdown', onPointer);
    };
  }, []);

  return (
    <>
      <div ref={stage} className="hero-board">
        {children}
      </div>
      <div className="hero-tools">
        <div className="flex items-center gap-3">
          <p className="text-sm">
            <strong className="font-semibold">GMK {picked.name}</strong> by {picked.designer},{' '}
            {picked.year}
          </p>
          <button
            type="button"
            className="desk-button"
            aria-pressed={sound}
            onClick={() => {
              soundOn.current = !sound;
              setSound(!sound);
              if (!sound) thock();
            }}
          >
            Sound {sound ? 'on' : 'off'}
          </button>
        </div>
        <div role="group" aria-label="Keyset colours" className="flex flex-wrap gap-1">
          {KEYSETS.map((set) => (
            <button
              key={set.id}
              type="button"
              className={`swatch ks-${set.id}`}
              title={set.name}
              aria-pressed={set === picked}
              onClick={() => pick(set.id)}
            >
              <span className="sr-only">{set.name}</span>
            </button>
          ))}
        </div>
      </div>
    </>
  );
}
