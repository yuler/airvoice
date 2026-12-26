import assert from 'node:assert/strict';
import test from 'node:test';
import { END, STEP_T, STILL_T, sceneAt } from './heroTimeline.ts';

test('step timestamps are strictly increasing within [0, END]', () => {
  assert.equal(STEP_T.length, 5);
  assert.equal(STEP_T[0], 0);
  for (let i = 1; i < STEP_T.length; i++) {
    assert.ok(STEP_T[i] > STEP_T[i - 1], `STEP_T[${i}] should be > STEP_T[${i - 1}]`);
  }
  assert.ok(STEP_T[STEP_T.length - 1] < END);
  assert.ok(STILL_T > STEP_T[4] && STILL_T < END);
});

test('each step boundary activates the corresponding act', () => {
  STEP_T.forEach((t, idx) => {
    assert.equal(sceneAt(t).active, idx);
  });
});

test('act 0 opens wide Mac window with listening log before iPhone enters', () => {
  const s0 = sceneAt(1000);
  assert.equal(s0.active, 0);
  assert.ok(s0.mac.qrProgress > 0 && s0.mac.qrProgress < 1);
  assert.equal(s0.mac.connected, false);
  assert.equal(s0.mac.logCount, 1);
  assert.equal(s0.phone.enter, 0);
});

test('act 1 pushes camera in and opens iPhone scanner viewfinder', () => {
  const s1 = sceneAt(4400);
  assert.equal(s1.active, 1);
  assert.ok(s1.camera.scale > 1.05);
  assert.equal(s1.phone.enter, 1);
  assert.equal(s1.phone.mode, 'scanner');
  assert.ok(s1.phone.scanLine > 0 && s1.phone.scanLine < 1);
});

test('act 2 pairs devices, appends handshake logs, and switches iPhone to Home', () => {
  const s2 = sceneAt(7000);
  assert.equal(s2.active, 2);
  assert.equal(s2.mac.connected, true);
  assert.equal(s2.mac.logCount, 4);
  assert.equal(s2.phone.mode, 'home');
  assert.equal(s2.bridge.active, true);
});

test('act 3 zooms to iPhone dictation and sends LAN pulse', () => {
  const mid = sceneAt(10200);
  assert.equal(mid.active, 3);
  assert.ok(mid.camera.x < -10);
  assert.equal(mid.phone.listening, true);
  assert.ok(mid.phone.dictateProgress > 0.2 && mid.phone.dictateProgress < 1);

  const sending = sceneAt(11900);
  assert.equal(sending.phone.sent, true);
  assert.ok(sending.bridge.pulse > 0 && sending.bridge.pulse < 1);
});

test('act 4 pans to Mac Notes paste and appends paste log line', () => {
  const end = sceneAt(STILL_T);
  assert.equal(end.active, 4);
  assert.ok(end.camera.x > 5);
  assert.equal(end.notes.visible, 1);
  assert.equal(end.notes.pasted, true);
  assert.equal(end.mac.logCount, 5);
  assert.equal(end.notes.highlight, 0);
});
