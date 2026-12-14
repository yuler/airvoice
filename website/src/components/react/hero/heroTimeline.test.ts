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

test('act 0 shows Mac generating QR before iPhone enters', () => {
  const s0 = sceneAt(1000);
  assert.equal(s0.active, 0);
  assert.ok(s0.mac.qrProgress > 0 && s0.mac.qrProgress < 1);
  assert.equal(s0.mac.connected, false);
  assert.equal(s0.phone.enter, 0);
});

test('act 1 zooms camera onto QR and activates iPhone scanner', () => {
  const s1 = sceneAt(4200);
  assert.equal(s1.active, 1);
  assert.ok(s1.camera.scale > 1.25);
  assert.equal(s1.phone.enter, 1);
  assert.equal(s1.phone.mode, 'scanner');
  assert.ok(s1.phone.scanLine > 0 && s1.phone.scanLine < 1);
});

test('act 2 pairs both devices and switches iPhone to home dictation screen', () => {
  const s2 = sceneAt(6500);
  assert.equal(s2.active, 2);
  assert.equal(s2.mac.connected, true);
  assert.equal(s2.phone.mode, 'home');
  assert.equal(s2.bridge.active, true);
});

test('act 3 streams dictation and triggers send pulse', () => {
  const mid = sceneAt(9100);
  assert.equal(mid.active, 3);
  assert.equal(mid.phone.listening, true);
  assert.ok(mid.phone.dictateProgress > 0.2 && mid.phone.dictateProgress < 1);

  const sending = sceneAt(10800);
  assert.equal(sending.phone.sent, true);
  assert.ok(sending.bridge.pulse > 0 && sending.bridge.pulse < 1);
});

test('act 4 pastes text into Mac Notes and appends Activity entry', () => {
  const end = sceneAt(STILL_T);
  assert.equal(end.active, 4);
  assert.equal(end.notes.visible, 1);
  assert.equal(end.notes.pasted, true);
  assert.equal(end.mac.hasActivity, true);
  assert.equal(end.notes.highlight, 0);
});
