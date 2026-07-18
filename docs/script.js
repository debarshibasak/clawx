(function () {
  'use strict';

  // Reveal-on-scroll for the deeper sections (hero is animated via CSS).
  if ('IntersectionObserver' in window) {
    const targets = document.querySelectorAll(
      '.section-head, .pipeline__step, .manuscript, .provider, .providers__note, .cli-table-wrap, .start__step, .start__envs'
    );
    targets.forEach((el) => el.classList.add('is-reveal'));

    const io = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry, i) => {
          if (entry.isIntersecting) {
            // Stagger siblings within the same parent slightly.
            const idx = Array.from(entry.target.parentElement?.children || []).indexOf(entry.target);
            const delay = Math.min(Math.max(idx, 0), 4) * 70;
            setTimeout(() => entry.target.classList.add('is-visible'), delay);
            io.unobserve(entry.target);
          }
        });
      },
      { threshold: 0.12, rootMargin: '0px 0px -8% 0px' }
    );

    targets.forEach((el) => io.observe(el));
  }
})();
