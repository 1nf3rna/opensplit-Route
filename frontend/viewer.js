import { Call, Window } from '/wails/runtime.js'

const $ = selector => document.querySelector(selector)
const article = $('article')
const pane = $('main')
const menu = $('#section')
let headings = []
let tasks = []
let busy = false

async function read(open) {
  if (busy) return
  busy = true
  $('#error').hidden = true
  try {
    const doc = await Call.ByName(open ? 'main.App.Open' : 'main.App.Reload')
    if (!doc) return // Cancelled file picker
    const scroll = open ? 0 : pane.scrollTop
    $('#filename').textContent = doc.name
    article.innerHTML = doc.html
    if (!article.textContent.trim() && !article.querySelector('img')) {
      article.textContent = 'This route is empty.'
    }
    // Some notes wrap the entire route in a single disclosure.
    const wrapper = article.querySelector(':scope > details:only-child')
    if (wrapper) wrapper.open = true
    headings = [...article.querySelectorAll('h1,h2,h3,h4,h5,h6')]
    menu.replaceChildren(new Option('Top of route', '0'))
    headings.forEach((h, i) => {
      // Keep Markdown IDs such as "reset" separate from toolbar controls.
      if (h.id) h.id = 'route-' + h.id
      menu.add(new Option(h.textContent.trim() || 'Untitled heading', i + 1))
    })
    menu.disabled = !headings.length
    tasks = [...article.querySelectorAll('input[type=checkbox]')]
    article.querySelectorAll('input:not([type=checkbox])').forEach(el => el.remove())
    tasks.forEach(box => {
      box.disabled = false
      box.setAttribute('aria-label', box.parentElement.textContent.trim() || 'Route task')
      box.closest('li')?.classList.add('task')
    })
    updateProgress()
    pane.scrollTop = scroll
    trackHeading()
  } catch (err) {
    $('#error').textContent = 'Could not load route. ' + String(err)
    $('#error').hidden = false
  } finally {
    busy = false
  }
}

function updateProgress() {
  const done = tasks.filter(box => box.checked).length
  $('#count').textContent = tasks.length ? done + ' / ' + tasks.length + ' done' : ''
  $('#reset').hidden = !tasks.length
  $('#reset').disabled = tasks.every(box => box.checked === box.defaultChecked)
}

// The extra space below the last heading lets even short sections scroll to the top.
function trackHeading() {
  const top = pane.getBoundingClientRect().top + 28
  let current = 0
  for (const [i, h] of headings.entries()) {
    if (!h.getClientRects().length) continue
    if (h.getBoundingClientRect().top > top) break
    current = i + 1
  }
  menu.selectedIndex = current
  $('#prev').disabled = !current || pane.scrollTop === 0
  $('#next').disabled = current === headings.length
}

function jump(index) {
  if (index < 0 || index > headings.length) return
  if (!index) pane.scrollTop = 0
  else {
    const heading = headings[index - 1]
    for (let el = heading.parentElement; el !== article; el = el.parentElement) {
      if (el.tagName === 'DETAILS') el.open = true
    }
    pane.scrollTop += heading.getBoundingClientRect().top - pane.getBoundingClientRect().top - 24
  }
  trackHeading()
}

article.onclick = event => {
  const link = event.target.closest('a')
  if (!link) return
  event.preventDefault()
  const index = headings.findIndex(h => h.id && h.id === 'route-' + link.getAttribute('href')?.slice(1))
  if (index !== -1) jump(index + 1)
}
article.onchange = updateProgress
article.addEventListener('toggle', trackHeading, true)
pane.onscroll = trackHeading
window.onresize = trackHeading
menu.onchange = () => {
  jump(menu.selectedIndex)
  pane.focus()
}
$('#prev').onclick = () => jump(menu.selectedIndex - 1)
$('#next').onclick = () => jump(menu.selectedIndex + 1)
$('#open').onclick = () => read(true)
$('#reload').onclick = () => read(false)
$('#reset').onclick = () => {
  tasks.forEach(box => { box.checked = box.defaultChecked })
  updateProgress()
}
$('#pin').onclick = async event => {
  const button = event.currentTarget
  const pinned = button.getAttribute('aria-pressed') !== 'true'
  button.disabled = true
  try {
    await Window.SetAlwaysOnTop(pinned)
    button.setAttribute('aria-pressed', pinned)
  } catch (err) {
    $('#error').textContent = 'Could not change window pinning. ' + String(err)
    $('#error').hidden = false
  } finally {
    button.disabled = false
  }
}

let size = 17
function resize(delta) {
  const current = headings[menu.selectedIndex - 1]
  const before = current?.getBoundingClientRect().top
  size = Math.min(31, Math.max(13, size + delta))
  article.style.fontSize = size + 'px'
  if (current && pane.scrollTop > 0) {
    pane.scrollTop += current.getBoundingClientRect().top - before
  }
  $('#smaller').disabled = size === 13
  $('#larger').disabled = size === 31
  trackHeading()
}
$('#smaller').onclick = () => resize(-2)
$('#larger').onclick = () => resize(2)

document.onkeydown = event => {
  if (event.ctrlKey || event.metaKey) {
    const key = event.key.toLowerCase()
    if (key !== 'o' && key !== 'r') return
    event.preventDefault()
    read(key === 'o')
  } else if (event.target !== menu && !event.altKey && !event.shiftKey) {
    if (event.key === 'ArrowLeft' && !$('#prev').disabled) jump(menu.selectedIndex - 1)
    if (event.key === 'ArrowRight') jump(menu.selectedIndex + 1)
  }
}
read(false)
