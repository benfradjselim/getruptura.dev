// Menu button on small screens, and one GoatCounter event per film played.
(() => {
  const header = document.querySelector('header'), button = header.querySelector('.menu-btn');
  const setOpen = open => { header.classList.toggle('open', open); button.setAttribute('aria-expanded', open) };
  button.addEventListener('click', () => setOpen(!header.classList.contains('open')));
  header.querySelectorAll('nav a').forEach(a => a.addEventListener('click', () => setOpen(false)));
  header.addEventListener('keydown', e => { if (e.key === 'Escape' && header.classList.contains('open')) { setOpen(false); button.focus() } });
  document.querySelectorAll('video[controls]').forEach(v => v.addEventListener('play', () => {
    window.goatcounter?.count?.({ path: 'play-' + v.getAttribute('src'), title: 'video play', event: true });
  }, { once: true }));
})();
