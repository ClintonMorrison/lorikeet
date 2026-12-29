import { webcrypto } from 'crypto';
import { generatePassword } from './generatePassword';

beforeAll(() => {
  // jsdom does not provide window.crypto
  Object.defineProperty(window, 'crypto', { value: webcrypto, configurable: true });
});

it('generates passwords of exactly the requested length', () => {
  for (let length = 6; length <= 25; length++) {
    const password = generatePassword({ length, includeNumbers: true, includeSymbols: true });
    expect(password).toHaveLength(length);
  }
});

it('includes at least one character of each selected type', () => {
  for (let i = 0; i < 500; i++) {
    const password = generatePassword({ length: 6, includeNumbers: true, includeSymbols: true });
    expect(password).toMatch(/[a-zA-Z]/);
    expect(password).toMatch(/[0-9]/);
    expect(password).toMatch(/[^a-zA-Z0-9]/);
  }
});

it('leaves out types that are not selected', () => {
  for (let i = 0; i < 500; i++) {
    expect(generatePassword({ length: 12, includeNumbers: false, includeSymbols: false })).toMatch(/^[a-zA-Z]+$/);
    expect(generatePassword({ length: 12, includeNumbers: true, includeSymbols: false })).toMatch(/^[a-zA-Z0-9]+$/);
  }
});

it('does not use Math.random', () => {
  const spy = jest.spyOn(Math, 'random');
  generatePassword({ length: 25, includeNumbers: true, includeSymbols: true });
  expect(spy).not.toHaveBeenCalled();
  spy.mockRestore();
});
