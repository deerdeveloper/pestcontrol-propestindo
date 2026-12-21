// Interaksi kecil landing page Propestindo (tanpa library).
(function () {
  var WA = '6281121112217' // nomor WhatsApp tujuan formulir (format internasional, tanpa +)
  document.documentElement.classList.add('js')

  // Header berubah saat di-scroll
  var nav = document.querySelector('.nav')
  function onScroll() { nav.classList.toggle('scrolled', window.scrollY > 8) }
  window.addEventListener('scroll', onScroll, { passive: true })
  onScroll()

  // Menu HP
  var btn = document.querySelector('.menu-btn')
  var menu = document.getElementById('menu')
  btn.addEventListener('click', function () {
    var open = menu.classList.toggle('open')
    btn.setAttribute('aria-expanded', open ? 'true' : 'false')
  })
  menu.addEventListener('click', function (e) {
    if (e.target.closest('a')) { menu.classList.remove('open'); btn.setAttribute('aria-expanded', 'false') }
  })

  // Animasi muncul
  var items = document.querySelectorAll('.reveal')
  if ('IntersectionObserver' in window) {
    var io = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) {
        if (en.isIntersecting) { en.target.classList.add('in'); io.unobserve(en.target) }
      })
    }, { rootMargin: '0px 0px -8% 0px', threshold: 0.08 })
    items.forEach(function (el) { io.observe(el) })
  } else {
    items.forEach(function (el) { el.classList.add('in') })
  }

  // Satu FAQ terbuka dalam satu waktu
  var faqs = document.querySelectorAll('.faq details')
  faqs.forEach(function (d) {
    d.addEventListener('toggle', function () {
      if (d.open) faqs.forEach(function (o) { if (o !== d) o.open = false })
    })
  })

  // Pilihan (select) bergaya sendiri. <select> asli tetap ada (tersembunyi) dan nilainya
  // dipakai formulir, jadi tetap berfungsi bila skrip ini gagal.
  var CHEV = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>'
  var openSel = null
  function closeSel() { if (openSel) { openSel.classList.remove('open', 'up'); openSel.querySelector('.csel-btn').setAttribute('aria-expanded', 'false'); openSel = null } }
  document.addEventListener('click', function (e) { if (openSel && !openSel.contains(e.target)) closeSel() })
  document.querySelectorAll('.cform select').forEach(function (sel, n) {
    var box = document.createElement('div')
    box.className = 'csel'
    sel.parentNode.insertBefore(box, sel)
    box.appendChild(sel)
    sel.tabIndex = -1
    var btn = document.createElement('button')
    btn.type = 'button'
    btn.className = 'csel-btn'
    btn.setAttribute('aria-haspopup', 'listbox')
    btn.setAttribute('aria-expanded', 'false')
    btn.innerHTML = '<b></b>' + CHEV
    var list = document.createElement('ul')
    list.className = 'csel-list'
    list.setAttribute('role', 'listbox')
    list.id = 'csel-' + n
    btn.setAttribute('aria-controls', list.id)
    var items = Array.prototype.map.call(sel.options, function (o, i) {
      var li = document.createElement('li')
      li.setAttribute('role', 'option')
      li.textContent = o.textContent
      li.addEventListener('click', function () { pick(i); closeSel(); btn.focus() })
      li.addEventListener('mousemove', function () { setAct(i) })
      list.appendChild(li)
      return li
    })
    box.appendChild(btn)
    box.appendChild(list)
    var act = 0
    function setAct(i) { items[act].classList.remove('act'); act = i; items[i].classList.add('act'); items[i].scrollIntoView({ block: 'nearest' }) }
    function sync() {
      btn.querySelector('b').textContent = sel.options[sel.selectedIndex].textContent
      items.forEach(function (li, i) { li.setAttribute('aria-selected', i === sel.selectedIndex ? 'true' : 'false') })
    }
    function pick(i) { sel.selectedIndex = i; sel.dispatchEvent(new Event('change', { bubbles: true })); sync() }
    function open() {
      closeSel()
      openSel = box
      box.classList.add('open')
      btn.setAttribute('aria-expanded', 'true')
      var r = btn.getBoundingClientRect()
      box.classList.toggle('up', window.innerHeight - r.bottom < 300 && r.top > window.innerHeight - r.bottom)
      setAct(sel.selectedIndex)
    }
    btn.addEventListener('click', function () { openSel === box ? closeSel() : open() })
    btn.addEventListener('keydown', function (e) {
      var isOpen = openSel === box
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        e.preventDefault()
        if (!isOpen) return open()
        setAct(Math.max(0, Math.min(items.length - 1, act + (e.key === 'ArrowDown' ? 1 : -1))))
      } else if ((e.key === 'Enter' || e.key === ' ') && isOpen) { e.preventDefault(); pick(act); closeSel() }
      else if (e.key === 'Escape' && isOpen) { e.preventDefault(); closeSel() }
      else if (e.key === 'Tab') closeSel()
    })
    // Klik pada teks label membuka pilihan
    var lbl = box.closest('label')
    if (lbl) lbl.addEventListener('click', function (e) { if (e.target === lbl.querySelector('span')) { e.preventDefault(); e.stopPropagation(); btn.focus(); open() } })
    sync()
  })

  // Formulir -> WhatsApp
  var form = document.getElementById('cform')
  var err = document.getElementById('ferr')
  form.addEventListener('submit', function (e) {
    e.preventDefault()
    var f = form.elements
    var nama = f.nama.value.trim()
    var hp = f.hp.value.trim()
    f.nama.classList.toggle('bad', !nama)
    f.hp.classList.toggle('bad', !/^[+0-9][0-9\s-]{7,}$/.test(hp))
    if (!nama || !/^[+0-9][0-9\s-]{7,}$/.test(hp)) {
      err.textContent = 'Mohon isi nama dan nomor WhatsApp yang valid.'
      return
    }
    err.textContent = ''
    var lines = [
      'Halo Propestindo, saya ingin minta survei gratis.',
      '',
      'Nama: ' + nama,
      'No. WhatsApp: ' + hp,
      'Area: ' + (f.area.value.trim() || '-'),
      'Jenis properti: ' + f.properti.value,
      'Jenis hama: ' + f.hama.value,
    ]
    if (f.catatan.value.trim()) lines.push('Catatan: ' + f.catatan.value.trim())
    window.open('https://wa.me/' + WA + '?text=' + encodeURIComponent(lines.join('\n')), '_blank', 'noopener')
  })

  var yr = document.getElementById('yr')
  if (yr) yr.textContent = new Date().getFullYear()
})()
