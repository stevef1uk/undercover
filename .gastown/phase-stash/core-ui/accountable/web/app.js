(function () {
  'use strict';

  var API = {
    organizations: '/api/organizations',
    contacts: '/api/contacts',
    deals: '/api/deals'
  };
  var STAGES = ['prospecting', 'qualification', 'proposal', 'negotiation', 'won', 'lost'];
  var CLOSED_STAGES = ['won', 'lost'];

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
    if (!deal.expected_close || CLOSED_STAGES.indexOf(deal.stage) !== -1) return false;
    var today = new Date().toISOString().slice(0, 10);
    return String(deal.expected_close).slice(0, 10) < today;
  }

  function isOpen(deal) {
    return CLOSED_STAGES.indexOf(deal.stage) === -1;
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
    var o = state.organizations.filter(function (x) { return x.id === id; })[0];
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
        '<td>' + esc(orgName(c.organ