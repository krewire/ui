package js

import (
	"fmt"
	"sort"
	"strings"
)

// Option configures a KrewireJS Compiler.
type Option func(*Compiler)

// WithPrefix sets the scoped attribute and storage prefix (e.g. "kui-" or "acme-").
// Defaults to DefaultPrefix ("kui-").
func WithPrefix(prefix string) Option {
	return func(c *Compiler) {
		if prefix != "" {
			c.prefix = prefix
		}
	}
}

// WithAllBehaviors includes every KrewireJS interactive behavior regardless of
// scan results.
func WithAllBehaviors(all bool) Option {
	return func(c *Compiler) {
		c.includeAll = all
	}
}

// Compiler generates scoped, tree-shaken vanilla JavaScript runtimes.
type Compiler struct {
	prefix     string
	includeAll bool
}

// NewCompiler constructs a KrewireJS compiler with optional configuration.
func NewCompiler(opts ...Option) *Compiler {
	c := &Compiler{prefix: DefaultPrefix}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

type behaviorSpec struct {
	name     string
	triggers []string
	body     string
}

var behaviorRegistry = []behaviorSpec{
	{
		name:     "toggle",
		triggers: []string{"toggle", "target", "navbar", "hamburger"},
		body: `  function toggleTarget(trigger) {
    var sel = trigger.getAttribute('data-' + P + 'toggle');
    if (!sel) return;
    var targets = sel.charAt(0) === '#' || sel.charAt(0) === '.'
      ? root.document.querySelectorAll(sel)
      : [root.document.getElementById(sel)].filter(Boolean);
    targets.forEach(function (el) {
      var isHidden = el.classList.contains(P + 'hidden') || el.classList.contains('hidden') || el.getAttribute('data-state') === 'closed';
      if (isHidden) {
        el.classList.remove(P + 'hidden', 'hidden');
        el.setAttribute('data-state', 'open');
        trigger.setAttribute('aria-expanded', 'true');
      } else {
        el.classList.add(P + 'hidden');
        el.setAttribute('data-state', 'closed');
        trigger.setAttribute('aria-expanded', 'false');
      }
    });
  }
  behaviors.toggle = function (scope) {
    qsa(scope, '[data-' + P + 'toggle]').forEach(function (btn) {
      if (bound(btn, 'toggle')) return;
      btn.addEventListener('click', function () { toggleTarget(btn); });
    });
  };
  api.toggle = function (elOrSel) {
    var el = typeof elOrSel === 'string' ? root.document.querySelector(elOrSel) : elOrSel;
    if (el) toggleTarget(el);
  };`,
	},
	{
		name:     "dismiss",
		triggers: []string{"dismiss", "alert", "toast"},
		body: `  behaviors.dismiss = function (scope) {
    qsa(scope, '[data-' + P + 'dismiss]').forEach(function (btn) {
      if (bound(btn, 'dismiss')) return;
      btn.addEventListener('click', function () {
        var sel = btn.getAttribute('data-' + P + 'dismiss');
        var target = sel && sel !== 'true'
          ? (root.document.querySelector(sel) || btn.closest(sel))
          : btn.closest('.alert, .toast, [data-' + P + 'alert], [data-' + P + 'toast]');
        if (target) {
          target.setAttribute('data-state', 'closed');
          target.classList.add(P + 'hidden');
        }
      });
    });
  };`,
	},
	{
		name:     "copy",
		triggers: []string{"copy", "terminal", "code-window"},
		body: `  function copyText(text, btn) {
    var done = function () {
      if (!btn) return;
      var orig = btn.getAttribute('data-' + P + 'copy-label') || btn.textContent;
      btn.setAttribute('data-' + P + 'copy-label', orig);
      btn.setAttribute('data-copied', 'true');
      btn.textContent = btn.getAttribute('data-' + P + 'copied-text') || 'Copied';
      root.setTimeout(function () {
        btn.removeAttribute('data-copied');
        btn.textContent = orig;
      }, 1600);
    };
    if (root.navigator && root.navigator.clipboard && root.navigator.clipboard.writeText) {
      root.navigator.clipboard.writeText(text).then(done).catch(function () {});
    } else {
      var ta = root.document.createElement('textarea');
      ta.value = text;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      root.document.body.appendChild(ta);
      ta.select();
      try { root.document.execCommand('copy'); done(); } catch (e) {}
      root.document.body.removeChild(ta);
    }
  }
  behaviors.copy = function (scope) {
    qsa(scope, '[data-' + P + 'copy]').forEach(function (btn) {
      if (bound(btn, 'copy')) return;
      btn.addEventListener('click', function () {
        var val = btn.getAttribute('data-' + P + 'copy');
        var target = val && (val.charAt(0) === '#' || val.charAt(0) === '.') ? root.document.querySelector(val) : null;
        copyText(target ? target.textContent.trim() : val, btn);
      });
    });
  };
  api.copy = function (text) { copyText(text, null); };`,
	},
	{
		name:     "tabs",
		triggers: []string{"tabs", "tab"},
		body: `  behaviors.tabs = function (scope) {
    qsa(scope, '[data-' + P + 'tabs]').forEach(function (group) {
      if (bound(group, 'tabs')) return;
      var tabs = qsa(group, '[data-' + P + 'tab]');
      function activate(tab) {
        var targetId = tab.getAttribute('data-' + P + 'tab');
        tabs.forEach(function (t) {
          var active = t === tab;
          t.setAttribute('aria-selected', active ? 'true' : 'false');
          t.setAttribute('data-state', active ? 'active' : 'inactive');
          var pid = t.getAttribute('data-' + P + 'tab');
          var panel = pid ? root.document.getElementById(pid) : null;
          if (panel) {
            panel.hidden = !active;
            panel.setAttribute('data-state', active ? 'open' : 'closed');
          }
        });
        if (targetId) {
          var el = root.document.getElementById(targetId);
          if (el) el.hidden = false;
        }
      }
      tabs.forEach(function (t, idx) {
        t.addEventListener('click', function () { activate(t); });
        t.addEventListener('keydown', function (e) {
          if (e.key === 'ArrowRight') { e.preventDefault(); var n = tabs[(idx + 1) % tabs.length]; n.focus(); activate(n); }
          if (e.key === 'ArrowLeft') { e.preventDefault(); var p = tabs[(idx - 1 + tabs.length) % tabs.length]; p.focus(); activate(p); }
        });
      });
    });
  };`,
	},
	{
		name:     "modal",
		triggers: []string{"modal", "modal-open", "modal-close"},
		body: `  function setModal(id, open) {
    var el = typeof id === 'string' ? root.document.getElementById(id) : id;
    if (!el) return;
    el.setAttribute('data-state', open ? 'open' : 'closed');
    el.setAttribute('aria-hidden', open ? 'false' : 'true');
    if (open) el.classList.remove(P + 'hidden', 'hidden');
    else el.classList.add(P + 'hidden');
  }
  behaviors.modal = function (scope) {
    qsa(scope, '[data-' + P + 'modal-open]').forEach(function (btn) {
      if (bound(btn, 'modal-open')) return;
      btn.addEventListener('click', function () { setModal(btn.getAttribute('data-' + P + 'modal-open'), true); });
    });
    qsa(scope, '[data-' + P + 'modal-close]').forEach(function (btn) {
      if (bound(btn, 'modal-close')) return;
      btn.addEventListener('click', function () {
        var id = btn.getAttribute('data-' + P + 'modal-close');
        setModal(id && id !== 'true' ? id : btn.closest('[data-' + P + 'modal], .modal'), false);
      });
    });
    qsa(scope, '[data-' + P + 'modal]').forEach(function (m) {
      if (bound(m, 'modal')) return;
      m.addEventListener('click', function (e) { if (e.target === m) setModal(m, false); });
    });
    if (!root.__kuiEscModal) {
      root.__kuiEscModal = true;
      root.document.addEventListener('keydown', function (e) {
        if (e.key === 'Escape') {
          qsa(root.document, '[data-' + P + 'modal][data-state="open"]').forEach(function (m) { setModal(m, false); });
        }
      });
    }
  };
  api.openModal = function (id) { setModal(id, true); };
  api.closeModal = function (id) { setModal(id, false); };`,
	},
	{
		name:     "drawer",
		triggers: []string{"drawer", "drawer-open", "drawer-close"},
		body: `  function setDrawer(el, open) {
    if (typeof el === 'string') el = root.document.getElementById(el);
    if (!el) return;
    el.setAttribute('data-state', open ? 'open' : 'closed');
    el.classList.toggle('open', open);
  }
  behaviors.drawer = function (scope) {
    qsa(scope, '[data-' + P + 'drawer-open]').forEach(function (btn) {
      if (bound(btn, 'drawer-open')) return;
      btn.addEventListener('click', function () { setDrawer(btn.getAttribute('data-' + P + 'drawer-open'), true); });
    });
    qsa(scope, '[data-' + P + 'drawer-close]').forEach(function (btn) {
      if (bound(btn, 'drawer-close')) return;
      btn.addEventListener('click', function () {
        var id = btn.getAttribute('data-' + P + 'drawer-close');
        setDrawer(id && id !== 'true' ? id : btn.closest('[data-' + P + 'drawer], .drawer'), false);
      });
    });
  };`,
	},
	{
		name:     "dropdown",
		triggers: []string{"dropdown", "dropdown-trigger", "dropdown-menu"},
		body: `  behaviors.dropdown = function (scope) {
    qsa(scope, '[data-' + P + 'dropdown]').forEach(function (dd) {
      if (bound(dd, 'dropdown')) return;
      var trigger = dd.querySelector('[data-' + P + 'dropdown-trigger]');
      var menu = dd.querySelector('[data-' + P + 'dropdown-menu]');
      if (!trigger || !menu) return;
      trigger.addEventListener('click', function (e) {
        e.stopPropagation();
        var open = menu.getAttribute('data-state') !== 'open';
        menu.setAttribute('data-state', open ? 'open' : 'closed');
        menu.classList.toggle(P + 'hidden', !open);
        trigger.setAttribute('aria-expanded', open ? 'true' : 'false');
      });
    });
    if (!root.__kuiDropdownDoc) {
      root.__kuiDropdownDoc = true;
      root.document.addEventListener('click', function () {
        qsa(root.document, '[data-' + P + 'dropdown-menu][data-state="open"]').forEach(function (m) {
          m.setAttribute('data-state', 'closed');
          m.classList.add(P + 'hidden');
        });
      });
    }
  };`,
	},
	{
		name:     "collapse",
		triggers: []string{"collapse", "accordion"},
		body: `  behaviors.collapse = function (scope) {
    qsa(scope, '[data-' + P + 'collapse]').forEach(function (btn) {
      if (bound(btn, 'collapse')) return;
      btn.addEventListener('click', function () {
        var target = root.document.querySelector(btn.getAttribute('data-' + P + 'collapse'));
        if (!target) return;
        var open = target.getAttribute('data-state') !== 'open';
        target.setAttribute('data-state', open ? 'open' : 'closed');
        target.classList.toggle(P + 'hidden', !open);
        btn.setAttribute('aria-expanded', open ? 'true' : 'false');
      });
    });
  };`,
	},
	{
		name:     "theme",
		triggers: []string{"theme-toggle", "theme-switch"},
		body: `  function setTheme(mode) {
    var html = root.document.documentElement;
    var dark = mode === 'dark';
    html.setAttribute('data-theme', dark ? 'dark' : 'light');
    html.classList.toggle('dark', dark);
    try { root.localStorage.setItem(P + 'theme', dark ? 'dark' : 'light'); } catch (e) {}
  }
  behaviors.theme = function (scope) {
    qsa(scope, '[data-' + P + 'theme-toggle]').forEach(function (btn) {
      if (bound(btn, 'theme')) return;
      btn.addEventListener('click', function () {
        var isDark = root.document.documentElement.classList.contains('dark') || root.document.documentElement.getAttribute('data-theme') === 'dark';
        setTheme(isDark ? 'light' : 'dark');
      });
    });
  };
  api.setTheme = setTheme;`,
	},
}

// GenerateJS compiles a scoped, tree-shaken vanilla JS runtime for the given
// tokens (e.g. "kui-toggle", "toggle", "modal", etc.).
func (c *Compiler) GenerateJS(usedTokens []string) string {
	used := make(map[string]bool, len(usedTokens))
	for _, tok := range usedTokens {
		norm := strings.TrimPrefix(tok, c.prefix)
		used[tok] = true
		used[norm] = true
	}

	var active []behaviorSpec
	for _, spec := range behaviorRegistry {
		if c.includeAll {
			active = append(active, spec)
			continue
		}
		matched := false
		for _, trig := range spec.triggers {
			if used[trig] || used[c.prefix+trig] {
				matched = true
				break
			}
		}
		if matched {
			active = append(active, spec)
		}
	}

	var sb strings.Builder
	sb.WriteString("/* KrewireJS Scoped Runtime (zero-dependency, framework-agnostic) */\n")
	sb.WriteString("(function (root) {\n")
	sb.WriteString("  'use strict';\n")
	sb.WriteString(fmt.Sprintf("  var P = %q;\n", c.prefix))
	sb.WriteString("  var behaviors = {};\n")
	sb.WriteString("  var api = { prefix: P, version: '1.0.0' };\n")
	sb.WriteString("  function qsa(scope, sel) { return Array.prototype.slice.call((scope || root.document).querySelectorAll(sel)); }\n")
	sb.WriteString("  function bound(el, key) {\n")
	sb.WriteString("    var attr = 'data-' + P + 'bound-' + key;\n")
	sb.WriteString("    if (el.hasAttribute(attr)) return true;\n")
	sb.WriteString("    el.setAttribute(attr, '1');\n")
	sb.WriteString("    return false;\n")
	sb.WriteString("  }\n\n")

	for _, spec := range active {
		sb.WriteString(fmt.Sprintf("  /* --- %s --- */\n", spec.name))
		sb.WriteString(spec.body)
		sb.WriteString("\n\n")
	}

	// Deterministic init
	names := make([]string, len(active))
	for i, s := range active {
		names[i] = s.name
	}
	sort.Strings(names)
	sb.WriteString("  api.init = function (scope) {\n")
	for _, name := range names {
		sb.WriteString(fmt.Sprintf("    if (behaviors[%q]) behaviors[%q](scope);\n", name, name))
	}
	sb.WriteString("  };\n\n")
	sb.WriteString("  root.KrewireUI = Object.assign(root.KrewireUI || {}, api);\n")
	if c.prefix == DefaultPrefix {
		sb.WriteString("  root.kui = root.KrewireUI;\n")
	}
	sb.WriteString("  if (root.document.readyState === 'loading') {\n")
	sb.WriteString("    root.document.addEventListener('DOMContentLoaded', function () { api.init(root.document); });\n")
	sb.WriteString("  } else {\n")
	sb.WriteString("    api.init(root.document);\n")
	sb.WriteString("  }\n")
	sb.WriteString("})(typeof window !== 'undefined' ? window : globalThis);\n")

	return sb.String()
}

// CompileSource scans src and compiles a tree-shaken KrewireJS runtime.
func (c *Compiler) CompileSource(src string) string {
	return c.GenerateJS(ScanSource(src))
}

// CompileDir scans root and compiles a tree-shaken KrewireJS runtime.
func (c *Compiler) CompileDir(root string) (string, error) {
	tokens, err := ScanDir(root)
	if err != nil {
		return "", err
	}
	return c.GenerateJS(tokens), nil
}
