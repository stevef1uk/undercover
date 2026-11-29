(function () {
  'use strict';

  var state = { view: 'dashboard', orgs: [], stages: [] };

  function $(id) { return document.getElementById(id); }
  function money(cents) { return '$' + (Number(cents || 0) / 100).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 }); }
  function esc(s) {
    var d = document.createElement('div');
    d.textContent = s == null ? '' : String(s);
    return d.innerHTML;
  }
  function arr(v) { return Array.isArray(v) ? v : []; }
  function initialsOf(s) {
    var parts = String(s || '').trim().split(/[\s@._-]+/).filter(Boolean);
    return parts.slice(0, 2).map(function (p) { return p.charAt(0).toUpperCase(); }).join('');
  }
  function qs(p) {
    var parts = [];
    Object.keys(p).forEach(function (k) {
      if (p[k]) parts.push(encodeURIComponent(k) + '=' + encodeURIComponent(p[k]));
    });
    return parts.length ? '?' + parts.join('&') : '';
  }

  function api(method, url, body) {
    var opts = { method: method, credentials: 'same-origin', headers: {} };
    if (body !== undefined) {
      opts.headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(body);
    }
    return fetch(url, opts).then(function (r) {
      return r.text().then(function (t) {
        var data = null;
        try { data = t ? JSON.parse(t) : null; } catch (e) { data = null; }
        if (!r.ok) {
          if (r.status === 401 && url !== '/api/auth/me' && url !== '/api/auth/login') {
            expireSession();
          }
          var err = new Error((data && data.error) || ('HTTP ' + r.status));
          err.status = r.status;
          throw err;
        }
        return data;
      });
    });
  }

  function showApp(loggedIn) {
    $('login-view').classList.toggle('hidden', loggedIn);
    $('app-shell').classList.toggle('hidden', !loggedIn);
  }

  // Global 401 handler: any expired session returns the user to sign-in.
  function expireSession() {
    $('user-menu').classList.add('hidden');
    showApp(false);
  }

  function showView(name) {
    state.view = name;
    document.querySelectorAll('.view').forEach(function (v) {
      v.classList.toggle('hidden', v.id !== 'view-' + name);
      v.classList.toggle('active', v.id === 'view-' + name);
    });
    document.querySelectorAll('[id^="section-"]').forEach(function (s) {
      s.classList.toggle('active', s.id === 'section-' + name);
    });
    document.querySelectorAll('.nav-link').forEach(function (l) {
      l.classList.toggle('active', l.getAttribute('data-view') === name);
    });
    var loaders = {
      dashboard: loadDashboard,
      organizations: loadOrgs,
      contacts: loadContacts,
      deals: loadDeals,
      pipeline: loadPipeline
    };
    if (loaders[name]) return loaders[name]();
    return Promise.resolve();
  }

  // ---- Auth ----

  function enterApp(user) {
    user = user || {};
    $('user-menu-avatar').textContent = user.initials || initialsOf(user.name || user.email);
    $('user-menu-name').textContent = user.name || '';
    $('user-menu-email').textContent = user.email || '';
    showApp(true);
    return loadLookups().then(function () { showView(state.view); });
  }

  function onLogin(ev) {
    ev.preventDefault();
    var err = $('login-error');
    err.textContent = '';
    api('POST', '/api/auth/login', {
      email: $('login-email').value,
      password: $('login-password').value
    }).then(function (user) {
      $('login-password').value = '';
      return enterApp(user);
    }).catch(function (e) {
      err.textContent = e.status === 401 ? 'Invalid email or password' : (e.message || 'Sign-in failed');
    });
  }

  function onSignout() {
    api('POST', '/api/auth/logout').catch(function () {}).then(function () {
      $('user-menu').classList.add('hidden');
      showApp(false);
    });
  }

  // Theme choice is persisted in localStorage under 'theme'.
  function applyTheme(next) {
    document.documentElement.setAttribute('data-theme', next);
    $('theme-toggle').textContent = next === 'dark' ? 'Light' : 'Dark';
    try { localStorage.setItem('theme', next); } catch (e) { /* storage unavailable */ }
  }

  function toggleTheme() {
    applyTheme(document.documentElement.getAttribute('data-theme') === 'dark' ? 'light' : 'dark');
  }

  function restoreTheme() {
    var saved = null;
    try { saved = localStorage.getItem('theme'); } catch (e) { saved = null; }
    applyTheme(saved === 'dark' ? 'dark' : 'light');
  }

  // ---- Lookups ----

  function fillSelect(sel, items, valueKey, labelKey, emptyLabel) {
    var cur = sel.value;
    sel.innerHTML = (emptyLabel ? '<option value="">' + esc(emptyLabel) + '</option>' : '') +
      items.map(function (it) {
        return '<option value="' + esc(it[valueKey]) + '">' + esc(it[labelKey]) + '</option>';
      }).join('');
    sel.value = cur;
  }

  // Backend has no /api/stages, /api/dashboard or /api/pipeline routes.
  // Derive stage names and summaries from the existing /api/deals list.
  function dealStageNames(deals) {
    var seen = [];
    deals.forEach(function (d) {
      if (d.stage && seen.indexOf(d.stage) < 0) seen.push(d.stage);
    });
    return seen;
  }

  function sumDealValue(deals) {
    return deals.reduce(function (a, d) { return a + (Number(d.value_cents) || 0); }, 0);
  }

  function isClosedStage(s) {
    return s === 'Won' || s === 'Lost';
  }

  function loadLookups() {
    return Promise.all([api('GET', '/api/organizations'), api('GET', '/api/deals')]).then(function (res) {
      state.orgs = arr(res[0]);
      state.stages = dealStageNames(arr(res[1])).map(function (s) {
        return { name: s };
      });
      fillSelect($('contact-org-filter'), state.orgs, 'id', 'name', 'All organizations');
      fillSelect($('contact-org'), state.orgs, 'id', 'name', 'None');
      fillSelect($('deal-org-select'), state.orgs, 'id', 'name', 'None');
      fillSelect($('deal-stage-filter'), state.stages, 'name', 'name', 'All stages');
      fillSelect($('deal-stage'), state.stages, 'name', 'name', '');
    }).catch(function () {});
  }

  // ---- Dashboard ----

  function followup(f) {
    return '<li>' + esc(f.title || f.subject || f.deal_name || 'Follow-up') + '</li>';
  }

  function loadDashboard() {
    return api('GET', '/api/deals').then(function (list) {
      var deals = arr(list);
      var open = deals.filter(function (d) { return !isClosedStage(d.stage); });
      var won = deals.filter(function (d) { return d.stage === 'Won'; });
      $('dash-expected-revenue').textContent = money(sumDealValue(open));
      $('dash-won-month').textContent = money(sumDealValue(won));
      $('dash-open-value').textContent = money(sumDealValue(open));
      $('dash-open-count').textContent = String(open.length);
      $('dash-stage-totals').innerHTML = dealStageNames(deals).map(function (s) {
        var inStage = deals.filter(function (d) { return d.stage === s; });
        return '<li>' + esc(s) + ': ' + money(sumDealValue(inStage)) + '</li>';
      }).join('');
      return api('GET', '/api/activities').then(function (acts) {
        // Open follow-ups: overdue is before today (UTC, YYYY-MM-DD); upcoming is today or later.
        var today = new Date().toISOString().slice(0, 10);
        var open = arr(acts).filter(function (a) { return !a.done && a.follow_up; });
        var overdue = open.filter(function (a) { return a.follow_up < today; });
        var upcoming = open.filter(function (a) { return a.follow_up >= today; });
        var row = function (a) {
          return '<li>' + esc(a.description) + ' (' + esc(a.follow_up) + ')</li>';
        };
        $('dash-overdue').innerHTML = overdue.map(row).join('');
        $('dash-upcoming').innerHTML = upcoming.map(row).join('');
      });
    }).catch(function () {});
  }

  // ---- Organizations ----

  function loadOrgs() {
    return api('GET', '/api/organizations' + qs({ q: $('org-filter').value })).then(function (list) {
      state.orgs = arr(list);
      $('org-table-body').innerHTML = state.orgs.map(function (o) {
        return '<tr><td>' + esc(o.name) + '</td><td>' + esc(o.industry) + '</td><td>' +
          esc(o.created_by) + '</td><td>' + esc(o.updated_by) + '</td><td>' +
          '<button type="button" class="org-edit" data-id="' + esc(o.id) + '">Edit</button> ' +
          '<button type="button" class="org-delete" data-id="' + esc(o.id) + '">Delete</button></td></tr>';
      }).join('');
    }).catch(function () {});
  }

  // ---- Contacts ----

  function loadContacts() {
    return api('GET', '/api/contacts' + qs({ q: $('contact-filter').value, org_id: $('contact-org-filter').value }))
      .then(function (list) {
        $('contact-table-body').innerHTML = arr(list).map(function (c) {
          return '<tr><td>' + esc(c.name) + '</td><td>' + esc(c.email) + '</td><td>' +
            esc(c.org_name || '') + '</td><td>' + esc(c.created_by) + '</td><td>' +
            esc(c.updated_by) + '</td><td>' +
            '<button type="button" class="contact-delete" data-id="' + esc(c.id) + '">Delete</button></td></tr>';
        }).join('');
      }).catch(function () {});
  }

  // ---- Deals ----

  function loadDeals() {
    return api('GET', '/api/deals' + qs({ q: $('deal-filter').value, stage: $('deal-stage-filter').value }))
      .then(function (list) {
        $('deal-table-body').innerHTML = arr(list).map(function (d) {
          var late = d.close_date && d.close_date < new Date().toISOString().slice(0, 10) && !isClosedStage(d.stage);
          return '<tr' + (late ? ' class="late-open"' : '') + '><td>' + esc(d.name) + '</td><td>' + esc(d.stage) + '</td><td>' + money(d.value_cents) +
            '</td><td>' + esc(d.org_name || '') + '</td><td>' + esc(d.created_by) + '</td><td>' +
            esc(d.updated_by) + '</td><td>' +
            '<button type="button" class="deal-delete" data-id="' + esc(d.id) + '">Delete</button></td></tr>';
        }).join('');
      }).catch(function () {});
  }

  // Delegated handler: the deal table is rebuilt on every load, so bind on document.
  document.addEventListener('click', function (e) {
    var btn = e.target && e.target.closest ? e.target.closest('button.deal-delete') : null;
    if (!btn) return;
    api('DELETE', '/api/deals/' + encodeURIComponent(btn.getAttribute('data-id')))
      .then(function () { return loadDeals(); })
      .catch(function () {});
  });

  // Delegated handler for organization deletes; the table is rebuilt on every load.
  document.addEventListener('click', function (e) {
    var btn = e.target && e.target.closest ? e.target.closest('button.org-delete') : null;
    if (!btn) return;
    api('DELETE', '/api/organizations/' + encodeURIComponent(btn.getAttribute('data-id')))
      .then(function () { return loadOrgs(); })
      .catch(function () {});
  });

  // ---- Pipeline ----

  function loadPipeline() {
    return api('GET', '/api/deals').then(function (list) {
      var deals = arr(list);
      var open = deals.filter(function (d) { return !isClosedStage(d.stage); });
      $('pipeline-open-value').textContent = money(sumDealValue(open));
      $('pipeline-expected-value').textContent = money(sumDealValue(open));
      $('pipeline-board').innerHTML = dealStageNames(deals).map(function (s) {
        var items = deals.filter(function (d) { return d.stage === s; }).map(function (d) {
          return '<li>' + esc(d.name) + ' <small>' + money(d.value_cents) + '</small></li>';
        }).join('');
        return '<div class="pipeline-column"><h3>' + esc(s) + '</h3><ul>' + items + '</ul></div>';
      }).join('');
    }).catch(function () {});
  }

  // ---- Search ----

  var searchTimer = null;
  var searchItems = [];

  // /api/search returns {organizations:[], contacts:[], deals:[]}
  function searchGroups(res) {
    res = res || {};
    return [
      { view: 'organizations', label: 'Organization', items: arr(res.organizations) },
      { view: 'contacts', label: 'Contact', items: arr(res.contacts) },
      { view: 'deals', label: 'Deal', items: arr(res.deals) }
    ];
  }

  function closeSearch() {
    var list = $('search-results');
    list.classList.add('hidden');
    list.innerHTML = '';
    searchItems = [];
  }

  function runSearch() {
    var q = $('global-search').value.trim();
    if (!q) {
      closeSearch();
      return;
    }
    api('GET', '/api/search' + qs({ q: q })).then(function (res) {
      var list = $('search-results');
      var html = '';
      searchItems = [];
      searchGroups(res).forEach(function (g) {
        g.items.forEach(function (r) {
          var idx = searchItems.length;
          searchItems.push({ view: g.view, id: String(r.id) });
          html += '<li class="search-result" data-idx="' + idx + '">' +
            esc(g.label) + ': ' + esc(r.name) + '</li>';
        });
      });
      list.innerHTML = html;
      list.classList.remove('hidden');
    }).catch(function () {});
  }

  // Debounce keystrokes to at most one request per 300ms burst.
  function scheduleSearch() {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(runSearch, 300);
  }

  function highlightRow(view, id) {
    document.querySelectorAll('#view-' + view + ' [data-id]').forEach(function (el) {
      var row = el.closest('tr');
      if (!row) return;
      var match = el.getAttribute('data-id') === id;
      row.style.outline = match ? '2px solid #2563eb' : '';
      if (match) row.scrollIntoView({ block: 'center' });
    });
  }

  function openSearchResult(idx) {
    var item = searchItems[idx];
    if (!item) return;
    closeSearch();
    $('global-search').value = '';
    showView(item.view).then(function () { highlightRow(item.view, item.id); });
  }

  // ---- Wiring ----

  function bindEvents() {
    $('login-form').addEventListener('submit', onLogin);
    $('signout-button').addEventListener('click', onSignout);
    $('user-menu-button').addEventListener('click', function () {
      $('user-menu').classList.toggle('hidden');
    });
    $('theme-toggle').addEventListener('click', toggleTheme);
    $('global-search').addEventListener('input', scheduleSearch);
    $('global-search').addEventListener('keydown', function (ev) {
      if (ev.key === 'Escape') closeSearch();
    });
    $('search-results').addEventListener('click', function (ev) {
      var li = ev.target.closest ? ev.target.closest('.search-result') : null;
      if (li) openSearchResult(Number(li.getAttribute('data-idx')));
    });
    document.querySelectorAll('.nav-link').forEach(function (l) {
      l.addEventListener('click', function () { showView(l.getAttribute('data-view')); });
    });
    $('org-filter').addEventListener('input', loadOrgs);
    $('contact-filter').addEventListener('input', loadContacts);
    $('contact-org-filter').addEventListener('change', loadContacts);
    $('deal-filter').addEventListener('input', loadDeals);
    $('deal-stage-filter').addEventListener('change', loadDeals);
    $('deal-submit').addEventListener('click', function () {
      var name = $('deal-name').value.trim();
      var value = Number($('deal-value').value);
      if (!name || !(value >= 0)) return;
      var org = $('deal-org-select').value;
      api('POST', '/api/deals', {
        name: name,
        org_id: org ? Number(org) : null,
        stage: $('deal-stage').value,
        value_cents: Math.round(value * 100)
      }).then(function () {
        $('deal-name').value = '';
        $('deal-value').value = '';
        return loadDeals();
      }).catch(function () {});
    });
  }

  function init() {
    restoreTheme();
    bindEvents();
    api('GET', '/api/auth/me').then(enterApp).catch(function () { showApp(false); });
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();