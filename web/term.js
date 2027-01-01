// A small canvas "terminal". The Go side (screen_web.go) hands over a grid of
// cells and this paints them; keys, clicks and resizes go back the other way.
(() => {
  'use strict';
  const canvas = document.getElementById('screen');
  const status = document.getElementById('status');
  const ctx = canvas.getContext('2d', { alpha: false });
  const half = document.createElement('canvas'); // one pixel per half cell
  const hctx = half.getContext('2d', { alpha: false });
  const [minCols, minRows, maxCols, maxRows] = canvas.dataset.grid.split(' ').map(Number);
  const READABLE = 7; // smallest comfortable cell width in CSS pixels
  const NORMAL = 9; // cell width at a fixed size, like an ordinary terminal
  const picker = document.getElementById('sizes');
  const touch = matchMedia('(pointer: coarse)').matches;
  let cellW = 8, cols = 0, rows = 0, image = null, pixels = null;

  // chosen returns the picked [cols, rows], or null to fill the window. Touch
  // screens have no picker and always fill.
  function chosen() {
    if (!picker || touch) return null;
    const on = picker.querySelector('[aria-pressed=true]');
    return on.dataset.size === 'max' ? null : on.dataset.size.split('x').map(Number);
  }

  // measure sizes the grid and its cells. A fixed size keeps its grid and only
  // shrinks if the window is too small for it. Otherwise fill the space without
  // passing the largest grid the game draws.
  function measure() {
    const box = canvas.parentElement.getBoundingClientRect();
    const dpr = window.devicePixelRatio || 1;
    const fixed = chosen();
    const fit = (c, r) => Math.min(box.width / c, box.height / 2 / r);
    if (fixed) {
      [cols, rows] = fixed;
      cellW = Math.max(3, Math.floor(Math.min(NORMAL, fit(cols, rows)) * dpr));
    } else {
      const w = Math.max(box.width / maxCols, box.height / 2 / maxRows, READABLE);
      cellW = Math.max(3, Math.floor(Math.min(w, fit(minCols, minRows)) * dpr));
      cols = Math.min(maxCols, Math.floor(box.width * dpr / cellW));
      rows = Math.min(maxRows, Math.floor(box.height * dpr / cellW / 2));
    }
    canvas.width = cols * cellW;
    canvas.height = rows * cellW * 2;
    canvas.style.width = canvas.width / dpr + 'px';
    canvas.style.height = canvas.height / dpr + 'px';
    half.width = cols;
    half.height = rows * 2;
    image = hctx.createImageData(cols, rows * 2);
    pixels = new Uint32Array(image.data.buffer);
    return [cols, rows];
  }

  const HALF = 0x2580, DOT = 0x25cf, BAR = 0x258c;
  const abgr = (c) => 0xff000000 | (c & 0xff) << 16 | (c & 0xff00) | (c >> 16 & 0xff);
  const css = (c) => '#' + (c & 0xffffff).toString(16).padStart(6, '0');

  function paint(w, h, bytes) {
    if (w !== cols || h !== rows) return; // a frame from before a resize
    const cell = new Uint32Array(bytes.buffer);
    for (let y = 0, i = 0; y < h; y++) {
      for (let x = 0; x < w; x++, i += 3) {
        const bg = abgr(cell[i + 2]);
        pixels[2 * y * w + x] = cell[i] === HALF ? abgr(cell[i + 1]) : bg;
        pixels[(2 * y + 1) * w + x] = bg;
      }
    }
    hctx.putImageData(image, 0, 0);
    ctx.imageSmoothingEnabled = false;
    ctx.drawImage(half, 0, 0, canvas.width, canvas.height);

    const cellH = cellW * 2;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    let font = '';
    for (let y = 0, i = 0; y < h; y++) {
      for (let x = 0; x < w; x++, i += 3) {
        const r = cell[i];
        if (r === HALF || r === 32 || r === 0) continue;
        const cx = (x + 0.5) * cellW, cy = (y + 0.5) * cellH;
        ctx.fillStyle = css(cell[i + 1]);
        if (r === DOT) {
          ctx.beginPath();
          ctx.arc(cx, cy, cellW * 0.42, 0, 7);
          ctx.fill();
          continue;
        }
        if (r === BAR) { // the meters
          ctx.fillRect(x * cellW, y * cellH + cellH * 0.12, Math.ceil(cellW / 2), cellH * 0.76);
          continue;
        }
        const f = `${cell[i + 1] >> 24 & 1 ? 'bold ' : ''}${cellW / 0.602}px ui-monospace, "SF Mono", Menlo, Consolas, "DejaVu Sans Mono", monospace`;
        if (f !== font) ctx.font = font = f;
        // U+FE0E asks for a plain glyph where phones would draw an emoji.
        ctx.fillText(String.fromCodePoint(r) + (r >= 0x2190 ? '\ufe0e' : ''), cx, cy);
      }
    }
  }

  // resting is called when a run ends or starts.
  const resting = (on) => {
    document.body.classList.toggle('resting', on);
    if (on && document.pointerLockElement) document.exitPointerLock();
    placeHint();
  };
  const isResting = () => document.body.classList.contains('resting');
  document.body.classList.add('resting');
  // ?deck=5 starts there.
  const deck = Number(new URLSearchParams(location.search).get('deck')) || 4;
  window.term = { size: measure, paint, touch, resting, deck };

  // ---- phone controls: which side they are on, and the picture of the stick
  const stick = document.getElementById('stick'), swap = document.getElementById('swap');
  const knob = stick && stick.querySelector('.knob');
  const drawStick = (x, y, dx, dy) => {
    const far = Math.max(1, Math.hypot(dx, dy) / 50); // the knob stays in its ring
    stick.style.transform = `translate(${x}px, ${y}px)`;
    knob.style.transform = `translate(${dx / far}px, ${dy / far}px)`;
  };
  // Untouched, the stick waits where the free thumb is likely to land. It never
  // disappears: that looks as if it had stopped working.
  function placeHint() {
    if (!stick || stick.classList.contains('on')) return;
    const left = document.body.classList.contains('swap');
    // The page's own size: the window's shrinks when Safari zooms in.
    const { offsetWidth: w, offsetHeight: h } = document.body;
    drawStick(left ? 90 : w - 90, h - 130, 0, 0);
  }
  if (swap) {
    try { document.body.classList.toggle('swap', localStorage.getItem('side') === 'right'); } catch { /* storage is off */ }
    swap.addEventListener('click', () => {
      const right = document.body.classList.toggle('swap');
      placeHint();
      swap.blur();
      try { localStorage.setItem('side', right ? 'right' : 'left'); } catch { /* storage is off */ }
    });
  }

  // ---- input
  const live = () => window.game;
  const onKey = (down) => (e) => {
    if (!live() || e.metaKey && down || e.altKey && down) return; // leave browser shortcuts alone
    if (down && e.repeat && canvas.dataset.repeat === undefined) { e.preventDefault(); return; }
    if (e.target.closest && e.target.closest('a, button') && (e.key === 'Enter' || e.key === 'Tab')) return;
    if (game.key(e.key, down, e.ctrlKey)) e.preventDefault();
  };
  addEventListener('keydown', onKey(true));
  addEventListener('keyup', onKey(false));
  addEventListener('blur', () => live() && game.blur());
  document.addEventListener('visibilitychange', () => document.hidden && live() && game.blur());

  // The mouse is there for those who want it. A click on the picture hands it to
  // the game; Esc, which the browser keeps for itself, takes it back and pauses.
  if (!touch) {
    const press = (name) => { game.key(name, true, false); game.key(name, false, false); };
    const locked = () => document.pointerLockElement === canvas;
    const BUTTONS = { 0: ' ', 2: 'g' };
    canvas.addEventListener('mousedown', (e) => {
      if (!live()) return;
      e.preventDefault();
      if (locked()) {
        if (BUTTONS[e.button]) game.key(BUTTONS[e.button], true, false);
        return;
      }
      if (e.button !== 0) return;
      if (isResting()) press('Tap');
      // Browsers refuse for a moment after Esc; the next click will do.
      try { canvas.requestPointerLock()?.catch?.(() => {}); } catch { /* not supported */ }
    });
    addEventListener('mouseup', (e) => { if (live() && locked() && BUTTONS[e.button]) game.key(BUTTONS[e.button], false, false); });
    addEventListener('mousemove', (e) => { if (live() && locked() && e.movementX) game.look(e.movementX); });
    canvas.addEventListener('contextmenu', (e) => e.preventDefault());
    document.addEventListener('pointerlockchange', () => {
      if (!live() || locked()) return;
      game.blur();
      if (!isResting()) press('p');
    });
  }

  // Touch, anywhere on the picture. Everything happens while the finger moves,
  // not when it lifts.
  // A joystick centred where the thumb lands: up and down walks, sideways turns,
  // and pushing further is faster. A quick tap opens, reads or starts things.
  if (canvas.dataset.stick !== undefined) {
    const FULL = 50, SLACK = 6, REACH = 56; // pixels: a full push, the still middle, the furthest from it
    const TAP_MS = 220, WOBBLE = 12;
    const area = document.getElementById('play');
    let s = null;
    const show = () => {
      stick.classList.toggle('on', !!s);
      if (s) drawStick(s.x, s.y, s.lastX - s.x, s.lastY - s.y);
      else placeHint();
    };
    const push = (now) => {
      const dx = s.lastX - s.x, dy = s.y - s.lastY, far = Math.hypot(dx, dy);
      if (!s.used && now - s.began < TAP_MS && far < WOBBLE) return; // may be a tap
      s.used = true;
      const k = far > SLACK ? Math.min(1, (far - SLACK) / (FULL - SLACK)) / far : 0;
      game.stick(dx * k, dy * k);
    };
    const move = (e) => {
      if (!s || e.pointerId !== s.id) return;
      s.lastX = e.clientX; s.lastY = e.clientY;
      push(e.timeStamp);
      // A thumb that slides too far tows the centre along, so turning back
      // never takes a long slide.
      const dx = s.lastX - s.x, dy = s.lastY - s.y, over = Math.max(0, 1 - REACH / Math.max(1, Math.hypot(dx, dy)));
      s.x += dx * over; s.y += dy * over;
      show();
    };
    const lift = (e) => {
      if (!s || e.pointerId !== s.id) return;
      if (s.used) game.stick(0, 0);
      else if (e.type === 'pointerup' && e.timeStamp - s.began < TAP_MS) { game.key('Tap', true, false); game.key('Tap', false, false); }
      s = null;
      show();
    };
    area.addEventListener('pointerdown', (e) => {
      if (e.pointerType === 'mouse' || s || !live()) return;
      e.preventDefault();
      s = { id: e.pointerId, x: e.clientX, y: e.clientY, lastX: e.clientX, lastY: e.clientY, began: e.timeStamp, used: false };
      show();
    });
    area.addEventListener('pointermove', move);
    area.addEventListener('pointerup', lift);
    area.addEventListener('pointercancel', lift);
  }

  const pause = document.getElementById('pause');
  // On click, not on touch: the swap button takes its place, and would get the click.
  if (pause) pause.addEventListener('click', () => { pause.blur(); if (live()) { game.key('p', true, false); game.key('p', false, false); } });

  // On-screen buttons act as held keys.
  for (const b of document.querySelectorAll('[data-key]')) {
    const send = (down) => (e) => { e.preventDefault(); b.classList.toggle('on', down); if (live()) game.key(b.dataset.key, down, false); };
    b.addEventListener('pointerdown', send(true));
    for (const t of ['pointerup', 'pointercancel']) b.addEventListener(t, send(false));
    b.addEventListener('contextmenu', (e) => e.preventDefault());
  }

  // ---- phones: no accidental zoom, and a way to fill the screen
  if (touch) {
    // Safari zooms on quick taps and on two thumbs at once, whatever the page's
    // styles say, unless the touches themselves are refused. Once zoomed they
    // are let through, so that a pinch can undo it.
    const view = window.visualViewport;
    const zoomed = () => !!view && view.scale > 1.02;
    const refuse = (e) => { if (!zoomed() && e.cancelable) e.preventDefault(); };
    const clicks = (e) => e.target.closest && e.target.closest('#swap, #pause, #full, a'); // these need their click
    document.addEventListener('touchstart', (e) => { if (!clicks(e)) refuse(e); }, { passive: false });
    document.addEventListener('touchend', (e) => { if (!clicks(e)) refuse(e); }, { passive: false });
    for (const t of ['touchmove', 'gesturestart', 'gesturechange', 'dblclick']) document.addEventListener(t, refuse, { passive: false });
    if (view) view.addEventListener('resize', () => document.documentElement.classList.toggle('zoomed', zoomed()));

    const full = document.getElementById('full');
    const installed = navigator.standalone || matchMedia('(display-mode: standalone), (display-mode: fullscreen)').matches;
    if (full && !installed) {
      const can = document.fullscreenEnabled;
      const iOS = 'standalone' in navigator;
      full.textContent = can ? 'Full screen' : 'Full screen: Share, then Add to Home Screen';
      full.hidden = !can && !iOS;
      full.addEventListener('click', () => {
        if (!can) full.hidden = true; // read it, and out of the way
        else if (document.fullscreenElement) document.exitFullscreen();
        else document.documentElement.requestFullscreen().catch(() => {});
        full.blur();
      });
    }
  }

  // ---- size picker, remembered between visits
  if (picker) {
    const pick = (size) => {
      const b = picker.querySelector(`[data-size="${size}"]`);
      if (!b) return;
      for (const o of picker.children) o.setAttribute('aria-pressed', o === b);
    };
    try { pick(localStorage.getItem('size')); } catch { /* storage is off */ }
    picker.addEventListener('click', (e) => {
      const b = e.target.closest('[data-size]');
      if (!b) return;
      pick(b.dataset.size);
      b.blur(); // so the next key goes to the game
      try { localStorage.setItem('size', b.dataset.size); } catch { /* storage is off */ }
      if (live()) game.resize(...measure());
    });
  }

  new ResizeObserver(() => {
    placeHint();
    if (live()) game.resize(...measure());
  }).observe(canvas.parentElement);

  // ---- start
  const go = new Go();
  go.argv = ['game'];
  const fail = (msg) => { status.textContent = msg; status.hidden = false; };
  WebAssembly.instantiateStreaming(fetch('game.wasm'), go.importObject)
    .then((r) => {
      status.hidden = true;
      return go.run(r.instance);
    })
    .then(() => fail('The game stopped. Reload to start it again.'))
    .catch((e) => fail('Could not start the game: ' + e.message));
})();
