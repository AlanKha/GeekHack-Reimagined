/** [event.code, legend, width in units, kind]. Kinds: a = alpha, m = modifier, x = accent. */
type Key = readonly [code: string, legend: string, width?: number, kind?: 'a' | 'm' | 'x'];

const letters = (row: string): Key[] => [...row].map((c) => [`Key${c}`, c] as const);

const ROWS: readonly (readonly Key[])[] = [
  [
    ['Escape', 'esc', 1, 'x'],
    ...[...'1234567890'].map((c): Key => [`Digit${c}`, c]),
    ['Minus', '-'],
    ['Equal', '='],
    ['Backspace', 'delete', 2, 'm'],
    ['Delete', 'del', 1, 'm'],
  ],
  [
    ['Tab', 'tab', 1.5, 'm'],
    ...letters('QWERTYUIOP'),
    ['BracketLeft', '['],
    ['BracketRight', ']'],
    ['Backslash', '\\', 1.5, 'm'],
    ['PageUp', 'pgup', 1, 'm'],
  ],
  [
    ['CapsLock', 'caps', 1.75, 'm'],
    ...letters('ASDFGHJKL'),
    ['Semicolon', ';'],
    ['Quote', "'"],
    ['Enter', 'return', 2.25, 'x'],
    ['PageDown', 'pgdn', 1, 'm'],
  ],
  [
    ['ShiftLeft', 'shift', 2.25, 'm'],
    ...letters('ZXCVBNM'),
    ['Comma', ','],
    ['Period', '.'],
    ['Slash', '/'],
    ['ShiftRight', 'shift', 1.75, 'm'],
    ['ArrowUp', '↑', 1, 'm'],
    ['End', 'end', 1, 'm'],
  ],
  [
    ['ControlLeft', 'ctrl', 1.25, 'm'],
    ['AltLeft', 'alt', 1.25, 'm'],
    ['MetaLeft', 'cmd', 1.25, 'm'],
    ['Space', '', 6.25],
    ['MetaRight', 'cmd', 1, 'm'],
    ['AltRight', 'alt', 1, 'm'],
    ['ControlRight', 'fn', 1, 'm'],
    ['ArrowLeft', '←', 1, 'm'],
    ['ArrowDown', '↓', 1, 'm'],
    ['ArrowRight', '→', 1, 'm'],
  ],
];

const U = 60;
const PAD = 18;
const WIDTH = 16 * U + PAD * 2;
const HEIGHT = 5 * U + PAD * 2;

/**
 * A 65% board seen from above, coloured by the nearest `.ks-*` class. Decorative: it is hidden
 * from assistive technology, and home-board.tsx makes it react to typing.
 */
export function Keyboard({ className = '' }: { className?: string }) {
  return (
    <svg
      viewBox={`0 0 ${WIDTH} ${HEIGHT + 10}`}
      className={`board ${className}`}
      aria-hidden="true"
      focusable="false"
    >
      <rect className="board-side" y="10" width={WIDTH} height={HEIGHT} rx="22" />
      <rect className="board-case" width={WIDTH} height={HEIGHT} rx="22" />
      <rect className="board-well" x="12" y="12" width={WIDTH - 24} height={HEIGHT - 24} rx="11" />
      {ROWS.map((row, y) => {
        let x = PAD;
        return row.map(([code, legend, units = 1, kind = 'a']) => {
          const left = x;
          const width = units * U;
          x += width;
          return (
            <g key={code} data-code={code} className={`key key-${kind} row-${y}`}>
              <rect
                className="key-skirt"
                x={left + 1.5}
                y={PAD + y * U + 1.5}
                width={width - 3}
                height={U - 3}
                rx="8"
              />
              <g className="key-top">
                <rect
                  className="key-face"
                  x={left + 7}
                  y={PAD + y * U + 4}
                  width={width - 14}
                  height={U - 16}
                  rx="6"
                />
                {legend && (
                  <text
                    x={left + 14}
                    y={PAD + y * U + (legend.length > 1 ? 22 : 25)}
                    fontSize={legend.length > 1 ? 11.5 : 17}
                  >
                    {legend}
                  </text>
                )}
              </g>
            </g>
          );
        });
      })}
    </svg>
  );
}
