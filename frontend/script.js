
  
  const grid = document.getElementById('forgeGrid');
  const COLS = 10, ROWS = 10, TOTAL = COLS * ROWS;
  const cells = [];
  for (let i = 0; i < TOTAL; i++) {
    const c = document.createElement('div');
    c.className = 'cell';
    grid.appendChild(c);
    cells.push(c);
  }

  const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

  function forgeWave() {
    cells.forEach(c => c.classList.remove('lit', 'cool'));
    if (reduceMotion) {
      cells.forEach((c) => {
        if (Math.random() < 0.12) c.classList.add(Math.random() < 0.5 ? 'lit' : 'cool');
      });
      return;
    }
    let delay = 0;
    for (let col = 0; col < COLS; col++) {
      setTimeout(() => {
        for (let row = 0; row < ROWS; row++) {
          const idx = row * COLS + col;
          if (Math.random() < 0.75) {
            const cell = cells[idx];
            const isEmber = Math.random() < 0.6;
            cell.classList.add(isEmber ? 'lit' : 'cool');
            setTimeout(() => {
              if (Math.random() < 0.4) cell.classList.remove('lit', 'cool');
            }, 700 + Math.random() * 900);
          }
        }
      }, delay);
      delay += 60;
    }
  }

  forgeWave();
  if (!reduceMotion) setInterval(forgeWave, 4200);

  grid.addEventListener('mousemove', (e) => {
    if (reduceMotion) return;
    const target = e.target;
    if (target.classList.contains('cell') && !target.classList.contains('lit')) {
      target.classList.add('lit');
      setTimeout(() => target.classList.remove('lit'), 600);
    }
  });

  
  const overlay = document.getElementById('daftarOverlay');
  const closeBtn = document.getElementById('daftarClose');
  const openBtns = document.querySelectorAll('[data-open-daftar]');
  const form = document.getElementById('daftarForm');
  const submitBtn = document.getElementById('daftarSubmitBtn');
  const statusBox = document.getElementById('daftarStatus');

  function openModal(){
    overlay.classList.add('open');
    statusBox.classList.remove('show','success','error');
    statusBox.textContent = '';
    document.body.style.overflow = 'hidden';
  }
  function closeModal(){
    overlay.classList.remove('open');
    document.body.style.overflow = '';
  }

  openBtns.forEach(btn => btn.addEventListener('click', openModal));
  closeBtn.addEventListener('click', closeModal);
  overlay.addEventListener('click', (e) => { if (e.target === overlay) closeModal(); });
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape' && overlay.classList.contains('open')) closeModal(); });

  function setFieldError(fieldName, hasError){
    const el = form.querySelector(`[data-field="${fieldName}"]`);
    el.classList.toggle('invalid', hasError);
  }

  function validate(data){
    let valid = true;
    if (!data.nama || data.nama.trim().length < 2){ setFieldError('nama', true); valid = false; } else setFieldError('nama', false);
    const emailOk = /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(data.email || '');
    if (!emailOk){ setFieldError('email', true); valid = false; } else setFieldError('email', false);
    const phoneOk = /^[0-9+\-\s]{9,15}$/.test(data.telepon || '');
    if (!phoneOk){ setFieldError('telepon', true); valid = false; } else setFieldError('telepon', false);
    if (!data.program){ setFieldError('program', true); valid = false; } else setFieldError('program', false);
    return valid;
  }

  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    const data = {
      nama: form.nama.value,
      email: form.email.value,
      telepon: form.telepon.value,
      program: form.program.value
    };

    if (!validate(data)) return;

    submitBtn.disabled = true;
    submitBtn.textContent = 'Mengirim...';
    statusBox.classList.remove('show','success','error');

    try {
      const res = await fetch('/api/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
      });
      const result = await res.json();

      if (res.ok && result.success) {
        statusBox.textContent = 'Pendaftaran berhasil! Tim kami akan menghubungi kamu lewat WhatsApp.';
        statusBox.classList.add('show','success');
        form.reset();
        setTimeout(closeModal, 2200);
      } else {
        statusBox.textContent = result.message || 'Terjadi kesalahan, coba lagi ya.';
        statusBox.classList.add('show','error');
      }
    } catch (err) {
      statusBox.textContent = 'Tidak bisa terhubung ke server. Coba lagi.';
      statusBox.classList.add('show','error');
    } finally {
      submitBtn.disabled = false;
      submitBtn.textContent = 'Kirim Pendaftaran';
    }
  });
