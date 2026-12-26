/**
 * GMK keysets people still ask to have rerun. Colours are in styles/keysets.css as `.ks-<id>`, and
 * docs/keysets.md has the sources.
 */
export const KEYSETS = [
  { id: 'serika', name: 'Serika', designer: 'Zambumon', year: 2018 },
  { id: 'olivia', name: 'Olivia', designer: 'olivia', year: 2018 },
  { id: 'botanical', name: 'Botanical', designer: 'Hazzy', year: 2020 },
  { id: 'oblivion', name: 'Oblivion', designer: 'Oblotzky', year: 2017 },
  { id: 'skeletor', name: 'Skeletor', designer: 'Nubbinator', year: 2016 },
  { id: 'nautilus', name: 'Nautilus', designer: 'Zambumon', year: 2017 },
  { id: 'camping', name: 'Camping', designer: 'kingnestea', year: 2018 },
  { id: 'taro', name: 'Taro', designer: 'pwade3', year: 2018 },
  { id: 'hyperfuse', name: 'HyperFuse', designer: 'BunnyLake', year: 2015 },
  { id: 'metropolis', name: 'Metropolis', designer: 'Nephlock', year: 2019 },
  { id: 'necro', name: 'Necro', designer: 'jessica', year: 2018 },
  { id: 'samurai', name: 'Red Samurai', designer: 'RedSuns', year: 2018 },
] as const;

export type Keyset = (typeof KEYSETS)[number]['id'];

const BY_CATEGORY: Record<string, Keyset> = {
  keyboards: 'nautilus',
  switches: 'skeletor',
  keycaps: 'olivia',
  'making-stuff': 'oblivion',
  'interest-checks': 'taro',
  'group-buys': 'serika',
  classifieds: 'hyperfuse',
  'off-topic': 'camping',
};

export const keysetClass = (slug: string) => `ks-${BY_CATEGORY[slug] ?? 'botanical'}`;
