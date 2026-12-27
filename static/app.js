(() => {
  const $ = (id) => document.getElementById(id);
  const formatBytes = (size) => {
    if (!size || size <= 0) return '—';
    const units = ['B', 'KB', 'MB', 'GB'];
    let value = size;
    let i = 0;
    while (value >= 1024 && i < units.length - 1) { value /= 1024; i++; }
    return i === 0 ? `${size} B` : `${value.toFixed(1)} ${units[i]}`;
  };

  /* ---------- Upload desk ---------- */
  const form = $('upload-form');
  if (form) {
    const fileInput = $('file-input');
    const dropZone = $('drop-zone');
    const nameDisplay = $('file-name-display');
    const sizeDisplay = $('file-size-display');
    const expiration = $('expiration');
    const customHours = $('custom-hours-field');
    const progressWrap = $('progress-container');
    const progressBar = $('progress-bar');
    const progressPercent = $('progress-percent');
    const submitBtn = $('upload-submit');
    const errors = $('upload-errors');
    const success = $('upload-success');

    const showError = (msg) => { errors.textContent = msg; errors.hidden = false; success.hidden = true; };
    const showSuccess = (msg) => { success.textContent = msg; success.hidden = false; errors.hidden = true; };

    const pickFile = (file) => {
      if (!file) return;
      nameDisplay.textContent = file.name;
      sizeDisplay.textContent = `${formatBytes(file.size)} · stored in the Telegram vault`;
      const title = $('name');
      if (title && !title.value.trim()) {
        title.value = file.name.replace(/\.[^.]+$/, '');
      }
    };

    fileInput.addEventListener('change', () => pickFile(fileInput.files[0]));
    ['dragenter', 'dragover'].forEach((type) => dropZone.addEventListener(type, (e) => {
      e.preventDefault();
      dropZone.classList.add('is-dragover');
    }));
    ['dragleave', 'drop'].forEach((type) => dropZone.addEventListener(type, (e) => {
      e.preventDefault();
      dropZone.classList.remove('is-dragover');
      if (type === 'drop' && e.dataTransfer.files.length) {
        fileInput.files = e.dataTransfer.files;
        pickFile(e.dataTransfer.files[0]);
      }
    }));

    expiration.addEventListener('change', () => {
      customHours.hidden = expiration.value !== 'custom';
    });

    form.addEventListener('submit', (e) => {
      e.preventDefault();
      errors.hidden = true;
      success.hidden = true;
      if (!fileInput.files.length) {
        showError('Please choose a file to send.');
        return;
      }
      const data = new FormData(form);
      const xhr = new XMLHttpRequest();
      xhr.open('POST', form.getAttribute('action'));
      xhr.setRequestHeader('Accept', 'application/json');
      submitBtn.disabled = true;
      submitBtn.textContent = 'Wrapping…';
      progressWrap.hidden = false;
      progressBar.style.width = '0%';
      progressPercent.textContent = '0%';

      xhr.upload.addEventListener('progress', (e) => {
        if (e.lengthComputable) {
          const pct = Math.round((e.loaded / e.total) * 100);
          progressBar.style.width = pct + '%';
          progressPercent.textContent = pct + '%';
        }
      });
      xhr.addEventListener('load', () => {
        submitBtn.disabled = false;
        submitBtn.textContent = 'Wrap & create link';
        let payload = {};
        try { payload = JSON.parse(xhr.responseText); } catch (_) { /* ignore */ }
        if (xhr.status >= 200 && xhr.status < 300 && payload.success) {
          progressBar.style.width = '100%';
          progressPercent.textContent = '100%';
          showSuccess(payload.message || 'Your gift is ready.');
          setTimeout(() => { location.href = payload.redirect || '/'; }, 700);
        } else {
          progressWrap.hidden = true;
          showError(payload.error || 'Upload failed. Please try again.');
        }
      });
      xhr.addEventListener('error', () => {
        submitBtn.disabled = false;
        submitBtn.textContent = 'Wrap & create link';
        progressWrap.hidden = true;
        showError('A network error interrupted the upload.');
      });
      xhr.send(data);
    });
  }

  /* ---------- Gift page ---------- */
  const context = $('gift-context');
  if (context) {
    const giftId = context.dataset.giftId;
    let activePassword = '';

    const showMessage = (text, isError) => {
      const box = $('gift-action-message');
      if (!box) return;
      box.textContent = text;
      box.className = 'alert ' + (isError ? 'alert-error' : 'alert-success');
      box.hidden = false;
    };

    const el = (tag, className, text) => {
      const node = document.createElement(tag);
      if (className) node.className = className;
      if (text !== undefined) node.textContent = text;
      return node;
    };

    const buildDetails = (data) => {
      const category = (data.category || 'other').toLowerCase();
      const container = document.createElement('div');

      const head = el('div', 'gift-head');
      const emblem = el('span', `file-emblem emblem-large emblem-${category}`, glyph(category));
      emblem.setAttribute('aria-hidden', 'true');
      const headText = el('div', 'gift-head-text');
      headText.append(
        el('span', 'eyebrow', `${(data.category || 'other').toUpperCase()} gift`),
        el('h1', 'gift-title-large', data.file || data.original_name || 'Gift'),
        el('p', 'gift-sub', `${data.original_name || ''} · ${formatBytes(data.size_bytes)}`)
      );
      head.append(emblem, headText);

      const body = el('div', 'gift-detail-body');
      const noteBox = el('div', 'gift-note-box');
      noteBox.append(
        el('span', 'eyebrow', 'Note from the sender'),
        el('p', '', (data.description && data.description.trim()) || 'The sender left no note.'),
        el('p', 'gift-by', `Shared by ${data.uploader || 'Anonymous'}`)
      );
      const facts = el('div', 'gift-facts');
      [
        ['Expires', data.expiration ? new Date(data.expiration).toLocaleString() + ' (' + timeLeft(data.expiration) + ')' : 'Never'],
        ['Downloads', String(data.downloads || 0)],
        ['Shared on', data.created_at ? new Date(data.created_at).toLocaleString() : '—'],
        ['Status', data.secured ? 'Unsealed' : 'Open link']
      ].forEach(([label, value]) => {
        const row = el('div');
        row.append(el('span', '', label), el('strong', '', value));
        if (label === 'Downloads') row.lastChild.id = 'gift-downloads';
        facts.append(row);
      });
      const actions = el('div', 'gift-actions');
      const downloadBtn = el('button', 'btn btn-primary', 'Download gift');
      downloadBtn.id = 'download-btn';
      downloadBtn.type = 'button';
      const copyBtn = el('button', 'btn btn-outline', 'Copy link');
      copyBtn.id = 'copy-btn';
      copyBtn.type = 'button';
      const ownBtn = el('a', 'btn btn-quiet', 'Send your own');
      ownBtn.href = '/upload';
      actions.append(downloadBtn, copyBtn, ownBtn);
      const message = el('div', 'alert');
      message.id = 'gift-action-message';
      message.hidden = true;

      body.append(noteBox, facts, actions, message);
      container.append(head, body);
      return container;
    };

    const glyph = (category) => ({
      image: '◧', video: '▶', audio: '♪', archive: '▣',
      document: '▤', code: '⌘', other: '◇'
    }[category] || '◇');

    const timeLeft = (iso) => {
      const mins = Math.round((new Date(iso).getTime() - Date.now()) / 60000);
      if (mins <= 0) return 'Expired';
      if (mins < 60) return `${mins} min left`;
      if (mins < 2880) return `${Math.round(mins / 60)} hours left`;
      return `${Math.round(mins / 1440)} days left`;
    };

    const bindGiftButtons = () => {
      const downloadBtn = $('download-btn');
      const copyBtn = $('copy-btn');
      if (copyBtn) {
        copyBtn.addEventListener('click', async () => {
          try {
            await navigator.clipboard.writeText(location.href);
            showMessage('Link copied to your clipboard.', false);
          } catch (_) {
            showMessage('Copy failed — use your browser address bar instead.', true);
          }
        });
      }
      if (downloadBtn) {
        downloadBtn.addEventListener('click', async () => {
          downloadBtn.disabled = true;
          downloadBtn.textContent = 'Preparing…';
          try {
            const response = await fetch(`/api/file/${encodeURIComponent(giftId)}/download`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
              body: JSON.stringify({ password: activePassword })
            });
            if (!response.ok) {
              const payload = await response.json().catch(() => ({}));
              showMessage(payload.error || 'Download failed. Please try again.', true);
              return;
            }
            const blob = await response.blob();
            const url = URL.createObjectURL(blob);
            const link = document.createElement('a');
            link.href = url;
            link.download = context.dataset.file || 'anesidora-gift';
            document.body.appendChild(link);
            link.click();
            link.remove();
            setTimeout(() => URL.revokeObjectURL(url), 15000);
            const counter = $('gift-downloads');
            if (counter) counter.textContent = String(Number(counter.textContent || '0') + 1);
            showMessage('Your download is starting.', false);
          } catch (_) {
            showMessage('A network error interrupted the download.', true);
          } finally {
            downloadBtn.disabled = false;
            downloadBtn.textContent = 'Download gift';
          }
        });
      }
    };

    const unlockForm = $('unlock-form');
    if (unlockForm) {
      unlockForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const errorBox = $('unlock-error');
        const password = $('unlock-password').value;
        const submit = unlockForm.querySelector('button');
        submit.disabled = true;
        submit.textContent = 'Opening…';
        try {
          const response = await fetch(`/api/file/${encodeURIComponent(giftId)}`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
            body: JSON.stringify({ password })
          });
          const data = await response.json().catch(() => ({}));
          if (!response.ok) {
            errorBox.textContent = data.error || 'Invalid password';
            errorBox.hidden = false;
            return;
          }
          activePassword = password;
          const details = $('gift-details');
          details.replaceChildren(buildDetails(data));
          details.hidden = false;
          $('gift-gate').hidden = true;
          bindGiftButtons();
        } catch (_) {
          errorBox.textContent = 'A network error occurred.';
          errorBox.hidden = false;
        } finally {
          submit.disabled = false;
          submit.textContent = 'Open gift';
        }
      });
    } else {
      bindGiftButtons();
    }
  }

  /* ---------- Auth forms ---------- */
  document.querySelectorAll('[data-auth-form]').forEach((authForm) => {
    authForm.addEventListener('submit', async (e) => {
      e.preventDefault();
      const errorBox = document.querySelector('[data-form-error]');
      const submit = authForm.querySelector('button[type="submit"]');
      errorBox.hidden = true;
      submit.disabled = true;
      try {
        const response = await fetch(authForm.getAttribute('action'), {
          method: 'POST',
          headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
          body: JSON.stringify(Object.fromEntries(new FormData(authForm).entries()))
        });
        const data = await response.json().catch(() => ({}));
        if (!response.ok) {
          errorBox.textContent = data.error || 'Something went wrong.';
          errorBox.hidden = false;
          return;
        }
        location.href = data.redirect || '/';
      } catch (_) {
        errorBox.textContent = 'A network error occurred.';
        errorBox.hidden = false;
      } finally {
        submit.disabled = false;
      }
    });
  });

  /* ---------- Owner gift removal ---------- */
  document.querySelectorAll('[data-delete-form]').forEach((deleteForm) => {
    deleteForm.addEventListener('submit', (e) => {
      if (!confirm('Remove this gift link? The file remains in the vault.')) {
        e.preventDefault();
      }
    });
  });
})();
