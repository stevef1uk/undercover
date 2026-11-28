(function () {
  'use strict';

  var STAGES = ['New', 'Qualified', 'Proposal', 'Negotiation', 'Won', 'Lost'];
  var OPEN_STAGES = ['New', 'Qualified', 'Proposal', 'Negotiation'];
  var THEME_KEY = 'crm-theme';
  var state = { user: null, deals: [], organizations: [] };
  var searchTimer = null;

  function $(id) { return document.getElementById(id); }

  function esc(value) {
    return String(value == null ? '' : value).replace(/[&<>"']/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
    });
  }

  function request(method, url, body) {
    var opts = { method: method, credentials: 'same-origin', headers: {} };
    if (body !== undefined) {
      opts.headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(body);
    }
    return fetch(url, opts).then(function (res) {
      return res.text().then(function (text) {
        var data = null;
        if (text) {
          try { data = JSON.parse(text); } catch (e) { data = text; }
        }
        if (!res.ok) {
          var err = new Error((data && data.error) ? data.error : ('HTTP ' + res.status));
          err.status = res.status;
          throw err;
        }
        return data;
      });
    });
  }

  function money(cents) {
    return '$' + (Number(cents || 0) / 100).toLocaleString(undefined, { maximumFractionDigits: 0 });
  }

  function initials(name) {
    var parts = String(name || '').trim().split(/\s+/).filter(Boolean);
    var out = parts.slice(0, 2).map(function (p) { return p.charAt(0).toUpperCase(); }).join('');
    return out || '??';
  }

  function show(el, visible) {
    if (el) el.classList.toggle('hidden', !visible);
  }

  // ---------- Theme ----------

  function applyTheme(theme) {
    var t = theme === 'dark' ? 'dark' : 'light';
    document.documentElement.setAttribute('data-theme', t);
    var btn = $('theme-toggle');
    if (btn) btn.textContent = t === 'dark' ? 'Light' : 'Dark';
  }

  function initTheme() {
    var saved = null;
    try { saved = window.localStorage.getItem(THEME_KEY); } catch (e) { saved = null; }
    applyTheme(saved || 'light');
  }

  function toggleTheme() {
    var next = document.documentElement.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
    try { window.localStorage.setItem(THEME_KEY, next); } catch (e) { /* storage unavailable */ }
    applyTheme(next);
  }

  // ---------- Views & auth shell ----------

  function setView(name) {
    var views = ['dashboard', 'organizations', 'contacts', 'deals', 'pipeline'];
    views.forEach(function (v) {
      show($('view-' + v), name === v);
    });
    views.forEach(function (v) {
      var el = $('nav-' + v);
      if (el) el.classList.toggle('active', v === name);
    });
    if (name === 'pipeline') renderPipeline();
    if (name === 'dashboard') renderDashboard();
  }

  function showLogin(message) {
    show($('app-shell'), false);
    show($('login-view'), true);
    var err = $('login-error');
    if (err) err.textContent = message || '';
  }

  function showApp() {
    show($('login-view'), false);
    show($('app-shell'), true);
    var name = (state.user && (state.user.name || state.user.email)) || '';
    var btn = $('user-menu-button');
    if (btn) btn.textContent = initials(name);
    var nameEl = $('user-menu-name');
    if (nameEl) nameEl.textContent = name;
    setView('dashboard');
  }

  function checkSession() {
    initTheme();
    return request('GET', '/api/auth/me').then(function (user) {
      state.user = user;
      return loadAll().then(showApp);
    }).catch(function () {
      state.user = null;
      showLogin('');
    });
  }

  function submitLogin(e) {
    e.preventDefault();
    var payload = {
      email: $('login-email').value.trim(),
      password: $('login-password').value
    };
    request('POST', '/api/auth/login', payload).then(function (user) {
      state.user = user;
      return loadAll().then(showApp);
    }).catch(function (err) {
      showLogin(err.message || 'Sign in failed');
    });
  }

  function signOut() {
    request('POST', '/api/auth/logout').catch(function () { /* ignore */ }).then(function () {
      state.user = null;
      state.deals = [];
      state.organizations = [];
      show($('user-menu'), false);
      showLogin('');
    });
  }

  // ---------- Data ----------

  function loadDeals() {
    return request('GET', '/api/deals').then(function (data) {
      state.deals = Array.isArray(data) ? data : [];
    });
  }

  function loadOrganizations() {
    return request('GET', '/api/organizations').then(function (data) {
      state.organizations = Array.isArray(data) ? data : [];
    }).catch(function () { state.organizations = []; });
  }

  function orgName(id) {
    var o = state.organizations.filter(function (x) { return String(x.id) === String(id); })[0];
    return o ? o.name : '';
  }

  function loadAll() {
    return Promise.all([loadDeals(), loadOrganizations()]).then(function () {
      renderDashboard();
      renderPipeline();
    });
  }

  // ---------- Dashboard ----------

  function renderDashboard() {
    var expected = 0;
    var wonMonth = 0;
    var now = new Date();
    var totals = {};
    STAGES.forEach(function (s) { totals[s] = 0; });

    state.deals.forEach(function (d) {
      var stage = d.stage || 'New';
      var amount = Number(d.value_cents || 0);
      if (totals[stage] === undefined) totals[stage] = 0;
      totals[stage] += amount;
      if (OPEN_STAGES.indexOf(stage) !== -1) expected += amount;
      if (stage === 'Won' && d.closed_at) {
        var c = new Date(d.closed_at);
        if (c.getFullYear() === now.getFullYear() && c.getMonth() === now.getMonth()) {
          wonMonth += amount;
        }
      }
    });

    var expEl = $('dash-expected-revenue');
    if (expEl) expEl.textContent = money(expected);
    var wonEl = $('dash-won-month');
    if (wonEl) wonEl.textContent = money(wonMonth);

    renderFollowups();

    var list = $('dash-stage-totals');
    if (list) {
      list.innerHTML = Object.keys(totals).map(function (s) {
        return '<li><span class="stage-name">' + esc(s) + '</span> ' +
          '<span class="stage-amount">' + money(totals[s]) + '</span></li>';
      }).join('');
    }
  }

  // Follow-ups: open activities with a follow_up date. Overdue = before today,
  // upcoming = today or later. Populates #dash-overdue and #dash-upcoming.
  function renderFollowups() {
    var overdueEl = $('dash-overdue');
    var upcomingEl = $('dash-upcoming');
    if (!overdueEl && !upcomingEl) return;
    request('GET', '/api/activities').then(function (acts) {
      var today = new Date().toISOString().slice(0, 10);
      var overdue = [];
      var upcoming = [];
      (Array.isArray(acts) ? acts : []).forEach(function (a) {
        var due = a.follow_up || a.followUp || '';
        if (!due || a.done) return;
        var day = String(due).slice(0, 10);
        if (day < today) overdue.push(a);
        else upcoming.push(a);
      });
      function row(a) {
        var due = String(a.follow_up || a.followUp || '').slice(0, 10);
        return '<li>' + esc(a.description || a.type || 'Activity') +
          ' <span class="due-date">' + esc(due) + '</span></li>';
      }
      if (overdueEl) overdueEl.innerHTML = overdue.map(row).join('');
      if (upcomingEl) upcomingEl.innerHTML = upcoming.map(row).join('');
    }).catch(function () {
      if (overdueEl) overdueEl.innerHTML = '';
      if (upcomingEl) upcomingEl.innerHTML = '';
    });
  }

  // ---------- Pipeline (6 columns, drag and drop) ----------

  function moveDeal(id, stage) {
    var d = state.deals.filter(function (x) { return String(x.id) === String(id); })[0];
    if (!d || d.stage === stage) return;
    var body = {
      name: d.name || d.title || ('Deal ' + d.id),
      stage: stage,
      value_cents: d.value_cents || 0,
      organization_id: d.organization_id || null
    };
    request('PUT', '/api/deals/' + encodeURIComponent(id), body).then(function () {
      return loadDeals();
    }).then(function () {
      renderPipeline();
      renderDashboard();
    }).catch(function () {
      renderPipeline();
    });
  }

  function renderPipeline() {
    var board = $('pipeline-board');
    if (!board) return;
    board.innerHTML = '';
    STAGES.forEach(function (stage) {
      var col = document.createElement('div');
      col.className = 'pipeline-column';
      col.setAttribute('data-stage', stage);

      var header = document.createElement('h3');
      header.textContent = stage;
      col.appendChild(header);

      col.addEventListener('dragover', function (e) {
        e.preventDefault();
        col.classList.add('drop-target');
      });
      col.addEventListener('dragleave', function () { col.classList.remove('drop-target'); });
      col.addEventListener('drop', function (e) {
        e.preventDefault();
        col.classList.remove('drop-target');
        var id = e.dataTransfer ? e.dataTransfer.getData('text/plain') : '';
        if (id) moveDeal(id, stage);
      });

      state.deals.filter(function (d) { return (d.stage || 'New') === stage; })
        .forEach(function (d) {
          var card = document.createElement('div');
          card.className = 'deal-card';
          card.setAttribute('draggable', 'true');
          card.setAttribute('data-deal-id', d.id);
          card.innerHTML =
            '<div class="deal-title">' + esc(d.name || d.title || ('Deal #' + d.id)) + '</div>' +
            '<div class="deal-amount">' + money(d.value_cents) + '</div>' +
            '<div class="deal-org">' + esc(orgName(d.organization_id)) + '</div>' +
            '<div class="deal-attribution">Created by ' + esc(d.created_by || '—') +
            (d.updated_by ? ' · Updated by ' + esc(d.updated_by) : '') + '</div>';
          card.addEventListener('dragstart', function (e) {
            if (e.dataTransfer) {
              e.dataTransfer.setData('text/plain', String(d.id));
              e.dataTransfer.effectAllowed = 'move';
            }
          });
          card.addEventListener('click', function () { openDealEditor(d); });
          col.appendChild(card);
        });

      board.appendChild(col);
    });
  }

  // ---------- Top-bar search (debounced, grouped dropdown) ----------

  function renderSearchResults(groups) {
    var list = $('search-results');
    if (!list) return;
    var html = Object.keys(groups).map(function (group) {
      var items = groups[group].map(function (item) {
        return '<li class="search-item">' + esc(item.label || item.name || item.title || '') + '</li>';
      }).join('');
      return items ? '<li class="search-group">' + esc(group) + '</li>' + items : '';
    }).join('');
    list.innerHTML = html;
    show(list, html !== '');
  }

  function runSearch(q) {
    if (!q) {
      show($('search-results'), false);
      return;
    }
    request('GET', '/api/search?q=' + encodeURIComponent(q)).then(function (data) {
      var groups = { Contacts: [], Organizations: [], Deals: [] };
      if (data && typeof data === 'object') {
        groups.Contacts = Array.isArray(data.contacts) ? data.contacts : [];
        groups.Organizations = Array.isArray(data.organizations) ? data.organizations : [];
        groups.Deals = Array.isArray(data.deals) ? data.deals : [];
      }
      renderSearchResults(groups);
    }).catch(function () {
      show($('search-results'), false);
    });
  }

  function onSearchInput(e) {
    var q = e.target.value.trim();
    clearTimeout(searchTimer);
    searchTimer = setTimeout(function () { runSearch(q); }, 300);
  }

  // ---------- Bootstrap ----------

  function bind(id, event, handler) {
    var el = $(id);
    if (el) el.addEventListener(event, handler);
  }

  function openDealEditor(d) {
    var dialog = $('deal-dialog');
    if (!dialog) return;
    var nameInput = $('deal-name');
    if (nameInput) nameInput.value = d.name || d.title || '';
    if (typeof dialog.showModal === 'function') dialog.showModal();
    else dialog.setAttribute('open', '');
  }

  function openContactForm() {
    var form = $('contact-form');
    if (!form) return;
    if ($('contact-id')) $('contact-id').value = '';
    if ($('contact-name-input')) $('contact-name-input').value = '';
    if ($('contact-email')) $('contact-email').value = '';
    show(form, true);
  }

  function closeContactForm() {
    show($('contact-form'), false);
  }

  function loadContacts() {
    return request('GET', '/api/contacts').then(function (rows) {
      var body = $('contact-table-body');
      if (!body) return;
      var list = Array.isArray(rows) ? rows : [];
      body.innerHTML = list.map(function (c) {
        return '<tr><td>' + esc(c.name) + '</td><td>' + esc(c.email) + '</td></tr>';
      }).join('');
    }).catch(function () { /* leave table as-is on load failure */ });
  }

  function saveContact(e) {
    if (e) e.preventDefault();
    var name = $('contact-name-input') ? $('contact-name-input').value.trim() : '';
    var email = $('contact-email') ? $('contact-email').value.trim() : '';
    if (!name) return;
    request('POST', '/api/contacts', { name: name, email: email }).then(function () {
      closeContactForm();
      return loadContacts();
    }).catch(function () { /* keep form open on error */ });
  }

  function init() {
    bind('login-form', 'submit', submitLogin);
    bind('contact-new', 'click', openContactForm);
    bind('contact-cancel', 'click', closeContactForm);
    bind('contact-form', 'submit', saveContact);
    bind('nav-contacts', 'click', function () { setView('contacts'); loadContacts(); });
    bind('signout-button', 'click', signOut);
    bind('theme-toggle', 'click', toggleTheme);
    bind('nav-dashboard', 'click', function () { setView('dashboard'); });
    bind('nav-organizations', 'click', function () { setView('organizations'); });
    bind('nav-contacts', 'click', function () { setView('contacts'); });
    bind('nav-deals', 'click', function () { setView('deals'); });
    bind('nav-pipeline', 'click', function () { setView('pipeline'); });
    bind('global-search', 'input', onSearchInput);
    bind('global-search', 'keydown', function (e) {
      if (e.key === 'Escape') {
        e.target.value = '';
        show($('search-results'), false);
      }
    });
    bind('user-menu-button', 'click', function () {
      var menu = $('user-menu');
      var open = menu && menu.classList.contains('hidden');
      show(menu, open);
      var btn = $('user-menu-button');
      if (btn) btn.setAttribute('aria-expanded', open ? 'true' : 'false');
    });
    checkSession();
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();