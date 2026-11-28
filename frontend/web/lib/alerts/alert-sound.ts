// Alert chime with the Web Audio API. Browsers allow sound only after a user interaction,
// so the audio context resumes on the first click or key press.
export function createAlertSound() {
  let ctx: AudioContext | null = null;

  const unlock = () => {
    if (typeof AudioContext === 'undefined') return;
    ctx ??= new AudioContext();
    if (ctx.state === 'suspended') void ctx.resume();
  };

  const play = (critical: boolean) => {
    unlock();
    if (!ctx || ctx.state !== 'running') return;
    const repeats = critical ? 3 : 1;
    for (let r = 0; r < repeats; r++) {
      [880, 1320].forEach((freq, i) => tone(ctx!, freq, ctx!.currentTime + r * 0.5 + i * 0.16));
    }
  };

  return { unlock, play };
}

function tone(ctx: AudioContext, freq: number, at: number) {
  const osc = ctx.createOscillator();
  const gain = ctx.createGain();
  osc.type = 'sine';
  osc.frequency.value = freq;
  gain.gain.setValueAtTime(0, at);
  gain.gain.linearRampToValueAtTime(0.25, at + 0.02);
  gain.gain.exponentialRampToValueAtTime(0.001, at + 0.3);
  osc.connect(gain).connect(ctx.destination);
  osc.start(at);
  osc.stop(at + 0.32);
}
