/* global document, window, location, history */

const deck = document.getElementById('deck');
const slides = [...deck.querySelectorAll('.slide')];
const overview = document.getElementById('overview');
const notes = document.getElementById('notes');
const counter = document.getElementById('counter');
const progress = document.getElementById('progress');

let current = 0;

function closeOverview() {
  // A hidden but still focused entry would be activated by Space.
  if (overview.contains(document.activeElement)) document.activeElement.blur();
  overview.hidden = true;
}

function show(index) {
  current = Math.min(Math.max(index, 0), slides.length - 1);
  slides.forEach((slide, i) => slide.classList.toggle('active', i === current));
  counter.textContent = `${current + 1} / ${slides.length}`;
  progress.style.width = `${((current + 1) / slides.length) * 100}%`;
  notes.textContent =
    slides[current].querySelector('.notes')?.textContent.trim() ?? '';
  closeOverview();
  history.replaceState(null, '', `#${current + 1}`);
}

function showFromHash() {
  show((Number.parseInt(location.hash.slice(1), 10) || 1) - 1);
}

function fit() {
  const scale = Math.min(window.innerWidth / 1280, window.innerHeight / 720);
  deck.style.transform = `translate(-50%, -50%) scale(${scale})`;
}

function toggleOverview() {
  if (!overview.hidden) {
    closeOverview();
    return;
  }
  overview.hidden = false;
  [...overview.children].forEach((button, i) => {
    button.setAttribute('aria-current', String(i === current));
  });
  overview.children[current].focus();
}

function toggleFullscreen() {
  if (document.fullscreenElement) document.exitFullscreen();
  else document.documentElement.requestFullscreen();
}

slides.forEach((slide, i) => {
  const button = document.createElement('button');
  button.type = 'button';
  button.textContent = `${i + 1}. ${slide.dataset.title}`;
  button.addEventListener('click', () => show(i));
  overview.append(button);
});

const actions = {
  ArrowRight: () => show(current + 1),
  PageDown: () => show(current + 1),
  ' ': () => show(current + 1),
  ArrowLeft: () => show(current - 1),
  PageUp: () => show(current - 1),
  Home: () => show(0),
  End: () => show(slides.length - 1),
  o: toggleOverview,
  n: () => (notes.hidden = !notes.hidden),
  f: toggleFullscreen,
  Escape: closeOverview,
};

document.addEventListener('keydown', (event) => {
  if (event.altKey || event.ctrlKey || event.metaKey) return;
  // Space must keep activating the focused button, link or question.
  if (event.key === ' ' && event.target.closest('button, a, summary')) return;
  const action =
    actions[event.key.length === 1 ? event.key.toLowerCase() : event.key];
  if (!action) return;
  event.preventDefault();
  action();
});

// Keeps arrow and space keys working after a mouse click on the controls.
document.getElementById('controls').addEventListener('click', (event) => {
  event.target.blur();
});
document.getElementById('prev').addEventListener('click', () => {
  show(current - 1);
});
document.getElementById('next').addEventListener('click', () => {
  show(current + 1);
});
counter.addEventListener('click', toggleOverview);
window.addEventListener('resize', fit);
window.addEventListener('hashchange', showFromHash);

fit();
showFromHash();
