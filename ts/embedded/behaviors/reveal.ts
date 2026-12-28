  behaviors.reveal = function (scope) {
    // A bare onscroll attribute is the native inline event handler, so the
    // onscroll alias is only read as data-onscroll or with a prefix.
    var selector = '[animate\\:onscroll], [animate\\:reveal], [animate\\:repeat], [data-' + P + 'reveal], [' + P + 'reveal], [data-' + P + 'onscroll]' + (P ? ', [' + P + 'onscroll]' : '');
    var items = qsa(scope, selector);
    if (!items.length) return;
    if (root.document && root.document.documentElement) {
      root.document.documentElement.classList.add(P + 'reveal-ready');
    }
    var reduced = root.matchMedia && root.matchMedia('(prefers-reduced-motion: reduce)').matches;
    function readAttr(el, name) {
      return el.getAttribute('animate:onscroll.' + name) ||
        el.getAttribute('animate:reveal.' + name) ||
        el.getAttribute('animate:' + name) ||
        el.getAttribute('data-' + P + name) ||
        el.getAttribute(P + name) || '';
    }
    function parsePositiveMs(raw, fallback) {
      if (raw === '' || raw === null || raw === undefined) return fallback;
      var n = Number(raw);
      return (!isNaN(n) && n >= 0) ? n : fallback;
    }
    function parseRepeat(el) {
      var names = ['animate:repeat', 'data-' + P + 'repeat', P + 'repeat'];
      for (var i = 0; i < names.length; i++) {
        if (!el.hasAttribute(names[i])) continue;
        var raw = String(el.getAttribute(names[i]) || '').trim().toLowerCase();
        if (raw === 'false' || raw === '0' || raw === 'none') return 0;
        if (raw === '' || raw === 'true' || raw === 'infinite' || raw === 'loop' || raw === 'always') return Infinity;
        var n = Number(raw);
        return (!isNaN(n) && n > 0) ? Math.floor(n) : 0;
      }
      return 0;
    }
    function dispatch(el, name) {
      if (typeof root.CustomEvent === 'function') {
        el.dispatchEvent(new root.CustomEvent(name, { bubbles: false, detail: { el: el } }));
      }
    }
    function showEl(el) {
      var delay = parsePositiveMs(readAttr(el, 'delay'), 0);
      var duration = parsePositiveMs(readAttr(el, 'duration'), 0);
      if (delay > 0 && !reduced) el.style.transitionDelay = delay + 'ms';
      if (duration > 0 && !reduced) el.style.transitionDuration = duration + 'ms';
      el.classList.remove(P + 'reveal-out');
      el.classList.add(P + 'reveal-in');
      el.setAttribute('data-state', 'entered');
      dispatch(el, 'enter');
    }
    function hideEl(el) {
      el.style.transitionDelay = '0ms';
      el.classList.remove(P + 'reveal-in');
      el.classList.add(P + 'reveal-out');
      el.setAttribute('data-state', 'left');
      dispatch(el, 'leave');
    }
    function startRepeat(el, limit) {
      if (reduced || limit <= 1 || el.__krwRepeatTimer) return;
      var delay = parsePositiveMs(readAttr(el, 'delay'), 0);
      var duration = parsePositiveMs(readAttr(el, 'duration'), 550) || 550;
      var rawPause = el.getAttribute('animate:repeat.delay') ||
        el.getAttribute('animate:repeat.interval') ||
        readAttr(el, 'repeat.delay') ||
        readAttr(el, 'interval') || '';
      var pause = parsePositiveMs(rawPause, delay > 0 ? delay : 1200);
      var resetMs = Math.min(Math.max(duration, 280), 650);
      var count = 1;
      function scheduleNext(waitMs) {
        el.__krwRepeatTimer = root.setTimeout(function () {
          if (!el.isConnected) {
            el.__krwRepeatTimer = null;
            return;
          }
          if (count >= limit) {
            el.__krwRepeatTimer = null;
            return;
          }
          el.style.transitionDuration = resetMs + 'ms';
          hideEl(el);
          el.__krwRepeatTimer = root.setTimeout(function () {
            if (!el.isConnected) {
              el.__krwRepeatTimer = null;
              return;
            }
            el.style.transitionDelay = '0ms';
            el.style.transitionDuration = duration + 'ms';
            void el.offsetWidth;
            el.classList.remove(P + 'reveal-out');
            el.classList.add(P + 'reveal-in');
            el.setAttribute('data-state', 'entered');
            dispatch(el, 'enter');
            count += 1;
            if (count < limit) {
              scheduleNext(duration + pause);
            } else {
              el.__krwRepeatTimer = null;
            }
          }, resetMs);
        }, waitMs);
      }
      scheduleNext(delay + duration + pause);
    }
    function activateEl(el) {
      showEl(el);
      var repeatLimit = parseRepeat(el);
      if (repeatLimit > 1) startRepeat(el, repeatLimit);
    }
    if (reduced || !('IntersectionObserver' in root)) {
      items.forEach(showEl);
      return;
    }
    function getObserver(threshold) {
      root.__krwRevealObsMap = root.__krwRevealObsMap || {};
      var key = String(threshold);
      if (!root.__krwRevealObsMap[key]) {
        root.__krwRevealObsMap[key] = new root.IntersectionObserver(function (entries) {
          entries.forEach(function (entry) {
            var el = entry.target;
            var once = (readAttr(el, 'once') || 'true') !== 'false';
            if (entry.isIntersecting) {
              activateEl(el);
              if (once) root.__krwRevealObsMap[key].unobserve(el);
            } else if (!once && el.getAttribute('data-state') === 'entered') {
              if (el.__krwRepeatTimer) {
                root.clearTimeout(el.__krwRepeatTimer);
                el.__krwRepeatTimer = null;
              }
              hideEl(el);
            }
          });
        }, { threshold: threshold, rootMargin: '0px 0px -32px 0px' });
      }
      return root.__krwRevealObsMap[key];
    }
    items.forEach(function (el) {
      if (bound(el, 'reveal')) return;
      var rawThreshold = readAttr(el, 'threshold');
      var threshold = rawThreshold !== '' ? Number(rawThreshold) : 0.08;
      if (isNaN(threshold) || threshold < 0 || threshold > 1) threshold = 0.08;
      var repeatLimit = parseRepeat(el);
      var once = repeatLimit > 1 ? false : (readAttr(el, 'once') || 'true') !== 'false';
      var rect = el.getBoundingClientRect();
      if (rect.top < (root.innerHeight || 800) * 0.96 && rect.bottom > 0) {
        activateEl(el);
        if (!once && repeatLimit === 0) getObserver(threshold).observe(el);
      } else {
        getObserver(threshold).observe(el);
      }
    });
  };
