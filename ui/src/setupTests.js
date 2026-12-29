// Loaded by react-scripts before each test file
import { TextDecoder, TextEncoder } from 'util';

// react-router needs these, and jsdom does not provide them
Object.assign(global, { TextDecoder, TextEncoder });
