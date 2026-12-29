const LETTERS = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ';
const NUMBERS = '0123456789';
const SYMBOLS = '!@%^&*_+~:;?,.-=';

const UINT32_RANGE = 2 ** 32;

// Returns a uniform random integer in [0, max) from a cryptographically secure source.
// Values past the largest multiple of max are redrawn, to avoid modulo bias.
function secureRandomInt(max) {
  const limit = UINT32_RANGE - (UINT32_RANGE % max);
  const buffer = new Uint32Array(1);

  do {
    window.crypto.getRandomValues(buffer);
  } while (buffer[0] >= limit);

  return buffer[0] % max;
}

function pick(chars) {
  return chars[secureRandomInt(chars.length)];
}

// Fisher-Yates shuffle
function shuffle(items) {
  for (let i = items.length - 1; i > 0; i--) {
    const j = secureRandomInt(i + 1);
    [items[i], items[j]] = [items[j], items[i]];
  }
  return items;
}

// Generates a password of exactly the given length, with at least one character of each included type
export function generatePassword({ length, includeNumbers, includeSymbols }) {
  const types = [LETTERS];
  if (includeNumbers) types.push(NUMBERS);
  if (includeSymbols) types.push(SYMBOLS);

  const allChars = types.join('');
  const chars = types.map(pick);

  while (chars.length < length) {
    chars.push(pick(allChars));
  }

  return shuffle(chars).join('');
}
