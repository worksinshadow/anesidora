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
      if (expiration.value === 'custom' && customHours.querySelector('input[type="datetime-local"]')) {
        const now = new Date();
        now.setMinutes(now.getMinutes() + 15);
        const iso = now.toISOString().slice(0, 16);
        customHours.querySelector('input[type="datetime-local"]').value = iso;
      }
    });

    const customLink = $('custom_link');
    const customLinkPreview = $('custom-link-preview');
    const CUSTOM_LINK_RE = /^[a-z0-9][a-z0-9_-]{1,30}[a-z0-9]$/;
    if (customLink && customLinkPreview) {
      const defaultHint = customLinkPreview.textContent;
      customLink.addEventListener('input', () => {
        const slug = customLink.value.trim().toLowerCase();
        customLinkPreview.textContent = slug
          ? `Your link: /gift/${slug}${CUSTOM_LINK_RE.test(slug) ? '' : ' (invalid)'}`
          : defaultHint;
      });
    }

    /* File vs note mode */
    const giftKind = $('gift-kind');
    const noteField = $('note-field');
    const noteInput = $('note');
    const applyGiftKind = () => {
      const isNote = !!giftKind && giftKind.value === 'note';
      dropZone.hidden = isNote;
      if (noteField) noteField.hidden = !isNote;
      if (fileInput) {
        if (isNote) {
          fileInput.disabled = true;
          fileInput.removeAttribute('required');
        } else {
          fileInput.disabled = false;
          fileInput.setAttribute('required', '');
        }
      }
    };
    if (giftKind) {
      giftKind.addEventListener('change', applyGiftKind);
      applyGiftKind();
    }

    const submitNote = async (linkValue) => {
      const title = ($('name') && $('name').value.trim()) || '';
      if (!title) {
        showError('Please give your note a title.');
        return;
      }
      const noteValue = noteInput ? noteInput.value : '';
      if (!noteValue.trim()) {
        showError('Write something to share.');
        return;
      }
      if (noteValue.length > 65536) {
        showError('Note is too large (64 KB maximum).');
        return;
      }

      submitBtn.disabled = true;
      submitBtn.textContent = 'Wrapping…';
      progressWrap.hidden = false;
      progressBar.style.width = '60%';
      progressPercent.textContent = '…';
      try {
        const response = await fetch('/api/note', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
          body: JSON.stringify({
            name: title,
            note: noteValue,
            description: ($('description') && $('description').value) || '',
            password: ($('password') && $('password').value) || '',
            expiration: ($('expiration') && $('expiration').value) || '',
            custom_datetime: ($('custom_datetime') && $('custom_datetime').value) || '',
            visibility: ($('visibility') && $('visibility').value) || 'public',
            custom_link: linkValue || '',
          }),
        });
        const payload = await response.json().catch(() => ({}));
        if (!response.ok || !payload.success) {
          showError(payload.error || 'Could not create your note. Please try again.');
          return;
        }
        progressBar.style.width = '100%';
        showSuccess(payload.message || 'Your note is ready.');
        setTimeout(() => { location.href = payload.redirect || '/'; }, 700);
      } catch (_) {
        showError('A network error interrupted the upload.');
      } finally {
        submitBtn.disabled = false;
        submitBtn.textContent = 'Wrap & create link';
        progressWrap.hidden = true;
      }
    };

    const postChunk = (data, onProgress) => new Promise((resolve, reject) => {
      const xhr = new XMLHttpRequest();
      xhr.open('POST', form.getAttribute('action'));
      xhr.setRequestHeader('Accept', 'application/json');
      if (onProgress) {
        xhr.upload.addEventListener('progress', (e) => {
          if (e.lengthComputable) onProgress(e.loaded, e.total);
        });
      }
      xhr.addEventListener('load', () => {
        let payload = {};
        try { payload = JSON.parse(xhr.responseText); } catch (_) { /* ignore */ }
        resolve({ status: xhr.status, payload });
      });
      xhr.addEventListener('error', () => reject(new Error('network')));
      xhr.send(data);
    });

    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      errors.hidden = true;
      success.hidden = true;
      const noteMode = !!giftKind && giftKind.value === 'note';
      if (!noteMode && !fileInput.files.length) {
        showError('Please choose a file to send.');
        return;
      }
      const linkValue = customLink ? customLink.value.trim().toLowerCase() : '';
      if (linkValue && !CUSTOM_LINK_RE.test(linkValue)) {
        showError('Custom link must be 3–32 characters using letters, numbers, dashes and underscores, starting and ending with a letter or number.');
        return;
      }
      if (noteMode) {
        await submitNote(linkValue);
        return;
      }
      const file = fileInput.files[0];
      const CHUNK_SIZE = 20 * 1024 * 1024; // 20MB per request/chunk
      const totalChunks = Math.max(1, Math.ceil(file.size / CHUNK_SIZE));
      const maxBytes = Number(form.dataset.maxUpload || 0);
      if (maxBytes > 0 && file.size > maxBytes) {
        showError(`This file is too large. Maximum is ${formatBytes(maxBytes)}.`);
        return;
      }

      submitBtn.disabled = true;
      submitBtn.textContent = 'Wrapping…';
      progressWrap.hidden = false;
      progressBar.style.width = '0%';
      progressPercent.textContent = '0%';

      const setProgress = (sentBytes) => {
        const pct = Math.min(100, Math.round((sentBytes / file.size) * 100));
        progressBar.style.width = pct + '%';
        progressPercent.textContent = totalChunks > 1
          ? `${pct}% (${Math.min(Math.ceil(sentBytes / CHUNK_SIZE), totalChunks)}/${totalChunks} chunks)`
          : `${pct}%`;
      };

      try {
        let uploadId = '';
        for (let i = 0; i < totalChunks; i++) {
          const start = i * CHUNK_SIZE;
          const end = Math.min(file.size, start + CHUNK_SIZE);
          const blob = file.slice(start, end);

          const data = new FormData();
          data.append('file', blob, file.name);
          data.append('upload_id', uploadId);
          data.append('chunk_index', String(i));
          data.append('total_chunks', String(totalChunks));
          data.append('total_size', String(file.size));
          data.append('original_name', file.name);
          // metadata (server uses them on the first chunk / session creation)
          data.append('name', ($('name') && $('name').value) || '');
          data.append('description', ($('description') && $('description').value) || '');
          data.append('password', ($('password') && $('password').value) || '');
          data.append('expiration', ($('expiration') && $('expiration').value) || '');
          data.append('custom_datetime', ($('custom_datetime') && $('custom_datetime').value) || '');
          data.append('visibility', ($('visibility') && $('visibility').value) || 'public');
          data.append('custom_link', ($('custom_link') && $('custom_link').value.trim().toLowerCase()) || '');

          let status = 0;
          let payload = {};
          // A transient proxy/hot-reload disconnect or slow Telegram response can
          // interrupt one chunk; retry the same chunk with the same upload_id.
          for (let attempt = 0; attempt < 4; attempt++) {
            try {
              const result = await postChunk(data, (loaded) => {
                setProgress(start + Math.min(loaded, end - start));
              });
              status = result.status;
              payload = result.payload;
            } catch (_) {
              status = 0;
              payload = {};
            }
            if (status >= 200 && status < 300 && payload.success) break;
            if (attempt < 3) await new Promise((r) => setTimeout(r, 800 * (attempt + 1)));
          }

          if (status < 200 || status >= 300 || !payload.success) {
            progressWrap.hidden = true;
            showError(payload.error || 'Upload failed. Please try again.');
            return;
          }

          if (payload.chunked) {
            uploadId = payload.upload_id || uploadId;
            setProgress(end);
            // continue to next chunk
            continue;
          }

          // Final response (small file single-shot, or last chunk assembled)
          progressBar.style.width = '100%';
          progressPercent.textContent = '100%';
          showSuccess(payload.message || 'Your gift is ready.');
          setTimeout(() => { location.href = payload.redirect || '/'; }, 700);
          return;
        }
        // Should not happen: last chunk should return final response
        progressWrap.hidden = true;
        showError('Upload did not complete. Please try again.');
      } catch (_) {
        progressWrap.hidden = true;
        showError('A network error interrupted the upload.');
      } finally {
        submitBtn.disabled = false;
        submitBtn.textContent = 'Wrap & create link';
      }
    });
  }

  /* ---------- Gift page ---------- */
  const context = $('gift-context');
  if (context) {
    const giftId = context.dataset.giftId;
    let activePassword = '';
    let activeNoteText = context.dataset.note || '';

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
      if (data.is_note || data.kind === 'note') {
        return buildNoteDetails(data);
      }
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

    // buildNoteDetails renders a freshly unsealed note gift. The decrypted
    // text lives only in this page session (activeNoteText), never in markup
    // served before the password check.
    const buildNoteDetails = (data) => {
      activeNoteText = data.note_body || '';
      const container = document.createElement('div');

      const head = el('div', 'gift-head');
      const emblem = el('span', 'file-emblem emblem-large emblem-note', glyph('note'));
      emblem.setAttribute('aria-hidden', 'true');
      const headText = el('div', 'gift-head-text');
      headText.append(
        el('span', 'eyebrow', 'Shared note'),
        el('h1', 'gift-title-large', data.file || data.original_name || 'Note')
      );
      head.append(emblem, headText);

      const body = el('div', 'gift-detail-body');
      const noteContent = el('div', 'note-content');
      noteContent.append(
        el('span', 'eyebrow', 'The note'),
        el('div', 'note-text', activeNoteText)
      );
      const noteBox = el('div', 'gift-note-box');
      const byLine = el('p', 'gift-by', `Shared by ${data.uploader || 'Anonymous'}`);
      if (data.description && data.description.trim()) {
        noteBox.append(el('p', 'gift-note-lead', data.description.trim()));
      }
      noteBox.append(byLine);
      const facts = el('div', 'gift-facts');
      [
        ['Expires', data.expiration ? new Date(data.expiration).toLocaleString() + ' (' + timeLeft(data.expiration) + ')' : 'Never'],
        ['Shared on', data.created_at ? new Date(data.created_at).toLocaleString() : '—'],
        ['Status', 'Unsealed']
      ].forEach(([label, value]) => {
        const row = el('div');
        row.append(el('span', '', label), el('strong', '', value));
        facts.append(row);
      });
      const actions = el('div', 'gift-actions');
      const copyNoteBtn = el('button', 'btn btn-primary', 'Copy note');
      copyNoteBtn.id = 'copy-note-btn';
      copyNoteBtn.type = 'button';
      const copyBtn = el('button', 'btn btn-outline', 'Copy link');
      copyBtn.id = 'copy-btn';
      copyBtn.type = 'button';
      const editBtn = el('a', 'btn btn-quiet', 'Edit');
      editBtn.href = `/gift/${encodeURIComponent(giftId)}/edit`;
      const ownBtn = el('a', 'btn btn-quiet', 'Send your own');
      ownBtn.href = '/upload';
      actions.append(copyNoteBtn, copyBtn, editBtn, ownBtn);
      const message = el('div', 'alert');
      message.id = 'gift-action-message';
      message.hidden = true;

      body.append(noteContent, noteBox, facts, actions, message);
      container.append(head, body);
      return container;
    };

    const glyph = (category) => ({
      note: '✎', image: '◧', video: '▶', audio: '♪', archive: '▣',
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
      const copyNoteBtn = $('copy-note-btn');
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
      if (copyNoteBtn) {
        copyNoteBtn.addEventListener('click', async () => {
          const text = activeNoteText || context.dataset.note || '';
          if (!text) {
            showMessage('Nothing to copy yet.', true);
            return;
          }
          try {
            await navigator.clipboard.writeText(text);
            showMessage('Note copied to your clipboard.', false);
          } catch (_) {
            showMessage('Copy failed — select the text manually instead.', true);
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
        const submitLabel = submit.textContent;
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
          submit.textContent = submitLabel;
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
    deleteForm.addEventListener('submit', async (e) => {
      e.preventDefault();
      if (!confirm('Remove this gift link? The file remains in the vault.')) return;
      const btn = deleteForm.querySelector('button[type="submit"]');
      if (btn) { btn.disabled = true; btn.textContent = 'Removing…'; }
      try {
        const response = await fetch(deleteForm.getAttribute('action'), {
          method: 'POST',
          headers: { 'Accept': 'application/json' }
        });
        const data = await response.json().catch(() => ({}));
        if (!response.ok || !data.success) {
          alert(data.error || 'Could not delete this gift.');
          if (btn) { btn.disabled = false; btn.textContent = 'Remove'; }
          return;
        }
        const item = deleteForm.closest('.gift-item');
        if (item) {
          item.remove();
        } else {
          location.href = data.redirect || location.href;
        }
      } catch (_) {
        // Fallback to normal form submission.
        deleteForm.submit();
      }
    });
  });

  /* ---------- Edit gift ---------- */
  const editForm = $('edit-form');
  if (editForm) {
    const expiration = $('expiration');
    const customHours = $('custom-hours-field');
    const errors = $('edit-errors');
    const success = $('edit-success');
    const isNote = editForm.dataset.kind === 'note';
    const isSealed = editForm.dataset.sealed === 'true';
    const giftId = editForm.dataset.giftId || '';
    // Sealed notes start hidden: the textarea is disabled and empty, and the
    // plaintext only exists in this session after a successful unlock.
    let noteRevealed = false;
    let revealedPassword = '';

    expiration.addEventListener('change', () => {
      customHours.hidden = expiration.value !== 'custom';
      if (expiration.value === 'custom' && customHours.querySelector('input[type="datetime-local"]')) {
        const now = new Date();
        now.setMinutes(now.getMinutes() + 15);
        const iso = now.toISOString().slice(0, 16);
        customHours.querySelector('input[type="datetime-local"]').value = iso;
      }
    });

    const revealBtn = $('reveal-note-btn');
    if (revealBtn) {
      revealBtn.addEventListener('click', async () => {
        const errorBox = $('note-reveal-error');
        const password = $('current_password') ? $('current_password').value : '';
        if (!password) {
          errorBox.textContent = 'Enter the password first.';
          errorBox.hidden = false;
          return;
        }
        revealBtn.disabled = true;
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
          errorBox.hidden = true;
          noteRevealed = true;
          revealedPassword = password;
          const noteArea = $('note');
          if (noteArea) {
            noteArea.disabled = false;
            noteArea.value = data.note_body || '';
          }
          const hint = $('note-state-hint');
          if (hint) hint.textContent = 'Unlocked · saved changes are re-sealed with the password.';
        } catch (_) {
          errorBox.textContent = 'A network error occurred.';
          errorBox.hidden = false;
        } finally {
          revealBtn.disabled = false;
        }
      });
    }

    const buildNotePayload = () => {
      const val = (id) => {
        const node = $(id);
        return node ? node.value : '';
      };
      const data = {
        name: val('name'),
        description: val('description'),
        visibility: val('visibility'),
        expiration: val('expiration'),
        custom_datetime: val('custom_datetime'),
      };
      const noteArea = $('note');
      const currentPw = $('current_password') ? $('current_password').value : '';
      const newPw = val('new_password');
      const remove = $('remove_password') ? $('remove_password').checked : false;
      if (isSealed) {
        // Only send the note text once it has actually been revealed, so a
        // metadata-only save never touches the sealed body.
        if (noteRevealed && noteArea) data.note = noteArea.value;
        if (noteRevealed) data.current_password = revealedPassword;
        else if (currentPw) data.current_password = currentPw;
        if (newPw) data.new_password = newPw;
        if (remove) data.remove_password = true;
      } else {
        if (noteArea) data.note = noteArea.value;
        if (newPw) data.new_password = newPw;
      }
      return data;
    };

    editForm.addEventListener('submit', async (e) => {
      e.preventDefault();
      errors.hidden = true;
      success.hidden = true;

      const data = isNote
        ? buildNotePayload()
        : Object.fromEntries(new FormData(editForm).entries());

      try {
        const response = await fetch(editForm.getAttribute('action'), {
          method: 'POST',
          headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
          body: JSON.stringify(data)
        });
        const payload = await response.json().catch(() => ({}));
        if (!response.ok) {
          errors.textContent = payload.error || 'Could not save changes.';
          errors.hidden = false;
          return;
        }
        success.textContent = 'Changes saved.';
        success.hidden = false;
        setTimeout(() => { location.href = payload.redirect || '/'; }, 700);
      } catch (_) {
        errors.textContent = 'A network error occurred.';
        errors.hidden = false;
      }
    });
  }
})();
