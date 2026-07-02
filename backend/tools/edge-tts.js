/**
 * edge-tts.js — Microsoft Edge TTS helper for Flash News Studio
 *
 * Usage: node edge-tts.js <voice> < <text via stdin>
 * Output: base64-encoded MP3 audio to stdout
 * Errors: written to stderr, exit code 1
 *
 * Requires: edge-tts-universal npm package installed in the same directory
 * Install: cd backend/tools && npm install
 */

import { EdgeTTS } from 'edge-tts-universal';

// Read voice from argument
const voice = process.argv[2] || 'id-ID-ArdiNeural';

// Read text from stdin
async function readStdin() {
  return new Promise((resolve, reject) => {
    const chunks = [];
    process.stdin.on('data', (chunk) => chunks.push(chunk));
    process.stdin.on('end', () => resolve(Buffer.concat(chunks).toString('utf8').trim()));
    process.stdin.on('error', reject);
  });
}

async function main() {
  const text = await readStdin();

  if (!text) {
    process.stderr.write('Error: No text provided via stdin\n');
    process.exit(1);
  }

  if (text.length > 5000) {
    process.stderr.write(`Warning: Text too long (${text.length} chars), truncating to 5000\n`);
  }

  const inputText = text.slice(0, 5000);

  try {
    const tts = new EdgeTTS(inputText, voice, {
      rate: '+0%',
      volume: '+0%',
      pitch: '+0Hz',
    });

    const result = await tts.synthesize();

    // Convert Blob to Buffer
    const arrayBuffer = await result.audio.arrayBuffer();
    const buffer = Buffer.from(arrayBuffer);

    // Write base64 to stdout (Go backend reads this)
    const b64 = buffer.toString('base64');
    process.stdout.write(b64);
    process.exit(0);
  } catch (err) {
    process.stderr.write(`Edge TTS error: ${err.message || err}\n`);
    process.exit(1);
  }
}

main().catch((err) => {
  process.stderr.write(`Unhandled error: ${err.message || err}\n`);
  process.exit(1);
});
