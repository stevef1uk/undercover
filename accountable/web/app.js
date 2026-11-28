(function () {
  'use strict';

  var API = {
    organizations: '/api/organizations',
    contacts: '/api/contacts',
    deals: '/api/deals'
  };
  var STAGES = ['prospecting', 'qualification', 'proposal', 'negotiation', 'won', 'lost'];
  var CLOSED_STAGES = ['won', 'lost'];
  // Maps form stage values to the Go API's SPEC deal pipeline names.
  var STAGE_NAMES = {
    prospecting: 'New', new: 'New', qualification: 'Qualified', qualified: 'Qualified',
    proposal: 'Proposal', negotiation: 'Negotiation', won: 'Won', lost: 'Lost'
  };

  var state = { organizations: [], contacts: [], deals: [] };

  function esc(value) {
    return String(value == null ? '' : value).replace(/[&<>"']/g, function (c) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
    });
  }

  function request(method, url, body) {
    var opts = { method: method, headers: {} };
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
          var msg = (data && data.error) ? data.error : ('HTTP ' + res.status);
          throw new Error(msg);
        }
        return data;
      });
    });
  }

  function byId(id) { return document.getElementById(id); }

  function setText(id, text) {
    var el = byId(id);
    if (el) el.textContent = text;
  }

  function setError(id, message) { setText(id, message || ''); }

  function toggleEmpty(emptyId, isEmpty) {
    var el = byId(emptyId);
    if (el) el.classList.toggle('hidden', !isEmpty);
  }

  function showSection(name) {
    document.querySelectorAll('.app-section').forEach(function (s) {
      s.classList.toggle('active', s.dataset.section === name);
    });
    document.querySelectorAll('.nav-item').forEach(function (b) {
      b.classList.toggle('active', b.dataset.section === name);
    });
  }

  function orgName(id) {
    for (var i = 0; i < state.organizations.length; i++) {
      if (state.organizations[i].id === id) return state.organizations[i].name;
    }
    return '';
  }

  function contactName(id) {
    for (var i = 0; i < state.contacts.length; i++) {
      if (state.contacts[i].id === id) return state.contacts[i].name;
    }
    return '';
  }

  function isLate(deal) {
    if (!deal.close_date || CLOSED_STAGES.indexOf(String(deal.stage).toLowerCase()) !== -1) return false;
    var today = new Date().toISOString().slice(0, 10);
    return String(deal.close_date).slice(0, 10) < today;
  }

  function isOpen(deal) {
    return CLOSED_STAGES.indexOf(String(deal.stage).toLowerCase()) === -1;
  }

  function formatMoney(n) {
    return Number(n || 0).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  }

  // ---------- Organizations ----------

  function resetForm(formId, submitId, cancelId, idId, createLabel) {
    byId(formId).reset();
    byId(idId).value = '';
    byId(submitId).textContent = createLabel;
    byId(cancelId).classList.add('hidden');
  }

  function renderOrganizations() {
    var tbody = byId('organizations-tbody');
    tbody.innerHTML = state.organizations.map(function (o) {
      return '<tr>' +
        '<td>' + esc(o.name) + '</td>' +
        '<td>' + esc(o.industry) + '</td>' +
        '<td>' + esc(o.website) + '</td>' +
        '<td>' +
          '<button type="button" data-action="edit-org" data-id="' + esc(o.id) + '">Edit</button>' +
          '<button type="button" class="danger" data-action="delete-org" data-id="' + esc(o.id) + '">Delete</button>' +
        '</td></tr>';
    }).join('');
    toggleEmpty('organizations-empty', state.organizations.length === 0);
  }

  function renderOrganizationOptions() {
    var select = byId('contact-organization-id');
    var current = select.value;
    select.innerHTML = '<option value="">None</option>' + state.organizations.map(function (o) {
      return '<option value="' + esc(o.id) + '">' + esc(o.name) + '</option>';
    }).join('');
    select.value = current;
  }

  function startEditOrganization(id) {
    var o = state.organizations.filter(function (x) { return String(x.id) === String(id); })[0];
    if (!o) return;
    byId('organization-id').value = o.id;
    byId('organization-name').value = o.name || '';
    byId('organization-industry').value = o.industry || '';
    byId('organization-website').value = o.website || '';
    byId('organization-submit').textContent = 'Update Organization';
    byId('organization-cancel').classList.remove('hidden');
  }

  function submitOrganization(e) {
    e.preventDefault();
    setError('organization-error', '');
    var id = byId('organization-id').value;
    var body = {
      name: byId('organization-name').value,
      industry: byId('organization-industry').value,
      website: byId('organization-website').value
    };
    var req = id
      ? request('PUT', API.organizations + '/' + encodeURIComponent(id), body)
      : request('POST', API.organizations, body);
    req.then(function () {
      resetForm('organization-form', 'organization-submit', 'organization-cancel', 'organization-id', 'Create Organization');
      return loadOrganizations();
    }).catch(function (err) {
      setError('organization-error', err.message);
    });
  }

  function deleteOrganization(id) {
    if (!window.confirm('Delete this organization?')) return;
    request('DELETE', API.organizations + '/' + encodeURIComponent(id))
      .then(function () { return loadAll(); })
      .catch(function (err) { setError('organization-error', err.message); });
  }

  // ---------- Contacts ----------

  function renderContacts() {
    var tbody = byId('contacts-tbody');
    tbody.innerHTML = state.contacts.map(function (c) {
      return '<tr>' +
        '<td>' + esc(c.name) + '</td>' +
        '<td>' + esc(c.email) + '</td>' +
        '<td>' + esc(c.phone) + '</td>' +
        '<td>' + esc(orgName(c.organization_id)) + '</td>' +
        '<td><button type="button" data-action="edit-contact" data-id="' + esc(c.id) + '">Edit</button> ' +
        '<button type="button" data-action="delete-contact" data-id="' + esc(c.id) + '">Delete</button></td>' +
        '</tr>';
    }).join('');
    toggleEmpty('contacts-empty', state.contacts.length === 0);
  }

  function submitContact(event) {
    event.preventDefault();
    var form = event.target;
    var payload = {
      name: form.elements['name'] ? form.elements['name'].value.trim() : '',
      email: form.elements['email'] ? form.elements['email'].value.trim() : '',
      phone: form.elements['phone'] ? form.elements['phone'].value.trim() : '',
      organization_id: form.elements['organization_id'] ? (Number(form.elements['organization_id'].value) || 0) : 0,
      status: form.elements['status'] ? form.elements['status'].value : 'lead'
    };
    if (!payload.name) {
      setError('contact-error', 'Name is required');
      return;
    }
    setError('contact-error', '');
    var editId = form.elements['id'] ? form.elements['id'].value : '';
    var req = editId
      ? request('PUT', API.contacts + '/' + encodeURIComponent(editId), payload)
      : request('POST', API.contacts, payload);
    req.then(function () {
      form.reset();
      return loadContacts();
    }).then(renderDashboard).catch(function (err) {
      setError('contact-error', err.message);
    });
  }

  function deleteContact(id) {
    request('DELETE', API.contacts + '/' + encodeURIComponent(id)).then(function () {
      return loadContacts();
    }).then(renderDashboard).catch(function (err) {
      setError('contact-error', err.message);
    });
  }

  function editContact(id) {
    var c = state.contacts.filter(function (x) { return String(x.id) === String(id); })[0];
    if (!c) return;
    var form = byId('contact-form');
    form.elements['id'].value = c.id;
    form.elements['name'].value = c.name || '';
    form.elements['email'].value = c.email || '';
    form.elements['phone'].value = c.phone || '';
    form.elements['organization_id'].value = c.organization_id ? String(c.organization_id) : '';
    form.elements['status'].value = c.status || 'lead';
    var submit = byId('contact-submit');
    if (submit) submit.textContent = 'Update Contact';
  }

  // ---------- Deals ----------

  function loadDeals() {
    return request('GET', API.deals).then(function (data) {
      state.deals = Array.isArray(data) ? data : [];
      renderDeals();
    }).catch(function (err) {
      setError('deal-error', err.message);
    });
  }

  function renderDeals() {
    var tbody = byId('deals-tbody');
    if (tbody) {
      tbody.innerHTML = state.deals.map(function (d) {
        var late = isLate(d);
        return '<tr' + (late ? ' class="late"' : '') + '>' +
          '<td>' + esc(d.name) + '</td>' +
          '<td>' + esc(orgName(d.organization_id)) + '</td>' +
          '<td>' + esc(d.stage) + '</td>' +
          '<td>' + esc(formatMoney((d.value_cents || 0) / 100)) + '</td>' +
          '<td><button type="button" data-action="delete-deal" data-id="' + esc(d.id) + '">Delete</button></td>' +
          '</tr>';
      }).join('');
    }
    toggleEmpty('deals-empty', state.deals.length === 0);
  }

  function submitDeal(event) {
    event.preventDefault();
    var form = event.target;
    var stageRaw = form.elements['stage'] ? String(form.elements['stage'].value).toLowerCase() : 'prospecting';
    var valueDollars = form.elements['value'] ? Number(form.elements['value'].value) || 0 : 0;
    var payload = {
      name: form.elements['title'] ? form.elements['title'].value.trim() : '',
      organization_id: null,
      stage: STAGE_NAMES[stageRaw] || 'New',
      value_cents: Math.round(valueDollars * 100)
    };
    if (!payload.name) {
      setError('deal-error', 'Title is required');
      return;
    }
    setError('deal-error', '');
    request('POST', API.deals, payload).then(function () {
      form.reset();
      return loadDeals();
    }).then(renderDashboard).catch(function (err) {
      setError('deal-error', err.message);
    });
  }

  function deleteDeal(id) {
    request('DELETE', API.deals + '/' + encodeURIComponent(id)).then(function () {
      return loadDeals();
    }).then(renderDashboard).catch(function (err) {
      setError('deal-error', err.message);
    });
  }

  // ---------- Loaders & dashboard ----------

  function loadOrganizations() {
    return request('GET', API.organizations).then(function (data) {
      state.organizations = Array.isArray(data) ? data : [];
      renderOrganizations();
      renderOrganizationOptions();
    }).catch(function (err) {
      setError('organization-error', err.message);
    });
  }

  function loadContacts() {
    var filter = byId('contact-status-filter');
    var status = filter ? filter.value : '';
    var url = API.contacts + (status ? '?status=' + encodeURIComponent(status) : '');
    return request('GET', url).then(function (data) {
      state.contacts = Array.isArray(data) ? data : [];
      renderContacts();
    }).catch(function (err) {
      setError('contact-error', err.message);
    });
  }

  function renderDashboard() {
    setText('summary-organizations-count', String(state.organizations.length));
    setText('summary-contacts-count', String(state.contacts.length));
    var open = state.deals.filter(isOpen);
    var total = open.reduce(function (sum, d) { return sum + (Number(d.value_cents || 0) / 100); }, 0);
    setText('summary-deals-open-count', String(open.length));
    setText('summary-deals-value', formatMoney(total));
    var late = state.deals.filter(isLate);
    var due = (state.activities || []).filter(function (a) {
      return a.follow_up && !a.done;
    });
    var list = byId('dashboard-followups-list');
    if (list) {
      list.innerHTML = late.map(function (d) {
        return '<li>' + esc(d.title) + ' due ' + esc(String(d.expected_close).slice(0, 10)) + '</li>';
      }).concat(due.map(function (a) {
        return '<li>' + esc(a.description) + ' follow-up ' + esc(String(a.follow_up).slice(0, 10)) + '</li>';
      })).join('');
    }
    toggleEmpty('dashboard-followups-empty', late.length + due.length === 0);
  }

  function loadActivities() {
    return request('GET', '/api/activities').then(function (data) {
      state.activities = Array.isArray(data) ? data : [];
    }).catch(function () {
      state.activities = [];
    });
  }

  // ---------- Pipeline ----------

  var PIPELINE_COLUMNS = [
    { key: 'prospecting', api: 'New' },
    { key: 'qualification', api: 'Qualified' },
    { key: 'proposal', api: 'Proposal' },
    { key: 'negotiation', api: 'Negotiation' },
    { key: 'won', api: 'Won' },
    { key: 'lost', api: 'Lost' }
  ];

  function columnKeyFor(apiStage) {
    for (var i = 0; i < PIPELINE_COLUMNS.length; i++) {
      if (PIPELINE_COLUMNS[i].api === apiStage) return PIPELINE_COLUMNS[i].key;
    }
    return 'prospecting';
  }

  function dealLabel(d) {
    return d.name || d.title || ('Deal ' + d.id);
  }

  function renderPipeline() {
    PIPELINE_COLUMNS.forEach(function (col) {
      var container = byId('pipeline-' + col.key);
      if (!container) return;
      var deals = state.deals.filter(function (d) { return columnKeyFor(d.stage) === col.key; });
      container.innerHTML = deals.map(function (d) {
        var options = PIPELINE_COLUMNS.map(function (opt) {
          return '<option value="' + esc(opt.api) + '"' + (opt.api === d.stage ? ' selected' : '') + '>' + esc(opt.api) + '</option>';
        }).join('');
        return '<div class="pipeline-card" data-deal-id="' + esc(d.id) + '">' +
          '<strong>' + esc(dealLabel(d)) + '</strong> ' +
          '<span>' + esc(formatMoney((d.value_cents || 0) / 100)) + '</span> ' +
          '<select data-action="move-deal" data-id="' + esc(d.id) + '">' + options + '</select>' +
          '</div>';
      }).join('');
    });
  }

  function moveDeal(id, apiStage) {
    var d = state.deals.filter(function (x) { return String(x.id) === String(id); })[0];
    if (!d || d.stage === apiStage) return;
    var body = {
      name: dealLabel(d),
      stage: apiStage,
      value_cents: d.value_cents || 0,
      close_date: d.close_date || ''
    };
    request('PUT', API.deals + '/' + encodeURIComponent(id), body).then(function () {
      return loadDeals();
    }).then(renderPipeline).then(renderDashboard).catch(function (err) {
      setError('deal-error', err.message);
    });
  }

  // ---------- Wiring ----------

  function loadAll() {
    return Promise.all([loadOrganizations(), loadContacts(), loadDeals(), loadActivities()]).then(renderDashboard).then(renderPipeline);
  }

  function bindEvents() {
    document.addEventListener('click', function (event) {
      var nav = event.target.closest ? event.target.closest('.nav-item[data-section]') : null;
      if (nav) {
        event.preventDefault();
        showSection(nav.getAttribute('data-section'));
        return;
      }
      var btn = event.target.closest ? event.target.closest('[data-action]') : null;
      if (!btn) return;
      var action = btn.getAttribute('data-action');
      var id = btn.getAttribute('data-id');
      if (action === 'edit-org') startEditOrganization(id);
      else if (action === 'delete-org') deleteOrganization(id);
      else if (action === 'edit-contact') editContact(id);
      else if (action === 'delete-contact') deleteContact(id);
      else if (action === 'delete-deal') deleteDeal(id);
    });

    document.addEventListener('change', function (event) {
      var sel = event.target;
      if (sel && sel.getAttribute && sel.getAttribute('data-action') === 'move-deal') {
        moveDeal(sel.getAttribute('data-id'), sel.value);
      }
    });

    var forms = [
      ['organization-form', submitOrganization],
      ['contact-form', submitContact],
      ['deal-form', submitDeal]
    ];
    forms.forEach(function (pair) {
      var form = byId(pair[0]);
      if (form) form.addEventListener('submit', pair[1]);
    });
  }

  document.addEventListener('DOMContentLoaded', function () {
    bindEvents();
    showSection('dashboard');
    loadAll();
  });
})();